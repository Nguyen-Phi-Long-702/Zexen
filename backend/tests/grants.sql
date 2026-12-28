do $$
declare
    t record;
    f record;
    client text;
    col record;
    permit_insert text[] := array[
        'users.id','users.username','users.display_name','users.admitted_at','users.notice_version',
        'users.notice_accepted_at','user_profiles.user_id','app_auth_challenges.nonce_hash',
        'app_auth_bindings.user_id','app_auth_bindings.provider','app_auth_bindings.provider_subject',
        'app_auth_bindings.provenance','app_auth_bindings.invitation_id','app_sessions.session_id',
        'app_sessions.user_id','app_sessions.provider','app_sessions.provider_subject',
        'app_sessions.created_at','app_sessions.expires_at'];
    permit_update text[] := array[
        'users.notice_version','users.notice_accepted_at','users.updated_at','auth_invitations.claim_until',
        'auth_invitations.consumed_at','auth_invitations.consumed_by','app_sessions.revoked_at',
        'app_auth_challenges.consumed_at'];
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
    for col in select table_name::text as tbl,column_name::text as field,table_name||'.'||column_name as name
        from information_schema.columns where table_schema='public' loop
        if has_column_privilege('service_role',col.tbl,col.field,'insert') <> (col.name=any(permit_insert))
            or has_column_privilege('service_role',col.tbl,col.field,'update') <> (col.name=any(permit_update))
            or has_column_privilege('service_role',col.tbl,col.field,'references')
            or has_column_privilege('service_role',col.tbl,col.field,'select') <> (col.tbl in
                ('users','user_profiles','app_sessions','app_auth_bindings','auth_invitations','app_auth_challenges'))
            then raise exception 'service role column %',col.name; end if;
    end loop;
    for f in select oid,prosecdef,proowner,proconfig from pg_proc where pronamespace='public'::regnamespace loop
        if has_function_privilege('anon',f.oid,'execute') or has_function_privilege('authenticated',f.oid,'execute')
            or f.proowner<>current_user::regrole
            or (f.prosecdef and not coalesce(f.proconfig @> array['search_path=""'],false))
            or has_function_privilege('service_role',f.oid,'execute') <> coalesce(f.oid in (
                to_regprocedure('public.claim_invitation(text,text)'),
                to_regprocedure('public.create_auth_challenge(text)'),
                to_regprocedure('public.consume_auth_challenge(uuid,text)'),
                to_regprocedure('public.open_app_session(uuid,uuid,text,text,text,text)'),
                to_regprocedure('public.admit_user(uuid,uuid,text,text,text,text,text,text,timestamptz,text,text)'),
                to_regprocedure('public.refresh_app_session(uuid)'),
                to_regprocedure('public.revoke_app_session(uuid,uuid)'),
                to_regprocedure('public.review_auth_binding(uuid,uuid,uuid,timestamptz,timestamptz,uuid,text,text)'),
                to_regprocedure('public.session_user_info(uuid,uuid)'),
                to_regprocedure('public.prepare_google(uuid,text,text,text,text)'),
                to_regprocedure('public.finish_google(uuid,text,text,uuid,uuid,text,text,timestamptz,text,text)'),
                to_regprocedure('public.get_runtime_policy()'),
                to_regprocedure('public.record_usage_review(jsonb,boolean,boolean)'),
                to_regprocedure('public.upload_access(uuid,uuid,uuid,uuid)'),
                to_regprocedure('public.reserve_upload(uuid,uuid,uuid,jsonb)'),
                to_regprocedure('public.upload_progress(uuid,uuid,uuid,jsonb)'),
                to_regprocedure('public.claim_cleanup()'),
                to_regprocedure('public.check_cleanup(uuid,uuid,text,bigint)'),
                to_regprocedure('public.finish_cleanup(uuid,uuid,text,bigint,text,int)'),
                to_regprocedure('public.retry_cleanup(uuid,uuid,uuid,text,timestamptz,boolean)'),
                to_regprocedure('public.read_feed(uuid,uuid,uuid,uuid,int,int,text,boolean)'),
                to_regprocedure('public.record_events(uuid,uuid,jsonb)'),
                to_regprocedure('public.compute_user_profile(uuid,text)'),
                to_regprocedure('public.prepare_profile(uuid,uuid,uuid)'),
                to_regprocedure('public.set_relation(uuid,uuid,text,uuid,boolean)'),
                to_regprocedure('public.comments_api(uuid,uuid,uuid,text,text,int,timestamptz,uuid)'),
                to_regprocedure('public.claim_embedding()'),
                to_regprocedure('public.finish_embedding(uuid,uuid,text,jsonb)'),
                to_regprocedure('public.read_videos(uuid,uuid,uuid,uuid,text,int,timestamptz,uuid)'),
                to_regprocedure('public.change_video(uuid,uuid,uuid,text,boolean,uuid)'),
                to_regprocedure('public.complete_upload(uuid,uuid,uuid,uuid,jsonb)'),
                to_regprocedure('public.fail_upload(uuid,uuid,uuid,jsonb,text)'),
                to_regprocedure('public.get_upload_status(uuid,uuid,uuid)')),false) then
            raise exception 'function %',f.oid::regprocedure;
        end if;
    end loop;
end
$$;
