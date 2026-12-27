begin;

alter table public.app_auth_challenges
    add column google_subject_hash bytea,
    add column new_session_id uuid;

-- Auth tạo user và phiên đầu trong cùng giao dịch. Chỉ lần INSERT mới
-- được ghi bằng chứng, kể cả khi hai lần đăng nhập cùng sub chạy đồng thời.
create function public.record_google_creation() returns trigger
language plpgsql security definer set search_path = ''
as $$
begin
    update public.app_auth_challenges c set new_session_id = s.id
      from auth.sessions s join auth.identities i on i.user_id = s.user_id
     where s.user_id = new.id and i.provider = 'google'
       and c.google_subject_hash = sha256(convert_to(i.provider_id, 'UTF8'))
       and c.new_session_id is null and c.consumed_at is not null
       and c.expires_at > clock_timestamp();
    return null;
end
$$;

create constraint trigger record_google_creation
    after insert on auth.users deferrable initially deferred
    for each row execute function public.record_google_creation();

-- Không gọi Auth để dò tài khoản mới vì exchange có thể tự tạo hoặc liên kết identity.
create function public.prepare_google(p_id uuid, p_subject text, p_email text,
                                      p_code_hash text, p_username text)
returns text language plpgsql security definer set search_path = ''
as $$
declare
    lease timestamptz;
begin
    if exists (select from public.app_auth_bindings
                where provider = 'GOOGLE' and provider_subject = p_subject) then
        if p_code_hash is not null or p_username is not null then
            raise exception 'ACCESS_NOT_AVAILABLE';
        end if;
        return 'LOGIN';
    end if;
    if exists (select from auth.users where lower(email) = p_email)
       or exists (select from auth.identities where provider = 'google' and provider_id = p_subject) then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;
    if p_code_hash is null or p_username is null then
        raise exception 'REGISTRATION_NOT_AVAILABLE';
    end if;
    if exists (select from public.users where lower(username) = p_username) then
        raise exception 'duplicate idx_users_username_ci' using errcode = '23505';
    end if;
    lease := public.claim_invitation(p_code_hash, p_email);
    if lease is null then
        raise exception 'REGISTRATION_NOT_AVAILABLE';
    end if;
    update public.app_auth_challenges set google_subject_hash = sha256(convert_to(p_subject, 'UTF8'))
     where id = p_id and consumed_at is not null and google_subject_hash is null
       and expires_at > clock_timestamp();
    if not found then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;
    return lease::text;
end
$$;

create function public.finish_google(p_id uuid, p_subject text, p_email text,
    p_user_id uuid, p_session_id uuid, p_code_hash text, p_username text,
    p_claim_until timestamptz, p_current_notice text, p_accepted_notice text)
returns timestamptz language plpgsql security definer set search_path = ''
as $$
begin
    perform 1 from auth.users where id = p_user_id and lower(email) = p_email
        and coalesce(encrypted_password, '') = '' for update;
    if not found or not exists (select from auth.sessions where id = p_session_id and user_id = p_user_id)
       or (select count(*) from auth.identities where user_id = p_user_id) <> 1
       or not exists (select from auth.identities where user_id = p_user_id
                       and provider = 'google' and provider_id = p_subject) then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;
    if p_code_hash is null and p_username is null and p_claim_until is null then
        return public.open_app_session(p_user_id, p_session_id, 'GOOGLE', p_subject,
                                       p_current_notice, p_accepted_notice);
    end if;
    if not exists (select from public.app_auth_challenges
                    where id = p_id and new_session_id = p_session_id
                      and google_subject_hash = sha256(convert_to(p_subject, 'UTF8'))
                      and consumed_at is not null and expires_at > clock_timestamp()) then
        raise exception 'ACCESS_NOT_AVAILABLE';
    end if;
    return public.admit_user(p_user_id, p_session_id, 'GOOGLE', p_subject,
        p_username, p_username, p_email, p_code_hash, p_claim_until, p_current_notice, p_accepted_notice);
end
$$;

alter function public.record_google_creation() owner to postgres;
alter function public.prepare_google(uuid,text,text,text,text) owner to postgres;
alter function public.finish_google(uuid,text,text,uuid,uuid,text,text,timestamptz,text,text) owner to postgres;
revoke all on function public.record_google_creation(),
    public.prepare_google(uuid,text,text,text,text),
    public.finish_google(uuid,text,text,uuid,uuid,text,text,timestamptz,text,text)
    from public, anon, authenticated, service_role;
grant execute on function public.prepare_google(uuid,text,text,text,text),
    public.finish_google(uuid,text,text,uuid,uuid,text,text,timestamptz,text,text) to service_role;

commit;
