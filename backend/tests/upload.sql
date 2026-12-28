begin;

do $$
declare
    u uuid := gen_random_uuid();
    s uuid := gen_random_uuid();
    k uuid := gen_random_uuid();
    token uuid;
    result jsonb;
    data jsonb := jsonb_build_object('caption','Đà Nẵng','hashtags',jsonb_build_array('Biển','Biển'),
        'video_bytes',100,'video_sha256',repeat('1',64),'thumbnail_bytes',42,'thumbnail_sha256',repeat('2',64),
        'metadata_hash',repeat('a',64));
    meter jsonb := '{"spent_bytes":100,"calls":1}';
    snapshot jsonb := jsonb_build_object('plan','Free','unit','credits','reconciled',true,
        'window_start',now()-interval '720 hours','window_end',now(),'measured_at',now(),
        'storage_bytes',10,'actual_credits',1,'forecast_credits',2,
        'upload_bytes',3000000,'upload_calls',8);
    fn regprocedure;
    tbl regclass;
begin
    foreach tbl in array array['public.videos','public.upload_requests','public.cleanup_jobs',
        'public.operational_usage_daily']::regclass[] loop
        if not (select relrowsecurity from pg_class where oid=tbl)
            or has_table_privilege('anon',tbl,'select,insert,update,delete')
            or has_table_privilege('authenticated',tbl,'select,insert,update,delete')
            or has_table_privilege('service_role',tbl,'insert,update,delete') then raise exception 'table grants'; end if;
    end loop;
    for fn in select oid from pg_proc where pronamespace='public'::regnamespace and proname in
        ('reserve_upload','complete_upload','fail_upload','settle_upload','upload_access','record_usage_review',
         'get_runtime_policy','video_search_vector') loop
        if has_function_privilege('anon',fn,'execute') or has_function_privilege('authenticated',fn,'execute')
            then raise exception 'RPC grants'; end if;
    end loop;
    insert into auth.users(id) values(u);
    insert into public.users(id,username,display_name,admitted_at,notice_version,notice_accepted_at)
        values(u,'video_fixture','Test',now(),'old',now());
    insert into public.app_auth_bindings(user_id,provider,provider_subject,provenance)
        values(u,'EMAIL',u::text,'ADMIN_REVIEW');
    insert into public.app_sessions(session_id,user_id,provider,provider_subject,expires_at)
        values(s,u,'EMAIL',u::text,now()+interval '168 hours');
    set local role service_role;
    perform public.record_usage_review(null,false,false);
    if public.reserve_upload(u,s,k,data)->>'code'<>'NOTICE_ACCEPTANCE_REQUIRED' then raise exception 'notice'; end if;
    update public.users set notice_version='poc-email-v1' where id=u;
    if public.reserve_upload(u,s,k,data)->>'code'<>'DEMO_BUDGET_PAUSED' then raise exception 'budget'; end if;
    perform public.record_usage_review(snapshot,true,false);
    if public.reserve_upload(u,gen_random_uuid(),k,data)->>'code'<>'ACCESS_NOT_AVAILABLE' then raise exception 'session'; end if;
    result := public.reserve_upload(u,s,k,data);
    token := (result->>'token')::uuid;
    if token is null or public.reserve_upload(u,s,k,data)->>'code'<>'REPLAY'
        or public.reserve_upload(u,s,gen_random_uuid(),data)->>'code'<>'UPLOAD_BUSY'
        or public.reserve_upload(u,s,k,data||'{"metadata_hash":"other"}')->>'code'<>'IDEMPOTENCY_CONFLICT'
        then raise exception 'reserve'; end if;
    reset role;
    set constraints all immediate;
    begin
        update public.upload_requests set video_id=gen_random_uuid() where request_id=k;
        raise exception 'wrong video accepted';
    exception when foreign_key_violation then null;
    end;
    set constraints all deferred;
    if not exists(select from public.upload_requests where request_id=k and user_id=u
        and attempt_assets->0->'thumbnail'->>'resource_type'='image'
        and attempt_assets->0->'video'->>'resource_type'='video'
        and (attempt_assets->0->>'reserved_bytes')::int=131214) then raise exception 'inventory'; end if;
    set local role service_role;
    perform public.fail_upload(u,k,token,meter,'INVALID_FILE');
    perform public.fail_upload(u,k,token,meter,'INVALID_FILE');
    if public.reserve_upload(u,s,k,data)->>'code'<>'REPLAY' then raise exception 'unresolved'; end if;
    reset role;
    if (select count(*) from public.cleanup_jobs where public_id like '%'||token||'%')<>2
        or (select outbound_bytes from public.operational_usage_daily where provider='cloudinary'
            and usage_day=(now() at time zone 'UTC')::date)<>100
        or not exists(select from public.videos where upload_request_id=k and status='FAILED') then
        raise exception 'failure accounting'; end if;
    update public.upload_requests set lease_until=now()-interval '1 second',
        attempt_assets=jsonb_set(attempt_assets,'{0,resolved}','true') where request_id=k;
    result := public.reserve_upload(u,s,k,data);
    perform public.fail_upload(u,k,token,meter,'INVALID_FILE');
    token := (result->>'token')::uuid;
    select jsonb_build_object('spent_bytes',500,'calls',2,
        'video', (attempt_assets->1->'video')||'{"version":1}',
        'thumbnail',(attempt_assets->1->'thumbnail')||'{"version":2}') into meter
        from public.upload_requests where request_id=k;
    if token is null or public.complete_upload(u,s,k,token,meter)->>'code' is distinct from 'PENDING'
        or public.complete_upload(u,s,k,null,null)->>'status' is distinct from 'PROCESSING'
        then raise exception 'retry'; end if;
    perform public.fail_upload(u,k,token,meter,'STORAGE_UNAVAILABLE');
    if exists(select from public.cleanup_jobs where public_id like '%'||token||'%')
        or exists(select from public.videos where upload_request_id=k and (video_url is not null or status<>'PROCESSING'))
        then raise exception 'lost ACK'; end if;
    update public.app_sessions set revoked_at=now() where session_id=s;
    if public.complete_upload(u,s,k,null,null)->>'code'<>'ACCESS_NOT_AVAILABLE' then raise exception 'revocation'; end if;
end
$$;

rollback;
