begin;
update public.cleanup_jobs set next_retry_at=now()+interval '1 day';
do $$
declare
    u uuid:=gen_random_uuid();
    k uuid:=gen_random_uuid();
    s uuid:=gen_random_uuid();
    job_id uuid;
    token uuid;
    j jsonb;
    target text;
    stamp timestamptz;
    payload jsonb:=jsonb_build_object('kind','AVATAR','avatar_bytes',100,'avatar_sha256',repeat('a',64),
        'metadata_hash',repeat('b',64));
    old_token uuid;
begin
    insert into auth.users(id) values(u);
    insert into public.users(id,username,display_name,admitted_at,notice_version,notice_accepted_at,role)
        values(u,'cleanup_admin','Test',now(),'poc-email-v1',now(),'admin');
    insert into public.app_auth_bindings(user_id,provider,provider_subject,provenance)
        values(u,'EMAIL',u::text,'ADMIN_REVIEW');
    insert into public.app_sessions(session_id,user_id,provider,provider_subject,expires_at)
        values(s,u,'EMAIL',u::text,now()+interval '168 hours');
    perform public.record_usage_review(jsonb_build_object('plan','Free','unit','credits','reconciled',true,
        'window_start',now()-interval '720 hours','window_end',now(),'measured_at',now(),
        'storage_bytes',10,'actual_credits',1,'forecast_credits',2,'upload_bytes',3000000,'upload_calls',10),true,true);
    old_token:=(public.reserve_upload(u,s,k,payload)->>'token')::uuid;
    if old_token is null or public.claim_cleanup() is not null then raise exception 'active attempt'; end if;
    update public.upload_requests set lease_until=now()-interval '1 second' where request_id=k;
    j:=public.claim_cleanup();
    job_id:=(j->>'id')::uuid;
    token:=(j->>'token')::uuid;
    target:=j->>'key';
    if j->>'safe' is distinct from 'true' or public.claim_cleanup() is not null
        or public.finish_cleanup(job_id,gen_random_uuid(),target,null,'ABSENT',0)
        or public.finish_cleanup(job_id,token,'wrong',null,'ABSENT',0)
        or not public.finish_cleanup(job_id,token,target,null,'ABSENT',0) then raise exception 'claim fencing'; end if;
    if public.reserve_upload(u,s,k,payload)->>'code' is distinct from 'REPLAY' then raise exception 'early release'; end if;
    update public.cleanup_jobs set next_retry_at=now() where id=job_id;
    j:=public.claim_cleanup();
    if public.check_cleanup(job_id,token,target,3) or not public.check_cleanup(job_id,(j->>'token')::uuid,target,3)
        or public.check_cleanup(job_id,(j->>'token')::uuid,target,4)
        or not public.finish_cleanup(job_id,(j->>'token')::uuid,target,3,'DESTROYED',0)
        or public.finish_cleanup(job_id,(j->>'token')::uuid,target,3,'DESTROYED',0)
        then raise exception 'late lookup or lost ACK'; end if;
    if public.reserve_upload(u,s,k,payload)->>'code' is distinct from 'OK' then raise exception 'retry'; end if;
    perform public.fail_upload(u,k,old_token,'{"calls":1,"spent_bytes":20}','STALE_UPLOAD');
    if not exists(select from public.upload_requests where request_id=k and attempt_no=2 and state='UPLOADING'
        and attempt_token<>old_token and attempt_assets#>>'{0,spent_bytes}'='20'
        and attempt_assets#>>'{1,spent_bytes}'='0') then raise exception 'late mutation'; end if;
    target:='cloudinary/image/failed';
    insert into public.cleanup_jobs(operation,provider,target_type,resource_type,public_id,asset_key)
        values('DELETE_IMAGE','cloudinary','ASSET','image','failed',target) returning cleanup_jobs.id into job_id;
    for i in 1..4 loop
        j:=public.claim_cleanup();
        token:=(j->>'token')::uuid;
        if i=1 then
            update public.cleanup_jobs set lease_until=now() where id=job_id;
            if public.finish_cleanup(job_id,token,target,null,'ABSENT',0) or public.claim_cleanup() is not null
                then raise exception 'expired lease'; end if;
        elsif not public.finish_cleanup(job_id,token,target,null,'UNKNOWN',400) then raise exception 'retry %',i;
        end if;
        if not exists(select from public.cleanup_jobs c where c.id=job_id and attempts=i and
            next_retry_at>=updated_at+make_interval(secs=>case i when 1 then 60 when 2 then 400 else 1800 end)
            and state=case when i=4 then 'FAILED' else 'PENDING' end)
            then raise exception 'backoff %',i; end if;
        update public.cleanup_jobs set next_retry_at=now() where id=job_id;
    end loop;
    select updated_at into stamp from public.cleanup_jobs c where c.id=job_id;
    if public.claim_cleanup() is not null then raise exception 'automatic retry exhausted'; end if;
    if public.retry_cleanup(u,s,job_id,target,stamp,false) then raise exception 'unfixed'; end if;
    if not public.retry_cleanup(u,s,job_id,target,stamp,true) then raise exception 'fixed'; end if;
    if public.retry_cleanup(u,s,job_id,target,stamp,true) then raise exception 'repeat'; end if;
    if not exists(select from public.admin_audit_log where target_id=job_id and actor_id=u)
        then raise exception 'missing audit'; end if;
    for n in 2..5 loop
        update public.upload_requests set lease_until=now() where user_id=u;
        if public.reserve_upload(u,s,gen_random_uuid(),payload)->>'code' is distinct from 'OK'
            then raise exception 'avatar rate %',n; end if;
    end loop;
    if public.reserve_upload(u,s,gen_random_uuid(),payload)->>'code' is distinct from 'UPLOAD_RATE_LIMITED'
        then raise exception 'sixth avatar'; end if;
    update public.upload_requests set lease_until=now() where user_id=u;
    if public.reserve_upload(u,s,gen_random_uuid(),jsonb_build_object('caption','Test','hashtags','[]'::jsonb,
        'video_bytes',100,'video_sha256',repeat('1',64),'thumbnail_bytes',42,'thumbnail_sha256',repeat('2',64),
        'metadata_hash',repeat('a',64)))->>'code' is distinct from 'OK'
        then raise exception 'shared rate instead of slots'; end if;
    raise notice 'reclaim, absent, late asset, attempt fencing, expiry, backoff, audit passed';
end
$$;
rollback;
