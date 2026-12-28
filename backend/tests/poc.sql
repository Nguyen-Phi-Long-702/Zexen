begin;
do $$
declare
    u uuid := gen_random_uuid();
    v uuid := gen_random_uuid();
    k uuid := gen_random_uuid();
    token uuid := gen_random_uuid();
    inv uuid;
begin
    insert into auth.users(id) values(u);
    insert into public.users(id,username,display_name,admitted_at,notice_version,notice_accepted_at,video_count)
        values(u,'upgrade_fixture','Test',now(),'poc-email-v1',now(),1);
    insert into public.user_profiles(user_id) values(u);
    insert into public.auth_invitations(code_hash,expires_at,consumed_at,consumed_by)
        values(repeat('c',64),now()+interval '1 hour',now(),u) returning id into inv;
    insert into public.app_auth_bindings(user_id,provider,provider_subject,provenance,invitation_id)
        values(u,'EMAIL',u::text,'INVITED_EMAIL',inv);
    insert into public.app_sessions(session_id,user_id,provider,provider_subject,expires_at,revoked_at)
        values(gen_random_uuid(),u,'EMAIL',u::text,now()+interval '168 hours',now());
    perform public.create_auth_challenge(repeat('d',64));
    insert into public.videos(id,user_id,upload_request_id,caption,hashtags,status,video_url,thumbnail_url,
        cloudinary_public_id,thumbnail_public_id,duration_ms,bytes,width,height,codec)
        values(v,u,k,'Biển','{Biển,Biển}','PUBLISHED','https://example.invalid/v','https://example.invalid/t',
            'sample','cover',3000,100,360,640,'h264');
    insert into public.upload_requests(user_id,request_id,kind,video_id,metadata_hash,primary_bytes,primary_sha256,
        thumbnail_bytes,thumbnail_sha256,state,attempt_no,attempt_token,attempt_assets)
        values(u,k,'VIDEO',v,repeat('a',64),100,repeat('b',64),30,repeat('c',64),'SUCCEEDED',1,token,
            jsonb_build_array(jsonb_build_object('token',token,'provider','cloudinary','usage_day',current_date,
                'reserved_bytes',200,'spent_bytes',130,'resolved',true,
                'video',jsonb_build_object('resource_type','video','public_id','sample'),
                'thumbnail',jsonb_build_object('resource_type','image','public_id','cover'))));
    insert into public.cleanup_jobs(operation,provider,target_type,resource_type,public_id,asset_key)
        values('DELETE_IMAGE','cloudinary','ASSET','image','old','cloudinary/image/old');
    perform public.record_usage_review(jsonb_build_object('reconciled',false,'measured_at',now()),false,false);
end
$$;
commit;

create temporary table prior_data (name text, data jsonb);
do $$
declare
    t text;
begin
    for t in select tablename from pg_tables where schemaname='public' loop
        execute format('insert into prior_data select %L,to_jsonb(x) from public.%I x',t,t);
    end loop;
    if (select count(distinct name) from prior_data)<>10 then raise exception 'incomplete fixture'; end if;
end
$$;
