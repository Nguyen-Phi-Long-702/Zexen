begin;

create function public.claim_invitation(p_code_hash text, p_email_normalized text)
returns timestamptz
language plpgsql security invoker set search_path = ''
as $$
declare
    lease timestamptz;
begin
    update public.auth_invitations
       set claim_until = least(expires_at, clock_timestamp() + interval '2 minutes')
     where code_hash = p_code_hash and consumed_at is null
       and (email_normalized is null or email_normalized = p_email_normalized)
       and expires_at > clock_timestamp()
       and (claim_until is null or claim_until <= clock_timestamp())
    returning claim_until into lease;
    return lease;
end
$$;

create function public.create_auth_challenge(p_nonce_hash text)
returns uuid
language sql security invoker set search_path = ''
as $$
    insert into public.app_auth_challenges (nonce_hash) values (p_nonce_hash) returning id;
$$;

create function public.consume_auth_challenge(p_id uuid, p_nonce_hash text)
returns boolean
language plpgsql security invoker set search_path = ''
as $$
begin
    update public.app_auth_challenges set consumed_at = clock_timestamp()
     where id = p_id and nonce_hash = p_nonce_hash
       and consumed_at is null and expires_at > clock_timestamp();
    return found;
end
$$;

create function public.open_app_session(
    p_user_id uuid, p_session_id uuid, p_provider text, p_provider_subject text,
    p_current_notice text, p_accepted_notice text
) returns timestamptz
language plpgsql security invoker set search_path = ''
as $$
declare
    accepted text;
    started timestamptz;
begin
    select notice_version into accepted from public.users
     where id = p_user_id and account_status = 'ACTIVE' and not is_banned
     for update;
    if not found or not exists (
        select from public.app_auth_bindings
         where user_id = p_user_id and provider = p_provider and provider_subject = p_provider_subject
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
    return started + interval '168 hours';
end
$$;

-- Chỉ gọi sau khi backend xác minh principal mới và toàn bộ identity bằng Auth Admin.
create function public.admit_user(
    p_user_id uuid, p_session_id uuid, p_provider text, p_provider_subject text,
    p_username text, p_display_name text, p_email_normalized text,
    p_code_hash text, p_claim_until timestamptz, p_current_notice text, p_accepted_notice text
) returns timestamptz
language plpgsql security invoker set search_path = ''
as $$
declare
    invitation uuid;
    admitted timestamptz := clock_timestamp();
begin
    if p_current_notice is null or btrim(p_current_notice) = ''
       or p_accepted_notice is distinct from p_current_notice then
        raise exception 'NOTICE_ACCEPTANCE_REQUIRED';
    end if;

    insert into public.users (id, username, display_name, admitted_at, notice_version, notice_accepted_at)
    values (p_user_id, p_username, p_display_name, admitted, p_accepted_notice, admitted);
    insert into public.user_profiles (user_id) values (p_user_id);

    -- Mốc claim trả về cho đúng lượt gọi ngăn callback cũ tiêu thụ lượt mới.
    update public.auth_invitations set consumed_by = p_user_id,
        consumed_at = clock_timestamp(), claim_until = null
     where code_hash = p_code_hash and consumed_at is null
       and (email_normalized is null or email_normalized = p_email_normalized)
       and claim_until = p_claim_until and claim_until > clock_timestamp()
       and expires_at > clock_timestamp()
    returning id into invitation;
    if not found then
        raise exception 'REGISTRATION_NOT_AVAILABLE';
    end if;
    insert into public.app_auth_bindings (user_id, provider, provider_subject, provenance, invitation_id)
    values (p_user_id, p_provider, p_provider_subject, 'INVITED_' || p_provider, invitation);
    return public.open_app_session(p_user_id, p_session_id, p_provider, p_provider_subject,
                                   p_current_notice, p_accepted_notice);
end
$$;

revoke all on function
    public.claim_invitation(text, text),
    public.create_auth_challenge(text),
    public.consume_auth_challenge(uuid, text),
    public.open_app_session(uuid, uuid, text, text, text, text),
    public.admit_user(uuid, uuid, text, text, text, text, text, text, timestamptz, text, text)
from public, anon, authenticated, service_role;

grant execute on function
    public.claim_invitation(text, text),
    public.create_auth_challenge(text),
    public.consume_auth_challenge(uuid, text),
    public.open_app_session(uuid, uuid, text, text, text, text),
    public.admit_user(uuid, uuid, text, text, text, text, text, text, timestamptz, text, text)
to service_role;

commit;
