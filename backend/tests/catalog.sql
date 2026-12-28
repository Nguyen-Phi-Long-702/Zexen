select table_name,string_agg(column_name||':'||udt_name||
    case when is_nullable='YES' then '?' else '' end||coalesce('='||column_default,''),', ' order by ordinal_position)
    from information_schema.columns where table_schema='public' group by table_name order by table_name;
select conrelid::regclass,pg_get_constraintdef(oid) from pg_constraint
    where connamespace='public'::regnamespace order by 1,2;
select indexdef from pg_indexes where schemaname='public' order by indexname;
select pg_get_triggerdef(oid) from pg_trigger where not tgisinternal order by 1;
\dp public.*
\df public.*
\ddp
begin;
do $$
declare
    expected text[] := array['users','user_profiles','app_sessions','app_auth_bindings','auth_invitations',
        'app_auth_challenges','videos','upload_requests','likes','favorites','follows','comments','watch_events',
        'daily_video_views','blocks','reports','cleanup_jobs','feed_sessions','operational_usage_daily',
        'admin_audit_log','deletion_markers'];
    a uuid := gen_random_uuid();
    b uuid := gen_random_uuid();
    k uuid := gen_random_uuid();
    av uuid := gen_random_uuid();
    v uuid := gen_random_uuid();
    op uuid := gen_random_uuid();
    job uuid := gen_random_uuid();
    token uuid := gen_random_uuid();
    c uuid := gen_random_uuid();
    inv jsonb := jsonb_build_object('provider','cloudinary','usage_day',current_date,'token',token,
        'reserved_bytes',200,'spent_bytes',130,'resolved',true);
begin
    if (select array_agg(tablename::text order by tablename) from pg_tables where schemaname='public')
        is distinct from array(select unnest(expected) order by 1)
        or (select array_agg(sequencename::text) from pg_sequences where schemaname='public')
            is distinct from array['watch_events_id_seq'] then raise exception 'catalog mismatch'; end if;
    if (select count(*) from pg_constraint where contype='f' and condeferrable and condeferred
        and confdeltype='a' and conrelid in ('public.videos'::regclass,'public.upload_requests'::regclass))<>3
        then raise exception 'deferred links'; end if;
    insert into auth.users(id) values(a),(b);
    insert into public.users(id,username,display_name,admitted_at,notice_version,notice_accepted_at)
        values(a,'catalog_a','A',now(),'v1',now()),(b,'catalog_b','B',now(),'v1',now());
    insert into public.upload_requests(user_id,request_id,kind,expected_avatar_version,metadata_hash,
        primary_bytes,primary_sha256,state,attempt_no,attempt_token,attempt_assets)
        values(a,av,'AVATAR',0,repeat('a',64),10,repeat('b',64),'SUCCEEDED',1,token,
            jsonb_build_array(inv||'{"avatar":{"resource_type":"image","public_id":"pic"}}'::jsonb));
    begin
        insert into public.videos(id,user_id,upload_request_id,caption,hashtags,status)
            values(v,a,av,'Test','{}','UPLOADING');
        set constraints all immediate;
        raise exception 'video linked to avatar';
    exception when foreign_key_violation then null;
    end;
    insert into public.videos(id,user_id,upload_request_id,caption,hashtags,status)
        values(v,a,k,'Test','{Bien}','UPLOADING');
    begin
        insert into public.upload_requests(user_id,request_id,kind,video_id,metadata_hash,primary_bytes,
            primary_sha256,thumbnail_bytes,thumbnail_sha256,state,attempt_no,attempt_token,attempt_assets)
            values(b,k,'VIDEO',v,repeat('a',64),100,repeat('b',64),30,repeat('c',64),'UPLOADING',1,token,
                jsonb_build_array(inv||'{"video":{"resource_type":"video","public_id":"vid"},
                    "thumbnail":{"resource_type":"image","public_id":"img"}}'::jsonb));
        set constraints all immediate;
        raise exception 'wrong owner';
    exception when foreign_key_violation then null;
    end;
    insert into public.upload_requests(user_id,request_id,kind,video_id,metadata_hash,primary_bytes,
        primary_sha256,thumbnail_bytes,thumbnail_sha256,state,attempt_no,attempt_token,attempt_assets)
        values(a,k,'VIDEO',v,repeat('a',64),100,repeat('b',64),30,repeat('c',64),'UPLOADING',1,token,
            jsonb_build_array(inv||'{"video":{"resource_type":"video","public_id":"vid"},
                "thumbnail":{"resource_type":"image","public_id":"img"}}'::jsonb));
    set constraints all immediate;
    begin
        update public.upload_requests set attempt_assets=jsonb_set(attempt_assets,'{0,spent_bytes}','201') where request_id=k;
        raise exception 'overspend';
    exception when check_violation then null;
    end;
    update public.videos set status='PUBLISHED',video_url='https://example.invalid/v',thumbnail_url='https://example.invalid/t',
        cloudinary_public_id='vid',thumbnail_public_id='img',duration_ms=3000,bytes=100,width=360,height=640,codec='h264'
        where id=v;
    update public.videos set status='HIDDEN',owner_hidden=true where id=v;
    if (select video_count from public.users where id=a)<>0 then raise exception 'hide'; end if;
    update public.videos set status='PUBLISHED',owner_hidden=false where id=v;
    insert into public.likes values(b,v),(b,v) on conflict do nothing;
    insert into public.comments(user_id,video_id,content) values(b,v,repeat('ế',500));
    insert into public.follows values(b,a),(b,a) on conflict do nothing;
    begin
        insert into public.watch_events(user_id,event_id,video_id,event_type,watch_duration_ms,video_duration_ms)
            values(b,c,v,'watch',2999,3000);
        raise exception 'short watch';
    exception when check_violation then null;
    end;
    insert into public.watch_events(user_id,event_id,video_id,event_type,watch_duration_ms,video_duration_ms)
        values(b,c,v,'watch',3000,3000),(b,c,v,'watch',3000,3000) on conflict do nothing;
    if (select count(*) from public.watch_events where user_id=b)<>1 then raise exception 'duplicate'; end if;
    insert into public.daily_video_views values(b,v),(b,v) on conflict do nothing;
    delete from public.watch_events where user_id=b;
    if not exists(select from public.videos where id=v and like_count=1 and view_count=1 and comment_count=1
        and search_vector @@ to_tsquery('simple','bien'))
        or not exists(select from public.users where id=a and video_count=1 and follower_count=1)
        or not exists(select from public.users where id=b and following_count=1) then raise exception 'counters'; end if;
    insert into public.feed_sessions(user_id,creation_id,mode,replay,page_size,items,cold_start,initial_empty_reason)
        values(b,c,'hybrid',false,10,'[]',true,'ALL_SEEN');
    begin
        update public.feed_sessions set initial_empty_reason=null where creation_id=c;
        raise exception 'lost empty reason';
    exception when check_violation then null;
    end;
    insert into public.admin_audit_log(actor_id,action,target_type,target_id,result_code)
        values(a,'DELETE','USER',b,'ACCEPTED');
    insert into public.deletion_markers(operation_id,subject_user_id,inventory)
        values(op,b,jsonb_build_array(jsonb_build_object('target_key','supabase/'||b,'job_id',job,
            'request_id',null,'attempt_token',null,'settle_after',null)));
    insert into public.cleanup_jobs(id,operation,provider,target_type,auth_user_id,auth_key,deletion_operation_id)
        values(job,'DELETE_AUTH_USER','supabase','AUTH_USER',b,'supabase/'||b,op);
    begin
        delete from public.deletion_markers where operation_id=op;
        raise exception 'orphan job';
    exception when foreign_key_violation then null;
    end;
    set constraints all deferred;
    delete from auth.users where id=b;
    if not exists(select from public.videos where id=v and like_count=0 and view_count=0 and comment_count=0)
        or (select follower_count from public.users where id=a)<>0 then raise exception 'cascade counters'; end if;
    delete from auth.users where id=a;
    set constraints all immediate;
    if exists(select from public.videos where id=v) or exists(select from public.feed_sessions where user_id=b)
        or not exists(select from public.admin_audit_log where target_id=b)
        or not exists(select from public.deletion_markers m join public.cleanup_jobs j on j.deletion_operation_id=m.operation_id
            where j.id=job and m.inventory->0->>'job_id'=job::text) then raise exception 'cascade'; end if;
    raise notice '21 tables, deferred owner/kind, counters, inventory and cascade OK';
end
$$;
rollback;
