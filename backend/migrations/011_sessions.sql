begin;

-- Dữ liệu Auth phải còn khớp với bằng chứng đọc từ Admin API trước transaction.
create function public.matches_identity(p_user_id uuid, p_provider text, p_subject text, p_identity_id uuid)
returns boolean language sql security invoker set search_path = ''
as $$
    select count(*) = 1 and coalesce(bool_and(
        (p_identity_id is null or i.id = p_identity_id) and
        case p_provider
            when 'EMAIL' then i.provider = 'email' and i.id::text = p_subject
            when 'GOOGLE' then i.provider = 'google' and i.provider_id = p_subject
                and coalesce(a.encrypted_password,'') = ''
            else false
        end), false)
    from auth.users a join auth.identities i on i.user_id = a.id
    where a.id = p_user_id;
$$;

create function public.lock_app_session(p_user_id uuid, p_session_id uuid)
returns public.app_sessions language plpgsql security invoker set search_path = ''
as $$
declare
    s public.app_sessions;
begin
    perform 1 from public.users where id = p_user_id and account_status = 'ACTIVE'
        and admitted_at is not null and not is_banned for update;
    if not found then return null; end if;
    select x.* into s from public.app_sessions x join public.app_auth_bindings b
        using (user_id, provider, provider_subject)
        where x.user_id = p_user_id and x.session_id = p_session_id and x.revoked_at is null
          and b.provenance in ('ADMIN_REVIEW', 'INVITED_' || b.provider)
        for update of x, b;
    if not found or s.expires_at <= clock_timestamp() then return null; end if;
    return s;
end
$$;

create function public.refresh_app_session(p_session_id uuid)
returns jsonb language plpgsql security definer set search_path = ''
as $$
declare
    owner_id uuid;
    s public.app_sessions;
    b public.app_auth_bindings;
begin
    select user_id into owner_id from public.app_sessions where session_id = p_session_id;
    s := public.lock_app_session(owner_id, p_session_id);
    if s.session_id is null or not exists (
        select from auth.sessions where id = p_session_id and user_id = owner_id
    ) or not public.matches_identity(owner_id,s.provider,s.provider_subject,null) then
        return null;
    end if;
    select * into strict b from public.app_auth_bindings where user_id = owner_id;
    return jsonb_build_object('user', public.session_user_info(owner_id,p_session_id),
        'session_id', s.session_id, 'provider', s.provider, 'provider_subject', s.provider_subject,
        'created_at', s.created_at, 'expires_at', s.expires_at,
        'approved_at', b.approved_at, 'provenance', b.provenance);
end
$$;

create function public.revoke_app_session(p_user_id uuid, p_session_id uuid)
returns boolean language plpgsql security invoker set search_path = ''
as $$
begin
    perform 1 from public.users where id = p_user_id for update;
    if not found then return false; end if;
    perform 1 from public.app_sessions where user_id = p_user_id and session_id = p_session_id for update;
    if not found then return false; end if;
    update public.app_sessions set revoked_at = clock_timestamp()
        where user_id = p_user_id and session_id = p_session_id and revoked_at is null;
    return true;
end
$$;

-- Chỉ quy trình hỗ trợ sau khi xác minh độc lập người được mời mới cung cấp
-- subject đã xác nhận. So riêng với identity và phiên bản Auth vừa đọc.
create function public.review_auth_binding(
    p_actor_id uuid, p_session_id uuid, p_target_id uuid, p_approved_at timestamptz,
    p_auth_updated_at timestamptz, p_identity_id uuid, p_provider text, p_verified_subject text
) returns void language plpgsql security definer set search_path = ''
as $$
declare
    b public.app_auth_bindings;
    actor_session public.app_sessions;
begin
    if p_actor_id = p_target_id or p_verified_subject is null or btrim(p_verified_subject) = ''
        or p_identity_id is null or p_auth_updated_at is null then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;
    perform 1 from auth.users where id = p_target_id and updated_at = p_auth_updated_at for update;
    if not found then raise exception 'ACCESS_NOT_AVAILABLE'; end if;
    perform 1 from public.users where id in (p_actor_id,p_target_id) order by id for update;
    actor_session := public.lock_app_session(p_actor_id,p_session_id);
    if actor_session.session_id is null
        or not exists (select from public.users where id = p_actor_id and role = 'admin')
        or not exists (select from public.users where id = p_target_id and admitted_at is not null
                       and account_status = 'ACTIVE' and not is_banned) then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;
    select * into b from public.app_auth_bindings where user_id = p_target_id
        and approved_at = p_approved_at for update;
    if not found or (b.provider,b.provider_subject) = (p_provider,p_verified_subject) then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;
    perform 1 from auth.identities where user_id = p_target_id for update;
    if not public.matches_identity(p_target_id,p_provider,p_verified_subject,p_identity_id) then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;
    update public.app_sessions set revoked_at = clock_timestamp()
        where user_id = p_target_id and revoked_at is null;
    insert into public.admin_audit_log(actor_id,action,target_type,target_id,result_code)
        values(p_actor_id,'REVIEW_AUTH_BINDING','USER',p_target_id,'REVOKED');
    delete from public.app_sessions where user_id = p_target_id;
    update public.app_auth_bindings set provider = p_provider, provider_subject = p_verified_subject,
        approved_at = clock_timestamp(), provenance = 'ADMIN_REVIEW', invitation_id = null
        where user_id = p_target_id;
end
$$;

revoke all on function public.matches_identity(uuid,text,text,uuid),
    public.lock_app_session(uuid,uuid), public.refresh_app_session(uuid),
    public.revoke_app_session(uuid,uuid),
    public.review_auth_binding(uuid,uuid,uuid,timestamptz,timestamptz,uuid,text,text)
    from public,anon,authenticated,service_role;
grant execute on function public.refresh_app_session(uuid), public.revoke_app_session(uuid,uuid),
    public.review_auth_binding(uuid,uuid,uuid,timestamptz,timestamptz,uuid,text,text)
    to service_role;

create or replace function public.open_app_session(
    p_user_id uuid, p_session_id uuid, p_provider text, p_provider_subject text,
    p_current_notice text, p_accepted_notice text
) returns timestamptz
language plpgsql security definer set search_path = ''
as $$
declare
    accepted text;
    started timestamptz;
begin
    select notice_version into accepted from public.users
     where id = p_user_id and account_status = 'ACTIVE' and admitted_at is not null and not is_banned
     for update;
    if not found or not exists (
        select from public.app_auth_bindings
         where user_id = p_user_id and provider = p_provider and provider_subject = p_provider_subject
           and provenance in ('ADMIN_REVIEW', 'INVITED_' || provider) for update
    ) then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;

    if p_current_notice is null or btrim(p_current_notice) = ''
       or (p_accepted_notice is not null and p_accepted_notice <> p_current_notice)
       or (accepted <> p_current_notice and p_accepted_notice is null) then
        raise exception 'NOTICE_ACCEPTANCE_REQUIRED';
    end if;
    started := clock_timestamp();
    if accepted <> p_current_notice then
        update public.users set notice_version = p_current_notice,
            notice_accepted_at = started, updated_at = started where id = p_user_id;
    end if;
    insert into public.app_sessions (session_id, user_id, provider, provider_subject, created_at, expires_at)
    values (p_session_id, p_user_id, p_provider, p_provider_subject, started, started + interval '168 hours');
    if not public.matches_identity(p_user_id,p_provider,p_provider_subject,null)
       or not exists (select from auth.sessions a join public.app_auth_bindings b on b.user_id = a.user_id
           where a.id = p_session_id and a.user_id = p_user_id
             and (b.provenance <> 'ADMIN_REVIEW' or a.created_at > b.approved_at)) then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;
    return started + interval '168 hours';
end
$$;

create or replace function public.upload_access(p_user_id uuid, p_session_id uuid, p_request_id uuid, p_token uuid)
returns jsonb language plpgsql security definer set search_path = ''
as $$
declare
    s public.app_sessions;
    accepted text;
    required_notice text;
    policy jsonb;
begin
    s := public.lock_app_session(p_user_id,p_session_id);
    if s.session_id is null then return '{"code":"ACCESS_NOT_AVAILABLE"}'; end if;
    select notice_version into accepted from public.users where id = p_user_id;
    required_notice := case s.provider when 'GOOGLE' then 'poc-google-v1' else 'poc-email-v1' end;
    if accepted <> required_notice then
        return jsonb_build_object('code','NOTICE_ACCEPTANCE_REQUIRED','notice',required_notice);
    end if;
    policy := public.get_runtime_policy();
    if not (policy->>'upload_allowed')::boolean then
        return jsonb_build_object('code',case when (policy->>'playback_allowed')::boolean
            then 'UPLOAD_BUDGET_PAUSED' else 'DEMO_BUDGET_PAUSED' end);
    end if;
    if p_token is not null and not exists (
        select from public.upload_requests r join public.videos v on v.id=r.video_id
        where r.user_id=p_user_id and r.request_id=p_request_id and r.kind='VIDEO'
          and r.attempt_token=p_token and r.state='UPLOADING' and r.lease_until>clock_timestamp()
          and v.status='UPLOADING'
    ) then return '{"code":"STALE_UPLOAD"}'; end if;
    return '{"code":"OK"}';
end
$$;

commit;
