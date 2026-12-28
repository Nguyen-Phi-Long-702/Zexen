begin;

-- Tạo đối tượng mới cùng vai trò để kiểm tra cả quyền mặc định và quyền kế thừa.
create table public.auth_table_probe (id int);
create sequence public.auth_sequence_probe;
create function public.auth_function_probe() returns int language sql as 'select 1';

do $$
declare
    client text;
    t regclass;
    f regprocedure;
begin
    foreach client in array array['anon','authenticated','service_role'] loop
        if has_any_column_privilege(client, 'public.auth_table_probe', 'SELECT,INSERT,UPDATE,REFERENCES')
            or has_table_privilege(client, 'public.auth_table_probe', 'DELETE,TRUNCATE,TRIGGER')
            or has_sequence_privilege(client, 'public.auth_sequence_probe', 'SELECT,UPDATE,USAGE')
            or has_function_privilege(client, 'public.auth_function_probe()', 'EXECUTE') then
            raise exception 'default privileges: %', client;
        end if;
        foreach t in array array['public.users','public.user_profiles','public.app_sessions',
            'public.app_auth_bindings','public.auth_invitations','public.app_auth_challenges']::regclass[] loop
            if not (select relrowsecurity from pg_class where oid = t)
                or (client <> 'service_role' and (
                    has_any_column_privilege(client, t, 'SELECT,INSERT,UPDATE,REFERENCES')
                    or has_table_privilege(client, t, 'DELETE,TRUNCATE,TRIGGER'))) then
                raise exception 'table privileges: % %', client, t;
            end if;
        end loop;
        foreach f in array array['public.get_runtime_policy()', 'public.claim_invitation(text,text)',
            'public.session_user_info(uuid,uuid)',
            'public.create_auth_challenge(text)', 'public.consume_auth_challenge(uuid,text)',
            'public.open_app_session(uuid,uuid,text,text,text,text)',
            'public.admit_user(uuid,uuid,text,text,text,text,text,text,timestamptz,text,text)']::regprocedure[] loop
            if has_function_privilege(client, f, 'EXECUTE') <> (client = 'service_role')
               or (select prosecdef from pg_proc where oid = f) <>
                  (f in ('public.get_runtime_policy()'::regprocedure,
                         'public.open_app_session(uuid,uuid,text,text,text,text)'::regprocedure)) then
                raise exception 'function privileges: % %', client, f;
            end if;
        end loop;
    end loop;
    if has_column_privilege('service_role','public.users','role','UPDATE,INSERT')
       or has_column_privilege('service_role','public.app_sessions','expires_at','UPDATE') then
        raise exception 'excessive write privileges';
    end if;
end
$$;

do $$
declare
    a uuid := gen_random_uuid();
    b uuid := gen_random_uuid();
    subject_a text := gen_random_uuid()::text;
    subject_b text := gen_random_uuid()::text;
    sid uuid := gen_random_uuid();
    code_a text := encode(sha256(uuid_send(gen_random_uuid()) || uuid_send(gen_random_uuid())), 'hex');
    code_b text := encode(sha256(uuid_send(gen_random_uuid()) || uuid_send(gen_random_uuid())), 'hex');
    nonce text := encode(sha256(uuid_send(gen_random_uuid()) || uuid_send(gen_random_uuid())), 'hex');
    cid uuid;
    lease timestamptz;
    client text;
begin
    insert into auth.users(id) values (a), (b);
    insert into auth.identities(id,user_id,provider,provider_id)
        values(subject_a::uuid,a,'email',a::text),(gen_random_uuid(),b,'google',subject_b);
    insert into auth.sessions(id,user_id,created_at)
        values(sid,a,now()),(subject_a::uuid,a,now()),(subject_b::uuid,b,now());
    insert into public.auth_invitations(code_hash, email_normalized, expires_at)
    values (code_a, 'a@example.invalid', now() + interval '1 hour'), (code_b, null, now() + interval '1 hour');

    set local role service_role;
    if public.claim_invitation(code_a,'b@example.invalid') is not null then
        raise exception 'allowlist';
    end if;
    lease := public.claim_invitation(code_a, 'a@example.invalid');
    if lease is null or public.claim_invitation(code_a,'a@example.invalid') is not null then
        raise exception 'duplicate claim';
    end if;
    perform public.admit_user(a,sid,'EMAIL',subject_a,'Fixture_A','A','a@example.invalid',
                              code_a,lease,'v1','v1');
    if public.session_user_info(a,sid) is distinct from
        jsonb_build_object('id',a,'username','Fixture_A','display_name','A','avatar_url',null)
       or public.session_user_info(b,sid) is not null
       or public.session_user_info(a,gen_random_uuid()) is not null then
        raise exception 'session owner or projection';
    end if;
    if public.claim_invitation(code_a,'a@example.invalid') is not null then
        raise exception 'invite replay';
    end if;
    lease := public.claim_invitation(code_b,null);
    begin
        perform public.admit_user(b,gen_random_uuid(),'EMAIL',subject_b,'fixture_a','B',null,
                                  code_b,lease,'v1','v1');
        raise exception 'username collision';
    exception when unique_violation then null;
    end;
    begin
        perform public.admit_user(b,gen_random_uuid(),'EMAIL',subject_a,'Fixture_B','B',null,
                                  code_b,lease,'v1','v1');
        raise exception 'identity collision';
    exception when unique_violation then null;
    end;
    begin
        perform public.admit_user(b,sid,'GOOGLE',subject_b,'Fixture_B','B',null,code_b,lease,'v1','v1');
        raise exception 'session collision';
    exception when unique_violation then null;
    end;
    if exists (select from public.users where id=b)
       or exists (select from public.auth_invitations where code_hash=code_b and consumed_at is not null) then
        raise exception 'partial admission';
    end if;
    perform public.admit_user(b,subject_b::uuid,'GOOGLE',subject_b,'Fixture_B','B',null,
                              code_b,lease,'v1','v1');
    if (select count(*) from public.user_profiles where user_id in (a,b)) <> 2
       or (select count(*) from public.app_sessions where user_id in (a,b)
            and expires_at-created_at=interval '168 hours') <> 2 then
        raise exception 'incomplete admission';
    end if;
    begin
        insert into public.app_sessions(session_id,user_id,provider,provider_subject,created_at,expires_at)
        values (gen_random_uuid(),a,'GOOGLE',subject_b,now(),now()+interval '168 hours');
        raise exception 'cross-user session';
    exception when foreign_key_violation then null;
    end;
    begin
        perform public.open_app_session(a,gen_random_uuid(),'GOOGLE',subject_b,'v1',null);
        raise exception 'wrong binding';
    exception when raise_exception then
        if sqlerrm <> 'ACCESS_NOT_AVAILABLE' then raise; end if;
    end;
    begin
        perform public.open_app_session(a,gen_random_uuid(),'EMAIL',subject_a,'v2',null);
        raise exception 'missing consent';
    exception when raise_exception then
        if sqlerrm <> 'NOTICE_ACCEPTANCE_REQUIRED' then raise; end if;
    end;
    perform public.open_app_session(a,subject_a::uuid,'EMAIL',subject_a,'v2','v2');
    if (select notice_version from public.users where id=a) <> 'v2' then
        raise exception 'notice';
    end if;
    cid := public.create_auth_challenge(nonce);
    if public.consume_auth_challenge(cid,code_a) then raise exception 'wrong nonce'; end if;
    if not public.consume_auth_challenge(cid,nonce) then raise exception 'nonce rejected'; end if;
    if public.consume_auth_challenge(cid,nonce) then raise exception 'nonce replay'; end if;
    reset role;

    update public.users set role='admin' where id=b;
    update public.users set is_banned=true where id=a;
    if public.session_user_info(a,sid) is not null then raise exception 'ban'; end if;
    update public.users set is_banned=false, account_status='DELETING' where id=a;
    if public.session_user_info(a,sid) is not null then raise exception 'deleting'; end if;
    update public.users set account_status='ACTIVE' where id=a;
    update public.app_sessions set created_at=now()-interval '168 hours', expires_at=now() where session_id=sid;
    if public.session_user_info(a,sid) is not null then raise exception 'expired'; end if;
    update public.app_sessions set created_at=now(), expires_at=now()+interval '168 hours',
        revoked_at=now() where session_id=sid;
    if public.session_user_info(a,sid) is not null then raise exception 'revoked'; end if;
    update public.users set is_banned=true where id=a;
    set local role service_role;
    begin
        perform public.open_app_session(a,gen_random_uuid(),'EMAIL',subject_a,'v2',null);
        raise exception 'banned user';
    exception when raise_exception then
        if sqlerrm <> 'ACCESS_NOT_AVAILABLE' then raise; end if;
    end;
    reset role;
    perform set_config('request.jwt.claims', json_build_object('sub', a, 'role', 'authenticated')::text, true);
    foreach client in array array['anon','authenticated'] loop
        execute format('set local role %I',client);
        begin
            perform 1 from public.users where id=b;
            raise exception 'direct read';
        exception when insufficient_privilege then null;
        end;
        begin
            update public.users set role='admin' where id=a;
            raise exception 'direct update';
        exception when insufficient_privilege then null;
        end;
        begin
            perform public.create_auth_challenge(code_a);
            raise exception 'direct rpc';
        exception when insufficient_privilege then null;
        end;
        reset role;
    end loop;
    if (select role from public.users where id=a) <> 'user'
       or (select role from public.users where id=b) <> 'admin'
       or exists (select from public.app_auth_challenges where nonce_hash=code_a) then
        raise exception 'unauthorized change';
    end if;
end
$$;

rollback;
