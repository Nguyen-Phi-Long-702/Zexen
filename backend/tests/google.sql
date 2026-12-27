begin;

do $$
declare
    a uuid := gen_random_uuid();
    s uuid := gen_random_uuid();
    other uuid := gen_random_uuid();
    subject text := gen_random_uuid()::text;
    address text := a::text || '@example.invalid';
    nonce text := encode(sha256(uuid_send(gen_random_uuid())), 'hex');
    code text := encode(sha256(uuid_send(gen_random_uuid())), 'hex');
    cid uuid;
    lease timestamptz;
    fn regprocedure;
begin
    foreach fn in array array['public.record_google_creation()',
        'public.prepare_google(uuid,text,text,text,text)',
        'public.finish_google(uuid,text,text,uuid,uuid,text,text,timestamptz,text,text)']::regprocedure[] loop
        if has_function_privilege('anon', fn, 'EXECUTE')
           or has_function_privilege('authenticated', fn, 'EXECUTE')
           or has_function_privilege('service_role',fn,'EXECUTE') = (fn = 'public.record_google_creation()'::regprocedure)
           or not exists (select from pg_proc where oid = fn and prosecdef
                          and proowner = 'postgres'::regrole and proconfig @> array['search_path=""']) then
            raise exception 'invalid privileges';
        end if;
    end loop;
    insert into public.auth_invitations(code_hash,expires_at) values(code,now()+interval '1 hour');
    set local role service_role;
    cid := public.create_auth_challenge(nonce);
    if not public.consume_auth_challenge(cid,nonce) or public.consume_auth_challenge(cid,nonce) then
        raise exception 'invalid challenge';
    end if;
    lease := public.prepare_google(cid,subject,address,code,'fixture_google')::timestamptz;
    reset role;
    insert into auth.users(id,email,created_at,updated_at) values (a,address,now(),now());
    insert into auth.identities(id,user_id,provider,provider_id,identity_data,created_at,updated_at)
    values (gen_random_uuid(),a,'google',subject,jsonb_build_object('sub',subject),now(),now());
    insert into auth.sessions(id,user_id,created_at,updated_at) values (s,a,now(),now());
    set constraints all immediate;
    insert into auth.sessions(id,user_id,created_at,updated_at) values (other,a,now(),now());
    set local role service_role;
    begin
        perform public.finish_google(cid,subject,address,a,other,code,'fixture_google',lease,'v1','v1');
        raise exception 'unproven session';
    exception when raise_exception then
        if sqlerrm <> 'ACCESS_NOT_AVAILABLE' then raise; end if;
    end;
    if exists (select from public.auth_invitations where code_hash=code and consumed_at is not null)
        or exists (select from public.app_sessions where user_id=a) then
        raise exception 'unexpected admission';
    end if;
    perform public.finish_google(cid,subject,address,a,s,code,'fixture_google',lease,'v1','v1');
    if public.prepare_google(cid,subject,address,null,null) <> 'LOGIN' then
        raise exception 'missing binding';
    end if;
    perform public.finish_google(cid,subject,address,a,other,null,null,null,'v1',null);
    begin
        perform public.prepare_google(cid,subject,address,code,'renamed');
        raise exception 'unexpected registration';
    exception when raise_exception then
        if sqlerrm <> 'ACCESS_NOT_AVAILABLE' then raise; end if;
    end;
    if (select count(*) from public.app_sessions where user_id=a) <> 2
       or not exists (select from public.app_auth_bindings where user_id=a
                       and provider_subject=subject and provenance='INVITED_GOOGLE')
       or not exists (select from public.auth_invitations where code_hash=code and consumed_by=a) then
        raise exception 'invalid binding or session';
    end if;
end
$$;

rollback;
