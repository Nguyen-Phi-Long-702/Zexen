begin;

-- Dữ liệu tổng hợp và khóa dùng một lần chỉ tồn tại trong giao dịch thử.
do $$
declare
    kind text;
    uid uuid;
    iid uuid;
    sub_id text;
    address text;
    passphrase text := encode(extensions.gen_random_bytes(32), 'hex');
    packet bytea;
    restored jsonb;
begin
    foreach kind in array array['email','google'] loop
        uid := gen_random_uuid();
        iid := gen_random_uuid();
        sub_id := case when kind='email' then uid::text else gen_random_uuid()::text end;
        address := uid::text || '@example.invalid';
        begin
            insert into auth.users(id,email,aud,role,created_at,updated_at)
            values(uid,address,'authenticated','authenticated',now(),now());
            insert into auth.identities(id,user_id,provider,provider_id,identity_data,created_at,updated_at)
            values(iid,uid,kind,sub_id,jsonb_build_object('sub',sub_id,'email',address),now(),now());
            insert into auth.sessions(id,user_id,created_at,updated_at)
            values(gen_random_uuid(),uid,now(),now());

            select extensions.pgp_sym_encrypt(jsonb_build_object(
                'principal', jsonb_build_object('id',u.id,'email',u.email,'aud',u.aud,'role',u.role,
                    'created_at',u.created_at,'updated_at',u.updated_at),
                'identity', jsonb_build_object('id',i.id,'user_id',i.user_id,'provider',i.provider,
                    'provider_id',i.provider_id,'identity_data',i.identity_data,
                    'created_at',i.created_at,'updated_at',i.updated_at)
            )::text,passphrase,'cipher-algo=aes256') into strict packet
            from auth.users u join auth.identities i on i.user_id=u.id where u.id=uid;
            raise sqlstate 'ZX001';
        exception when sqlstate 'ZX001' then null;
        end;

        if exists (select from auth.users where id=uid)
           or exists (select from auth.identities where id=iid) then
            raise exception 'source still present';
        end if;
        restored := extensions.pgp_sym_decrypt(packet,passphrase)::jsonb;
        insert into auth.users(id,email,aud,role,created_at,updated_at)
        select id,email,aud,role,created_at,updated_at
        from jsonb_populate_record(null::auth.users,restored->'principal');
        insert into auth.identities(id,user_id,provider,provider_id,identity_data,created_at,updated_at)
        select id,user_id,provider,provider_id,identity_data,created_at,updated_at
        from jsonb_populate_record(null::auth.identities,restored->'identity');
        set constraints all immediate;

        if not exists (
            select from auth.users u join auth.identities i on i.user_id=u.id
            where u.id=uid and u.email=address and i.id=iid and i.provider=kind
              and i.provider_id=sub_id and i.identity_data->>'sub'=sub_id
        ) or exists (select from auth.sessions where user_id=uid)
          or exists (select from auth.refresh_tokens where user_id=uid::text)
          or exists (select from public.users where id=uid)
          or exists (select from public.app_sessions where user_id=uid) then
            raise exception 'unexpected identity, admission or session for %',kind;
        end if;
    end loop;
end
$$;

rollback;
