begin;

create function public.session_user_info(p_user_id uuid, p_session_id uuid)
returns jsonb
language sql stable security invoker set search_path = ''
as $$
    select jsonb_build_object('id', u.id, 'username', u.username,
                              'display_name', u.display_name, 'avatar_url', u.avatar_url)
    from public.app_sessions s
    join public.users u on u.id = s.user_id
    join public.app_auth_bindings b on (b.user_id, b.provider, b.provider_subject)
                                     = (s.user_id, s.provider, s.provider_subject)
    where s.user_id = p_user_id and s.session_id = p_session_id
      and s.revoked_at is null and s.expires_at > statement_timestamp()
      and u.admitted_at is not null and u.account_status = 'ACTIVE' and not u.is_banned;
$$;

revoke all on function public.session_user_info(uuid, uuid) from public, anon, authenticated, service_role;
grant execute on function public.session_user_info(uuid, uuid) to service_role;

commit;
