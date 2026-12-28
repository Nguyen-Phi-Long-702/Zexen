begin;
do $$
declare
    a uuid := gen_random_uuid();
    u uuid := gen_random_uuid();
    admin_sid uuid := gen_random_uuid();
    s uuid := gen_random_uuid();
    other uuid := gen_random_uuid();
    fresh uuid := gen_random_uuid();
    ident uuid := gen_random_uuid();
    version timestamptz := now();
    before_state jsonb;
    proof jsonb;
    revoked timestamptz;
begin
    insert into auth.users(id,updated_at) values(a,version),(u,version);
    insert into auth.identities(id,user_id,provider,provider_id) values(ident,u,'email',u::text);
    insert into auth.sessions(id,user_id,created_at) values(s,u,now()),(other,u,now());
    insert into public.users(id,username,display_name,admitted_at,notice_version,notice_accepted_at)
        values(a,'reviewer','Tester',now(),'old',now()),(u,'target','Tester',now(),'old',now());
    insert into public.app_auth_bindings(user_id,provider,provider_subject,provenance)
        values(a,'GOOGLE','collision','ADMIN_REVIEW'),(u,'EMAIL',ident::text,'INVITED_EMAIL');
    insert into public.app_sessions(session_id,user_id,provider,provider_subject,expires_at)
        values(admin_sid,a,'GOOGLE','collision',now()+interval '168 hours');
    set local role service_role;
    perform public.open_app_session(u,s,'EMAIL',ident::text,'old',null);
    perform public.open_app_session(u,other,'EMAIL',ident::text,'old',null);
    select jsonb_build_array(to_jsonb(x),to_jsonb(b),to_jsonb(y)) into before_state
        from public.app_sessions x join public.app_auth_bindings b using(user_id)
        join public.users y on y.id = b.user_id where x.session_id = s;
    proof := public.refresh_app_session(s);
    if proof is null or proof->'user'->>'id' is distinct from u::text
       or proof->>'provider_subject' is distinct from ident::text
       or proof is distinct from public.refresh_app_session(s)
       or public.refresh_app_session(gen_random_uuid()) is not null
       or public.revoke_app_session(a,s) then raise exception 'session proof'; end if;
    if before_state is distinct from (select jsonb_build_array(to_jsonb(x),to_jsonb(b),to_jsonb(y))
        from public.app_sessions x join public.app_auth_bindings b using(user_id)
        join public.users y on y.id = b.user_id where x.session_id = s) then
        raise exception 'refresh changed session, binding or notice';
    end if;
    if not public.revoke_app_session(u,other) then raise exception 'revoke'; end if;
    select revoked_at into revoked from public.app_sessions where session_id = other;
    if revoked is null or not public.revoke_app_session(u,other)
        or public.refresh_app_session(other) is not null
        or public.session_user_info(u,other) is not null
        or public.reserve_upload(u,other,gen_random_uuid(),'{}')->>'code' is distinct from 'ACCESS_NOT_AVAILABLE'
        then raise exception 'revoked guard'; end if;
    if (select revoked_at from public.app_sessions where session_id = other) is distinct from revoked then
        raise exception 'repeat changed revoke'; end if;
    reset role;
    begin
        update public.app_auth_bindings set provider_subject = 'other' where user_id = u;
        raise exception 'missing session FK';
    exception when foreign_key_violation then null;
    end;
    insert into auth.identities(id,user_id,provider,provider_id) values(gen_random_uuid(),u,'google','collision');
    if public.refresh_app_session(s) is not null then raise exception 'auto-link'; end if;
    delete from auth.identities where user_id = u and provider = 'email';
    select id into ident from auth.identities where user_id = u;
    begin
        perform public.review_auth_binding(a,admin_sid,u,version,version,ident,'GOOGLE','collision');
        raise exception 'regular user';
    exception when raise_exception then
        if sqlerrm <> 'ACCESS_NOT_AVAILABLE' then raise; end if;
    end;
    update public.users set role = 'admin' where id = a;
    set local role service_role;
    begin
        perform public.review_auth_binding(a,admin_sid,u,version,version,ident,'GOOGLE','collision');
        raise exception 'collision';
    exception when unique_violation then null;
    end;
    reset role;
    if (select count(*) from public.app_sessions where user_id = u) <> 2
        or public.session_user_info(u,s) is null or exists(select from public.admin_audit_log where target_id = u)
        then raise exception 'partial review'; end if;
    update auth.identities set provider_id = 'reviewed' where user_id = u;
    begin
        perform public.review_auth_binding(a,admin_sid,u,version,version,ident,'GOOGLE','unverified');
        raise exception 'subject not confirmed';
    exception when raise_exception then
        if sqlerrm <> 'ACCESS_NOT_AVAILABLE' then raise; end if;
    end;
    begin
        perform public.review_auth_binding(a,admin_sid,u,version,version-interval '1 second',ident,'GOOGLE','reviewed');
        raise exception 'stale evidence';
    exception when raise_exception then
        if sqlerrm <> 'ACCESS_NOT_AVAILABLE' then raise; end if;
    end;
    set local role service_role;
    perform public.review_auth_binding(a,admin_sid,u,version,version,ident,'GOOGLE','reviewed');
    if exists(select from public.app_sessions where user_id = u)
        or public.session_user_info(u,s) is not null or public.refresh_app_session(s) is not null
        or not exists(select from public.app_auth_bindings where user_id = u and provenance = 'ADMIN_REVIEW'
                      and provider = 'GOOGLE' and provider_subject = 'reviewed' and invitation_id is null)
        then raise exception 'old access'; end if;
    begin
        perform public.open_app_session(u,s,'GOOGLE','reviewed','new','new');
        raise exception 'old provider session';
    exception when raise_exception then
        if sqlerrm <> 'ACCESS_NOT_AVAILABLE' then raise; end if;
    end;
    reset role;
    if (select count(*) from public.admin_audit_log where actor_id=a and target_id=u
        and action='REVIEW_AUTH_BINDING' and result_code='REVOKED') <> 1
        or (select notice_version from public.users where id = u) <> 'old' then raise exception 'audit'; end if;
    insert into auth.sessions(id,user_id,created_at) values(fresh,u,clock_timestamp());
    perform public.open_app_session(u,fresh,'GOOGLE','reviewed','new','new');
    if public.refresh_app_session(fresh)->>'provenance' is distinct from 'ADMIN_REVIEW'
        then raise exception 'fresh login'; end if;
    update auth.users set encrypted_password='fixture' where id=u;
    if public.refresh_app_session(fresh) is not null then raise exception 'extra credential'; end if;
    update auth.users set encrypted_password=null where id=u;
    update public.app_sessions set created_at=now()-interval '168 hours',expires_at=now() where session_id=fresh;
    if public.refresh_app_session(fresh) is not null then raise exception 'expired'; end if;
end
$$;
rollback;
