do $$
declare
    t record;
    f record;
    client text;
begin
    for t in select oid,relkind,relrowsecurity,relowner from pg_class
        where relnamespace='public'::regnamespace and relkind in ('r','p','S','v','m') loop
        if t.relowner <> current_user::regrole or exists(select from pg_policy where polrelid=t.oid)
            then raise exception 'owner or policy %',t.oid::regclass; end if;
        foreach client in array array['anon','authenticated','service_role'] loop
            if t.relkind='S' then
                if has_sequence_privilege(client,t.oid,'select,update,usage') then
                    raise exception 'sequence % %',client,t.oid::regclass; end if;
            elsif not t.relrowsecurity or has_table_privilege(client,t.oid,'delete,truncate,trigger,references')
                or (client <> 'service_role' and has_any_column_privilege(client,t.oid,'select,insert,update,references'))
                or (client='service_role' and t.oid::regclass::text not in
                    ('users','user_profiles','app_sessions','app_auth_bindings','auth_invitations','app_auth_challenges')
                    and has_any_column_privilege(client,t.oid,'select,insert,update,references')) then
                raise exception 'table % %',client,t.oid::regclass;
            end if;
        end loop;
    end loop;
    for f in select oid,proname,prosecdef,proowner,proconfig from pg_proc where pronamespace='public'::regnamespace loop
        if has_function_privilege('anon',f.oid,'execute') or has_function_privilege('authenticated',f.oid,'execute')
            or f.proowner<>current_user::regrole
            or (f.prosecdef and not coalesce(f.proconfig @> array['search_path=""'],false))
            or has_function_privilege('service_role',f.oid,'execute') <> (f.proname in (
                'claim_invitation','create_auth_challenge','consume_auth_challenge','open_app_session','admit_user',
                'session_user_info','prepare_google','finish_google','get_runtime_policy','record_usage_review',
                'upload_access','reserve_upload','complete_upload','fail_upload','get_upload_status')) then
            raise exception 'function %',f.oid::regprocedure;
        end if;
    end loop;
end
$$;
