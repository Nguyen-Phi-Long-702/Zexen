begin;

-- Chỉ giữ hai bản ghi giả trong bộ nhớ giữa hai giao dịch con.
do $$
declare
    subject uuid := gen_random_uuid();
    identity_id uuid := gen_random_uuid();
    principal auth.users%rowtype;
    credential auth.identities%rowtype;
begin
    begin
        insert into auth.users (id, email, aud, role, created_at, updated_at)
        values (subject, subject::text || '@example.invalid', 'authenticated', 'authenticated', now(), now());
        insert into auth.identities (id, user_id, provider, provider_id, identity_data, created_at, updated_at)
        values (identity_id, subject, 'email', subject::text,
                jsonb_build_object('sub',subject,'email',subject::text || '@example.invalid'), now(), now());
        select * into strict principal from auth.users where id=subject;
        select * into strict credential from auth.identities where id=identity_id;
        raise sqlstate 'ZX001';
    exception when sqlstate 'ZX001' then null;
    end;

    insert into auth.users (id, email, aud, role, created_at, updated_at)
    values (principal.id, principal.email, principal.aud, principal.role, principal.created_at, principal.updated_at);
    insert into auth.identities (id, user_id, provider, provider_id, identity_data, created_at, updated_at)
    values (credential.id, credential.user_id, credential.provider, credential.provider_id,
            credential.identity_data, credential.created_at, credential.updated_at);
    if not exists (
        select from auth.users u join auth.identities i on i.user_id=u.id
        where u.id=subject and i.id=identity_id and i.provider='email' and i.provider_id=subject::text
    ) or exists (select from auth.sessions where user_id=subject)
      or exists (select from auth.refresh_tokens where user_id=subject::text) then
        raise exception 'identity mismatch or unexpected session';
    end if;
end
$$;

rollback;
