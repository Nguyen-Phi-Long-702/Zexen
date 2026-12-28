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
    first_reserved timestamptz;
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
         'get_runtime_policy','video_search_vector','get_upload_status') loop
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
    perform public.upload_progress(u,k,token,'{"spent_bytes":90,"calls":1}');
    perform public.upload_progress(u,k,token,'{"spent_bytes":50,"calls":0}');
    perform public.fail_upload(u,k,token,meter,'INVALID_FILE');
    perform public.fail_upload(u,k,token,meter,'INVALID_FILE');
    if public.reserve_upload(u,s,k,data)->>'code'<>'REPLAY' then raise exception 'unresolved'; end if;
    result := public.get_upload_status(u,s,k);
    if result->>'state' is distinct from 'FAILED' or result->>'cleanup_pending' is distinct from 'true'
        or result->>'error_code' is distinct from 'INVALID_FILE' then raise exception 'failed status'; end if;
    reset role;
    if (select count(*) from public.cleanup_jobs where public_id like '%'||token||'%')<>2
        or (select outbound_bytes from public.operational_usage_daily where provider='cloudinary'
            and usage_day=(now() at time zone 'UTC')::date)<>100
        or not exists(select from public.videos where upload_request_id=k and status='FAILED') then
        raise exception 'failure accounting'; end if;
    update public.cleanup_jobs set state='DONE' where public_id like '%'||token||'%';
    update public.upload_requests set lease_until=now()-interval '1 second',
        attempt_assets=jsonb_set(attempt_assets,'{0,resolved}','true') where request_id=k;
    select reserved_at into first_reserved from public.upload_requests where user_id=u and request_id=k;
    result := public.reserve_upload(u,s,k,data);
    if (select reserved_at from public.upload_requests where user_id=u and request_id=k) is distinct from first_reserved
        then raise exception 'retry moved reservation'; end if;
    perform public.fail_upload(u,k,token,meter,'INVALID_FILE');
    token := (result->>'token')::uuid;
    select jsonb_build_object('spent_bytes',500,'calls',2,'cloud','fixture',
        'video', (attempt_assets->1->'video')||
            '{"asset_id":"v","version":1,"format":"mp4","bytes":100,"video":{"codec":"h264"},"duration":3,"width":360,"height":640}',
        'thumbnail',(attempt_assets->1->'thumbnail')||
            '{"asset_id":"t","version":2,"format":"jpg","bytes":42,"width":180,"height":320}',
        'delivery',jsonb_build_object(
            'video_url','https://res.cloudinary.com/fixture/video/upload/fl_original/v1/'||
                (attempt_assets->1->'video'->>'public_id')||'.mp4',
            'thumbnail_url','https://res.cloudinary.com/fixture/image/upload/fl_original/v2/'||
                (attempt_assets->1->'thumbnail'->>'public_id')||'.jpg')) into meter
        from public.upload_requests where request_id=k;
    for i in 1..6 loop
        begin
            case i
                when 1 then update public.app_sessions set revoked_at=now() where session_id=s;
                when 2 then update public.users set is_banned=true where id=u;
                when 3 then update public.users set account_status='DELETING' where id=u;
                when 4 then
                    delete from public.app_sessions where user_id=u;
                    update public.app_auth_bindings set provider_subject=gen_random_uuid()::text where user_id=u;
                when 5 then update public.upload_requests set lease_until=now() where request_id=k;
                when 6 then update public.videos set status='DELETED' where upload_request_id=k;
            end case;
            result := public.complete_upload(u,s,k,token,meter);
            if result->>'code' is distinct from (case when i<=4 then 'ACCESS_NOT_AVAILABLE' else 'STALE_UPLOAD' end)
                or exists(select from public.videos where upload_request_id=k and status='PUBLISHED')
                or (select count(*) from public.cleanup_jobs where public_id like '%'||token||'%')<>2 then
                raise exception 'unguarded commit %',i;
            end if;
            raise sqlstate 'Z0001';
        exception when sqlstate 'Z0001' then null;
        end;
    end loop;
    if token is null or public.complete_upload(u,s,k,token,meter)->>'code' is distinct from 'DONE'
        then raise exception 'retry'; end if;
    if public.complete_upload(u,s,k,null,null)->>'status' is distinct from 'PUBLISHED'
        or public.complete_upload(u,s,k,token,meter)->>'code' is distinct from 'STALE_UPLOAD'
        then raise exception 'duplicate publish'; end if;
    result := public.get_upload_status(u,s,k);
    if result->>'state' is distinct from 'SUCCEEDED' or result->>'status' is distinct from 'PUBLISHED'
        or result->>'cleanup_pending' is distinct from 'false' or result->>'embedding_status' is distinct from 'PENDING'
        or result->'resource'->>'id' is distinct from result->>'video_id' or result->'resource'->>'kind'<>'VIDEO'
        or public.get_upload_status(u,s,gen_random_uuid()) is not null then raise exception 'owner status'; end if;
    perform public.fail_upload(u,k,token,meter,'STORAGE_UNAVAILABLE');
    if exists(select from public.cleanup_jobs where public_id like '%'||token||'%')
        or (select video_count from public.users where id=u)<>1
        or not exists(select from public.videos where upload_request_id=k and video_url=meter->'delivery'->>'video_url'
            and status='PUBLISHED' and duration_ms=3000 and bytes=100)
        then raise exception 'lost ACK'; end if;
    declare
        other uuid := gen_random_uuid();
        other_session uuid := gen_random_uuid();
        avatar uuid := gen_random_uuid();
    begin
        insert into auth.users(id) values(other);
        insert into public.users(id,username,display_name,admitted_at,notice_version,notice_accepted_at)
            values(other,'other_fixture','Test',now(),'poc-email-v1',now());
        insert into public.app_auth_bindings(user_id,provider,provider_subject,provenance)
            values(other,'EMAIL',other::text,'ADMIN_REVIEW');
        insert into public.app_sessions(session_id,user_id,provider,provider_subject,expires_at)
            values(other_session,other,'EMAIL',other::text,now()+interval '168 hours');
        if public.get_upload_status(other,other_session,k) is not null then raise exception 'other owner'; end if;
        declare
            vid uuid:=(public.get_upload_status(u,s,k)->>'video_id')::uuid;
            hold text;
            second_hold text;
        begin
            -- Cách ly corpus PoC cũ của đường nâng cấp trong transaction luôn rollback.
            update public.users set is_banned=true where id not in (u,other);
            declare
                note_id uuid;
                notes jsonb;
                rest jsonb;
            begin
                for i in 1..2 loop
                    notes:=public.comments_api(other,other_session,vid,'POST',repeat('á',500),null,null,null);
                    if notes->>'code' is distinct from 'CREATED' or (notes->>'comment_count')::int<>i
                        then raise exception 'comment count'; end if;
                end loop;
                notes:=public.comments_api(u,s,vid,'GET',null,1,null,null);
                note_id:=(notes#>>'{items,0,id}')::uuid;
                rest:=public.comments_api(u,s,vid,'GET',null,1,(notes#>>'{items,0,created_at}')::timestamptz,note_id);
                if jsonb_array_length(rest->'items') is distinct from 1
                    or rest#>>'{items,0,id}' is distinct from notes#>>'{items,1,id}'
                    or public.comments_api(u,s,note_id,'DELETE',null,null,null,null)->>'code' is distinct from 'NOT_FOUND'
                    then raise exception 'comment page or permissions'; end if;
                update public.users set is_banned=true where id=other;
                if public.comments_api(u,s,vid,'GET',null,1,null,null)->'items' is distinct from '[]'::jsonb
                    then raise exception 'banned author'; end if;
                update public.users set is_banned=false where id=other;
                perform public.change_video(u,s,vid,'OWNER',true,null);
                if public.comments_api(other,other_session,vid,'POST','test',null,null,null)->>'code'
                    is distinct from 'NOT_FOUND' then raise exception 'comment hidden'; end if;
                for i in 1..2 loop
                    if public.comments_api(other,other_session,note_id,'DELETE',null,null,null,null)->>'code'
                        is distinct from 'EMPTY' then raise exception 'delete hidden'; end if;
                end loop;
                if (select comment_count from public.videos where id=vid)<>1 then raise exception 'comment replay'; end if;
                raise exception sqlstate 'ZX022';
            exception when sqlstate 'ZX022' then null;
            end;
            declare
                ver bigint;
                ack jsonb;
            begin
                select input_version into ver from public.users where id=other;
                for i in 1..20 loop
                    ack:=public.set_relation(other,other_session,'like',vid,true);
                    if ack->>'like_count' is distinct from '1' then raise exception 'like replay'; end if;
                    ack:=public.set_relation(other,other_session,'follow',u,true);
                    if ack->>'follower_count' is distinct from '1' then raise exception 'follow replay'; end if;
                end loop;
                if (select input_version from public.users where id=other)<>ver+2
                    or public.set_relation(other,other_session,'follow',other,true)->>'code'
                        is distinct from 'SELF_FOLLOW_NOT_ALLOWED'
                    then raise exception 'watermark replay'; end if;
                perform public.change_video(u,s,vid,'OWNER',true,null);
                if public.set_relation(other,other_session,'like',vid,true)->>'code' is distinct from 'NOT_FOUND'
                    then raise exception 'like hidden'; end if;
                update public.users set is_banned=true where id=u;
                if public.set_relation(other,other_session,'follow',u,true)->>'code' is distinct from 'NOT_FOUND'
                    then raise exception 'follow banned'; end if;
                for i in 1..20 loop
                    ack:=public.set_relation(other,other_session,'like',vid,false);
                    if ack->'like_count' is distinct from 'null'::jsonb then raise exception 'hidden count'; end if;
                    ack:=public.set_relation(other,other_session,'follow',u,false);
                    if ack->'follower_count' is distinct from 'null'::jsonb then raise exception 'banned count'; end if;
                end loop;
                if (select input_version from public.users where id=other)<>ver+4
                    or (select like_count from public.videos where id=vid)<>0
                    or (select follower_count from public.users where id=u)<>0
                    or (select following_count from public.users where id=other)<>0
                    then raise exception 'counter drift'; end if;
                raise exception sqlstate 'ZX021';
            exception when sqlstate 'ZX021' then null;
            end;
            declare
                view_key uuid:=gen_random_uuid();
                page_key uuid:=gen_random_uuid();
                watch jsonb:=jsonb_build_array(jsonb_build_object('event_id',view_key,'video_id',vid,
                    'event_type','watch','watch_duration_ms',3000));
                page jsonb;
            begin
                update public.operational_usage_daily set playback_allowed=true where policy_version is not null;
                page:=public.read_feed(other,other_session,page_key,null,0,10,'hybrid',false);
                if page#>>'{videos,0,id}' is distinct from vid::text
                    or public.read_feed(u,s,gen_random_uuid(),null,0,10,'hybrid',false)->>'empty_reason'
                        is distinct from 'NO_CONTENT'
                    or public.record_events(other,other_session,watch)->>'counted_views' is distinct from '1'
                    then raise exception 'upload to viewer'; end if;
                if public.record_events(other,other_session,watch)->>'duplicates' is distinct from '1'
                    or public.read_feed(other,other_session,page_key,null,0,10,'hybrid',false)#>>'{videos,0,id}'
                        is distinct from vid::text
                    or public.read_feed(other,other_session,gen_random_uuid(),null,0,10,'hybrid',false)->>'empty_reason'
                        is distinct from 'ALL_SEEN'
                    then raise exception 'lost ACK or session cutoff'; end if;
                perform public.change_video(u,s,vid,'OWNER',true,null);
                if public.read_feed(other,other_session,page_key,null,0,10,'hybrid',false)->>'empty_reason'
                    is distinct from 'EXHAUSTED' then raise exception 'stale visibility'; end if;
                raise exception sqlstate 'ZX029';
            exception when sqlstate 'ZX029' then null;
            end;
            declare
                watch jsonb:=jsonb_build_object('event_id',gen_random_uuid(),'video_id',vid,
                    'event_type','watch','watch_duration_ms',3000);
                short_view jsonb:=watch||jsonb_build_object('event_id',gen_random_uuid(),
                    'event_type','skip','watch_duration_ms',2999);
                receipt jsonb;
                before_version bigint;
                old_count int;
            begin
                select input_version into before_version from public.users where id=other;
                select view_count into old_count from public.videos where id=vid;
                receipt:=public.record_events(other,other_session,jsonb_build_array(
                    short_view,watch,watch,short_view||'{"watch_duration_ms":0}',
                    watch||jsonb_build_object('event_id',gen_random_uuid(),'watch_duration_ms',3001),
                    watch||jsonb_build_object('event_id',gen_random_uuid(),'video_id',gen_random_uuid()),
                    short_view||jsonb_build_object('event_id',gen_random_uuid(),'watch_duration_ms',0),
                    watch||jsonb_build_object('event_id',gen_random_uuid())));
                if receipt->>'accepted' is distinct from '4' or receipt->>'duplicates' is distinct from '1'
                    or receipt->>'counted_views' is distinct from '1'
                    or receipt#>>'{rejected,0,code}' is distinct from 'EVENT_ID_CONFLICT'
                    or receipt#>>'{rejected,1,code}' is distinct from 'INVALID_DURATION'
                    or receipt#>>'{rejected,2,code}' is distinct from 'VIDEO_UNAVAILABLE'
                    or (select input_version from public.users where id=other)<>before_version+4
                    then raise exception 'mixed receipt %',receipt; end if;
                if public.record_events(u,s,jsonb_build_array(watch))->>'counted_views' is distinct from '0'
                    then raise exception 'self view'; end if;
                update public.daily_video_views set view_date=view_date-1 where user_id=other;
                if public.record_events(other,other_session,jsonb_build_array(watch,
                    watch||jsonb_build_object('event_id',gen_random_uuid())))->>'counted_views' is distinct from '1'
                    then raise exception 'UTC replay'; end if;
                update public.watch_events set received_at=now()-interval '91 days' where video_id=vid;
                delete from public.watch_events where received_at<now()-interval '90 days' and video_id=vid;
                if (select view_count from public.videos where id=vid)<>old_count+2 then raise exception 'raw purge'; end if;
                update public.videos set duration_ms=2999 where id=vid;
                if public.record_events(other,other_session,jsonb_build_array(watch))#>>'{rejected,0,code}'
                    is distinct from 'INVALID_DURATION' then raise exception 'short video'; end if;
                begin
                    perform public.record_events(other,other_session,jsonb_build_array(short_view,
                        watch||'{"watch_duration_ms":"invalid"}'));
                    raise exception 'invalid cast accepted';
                exception when invalid_text_representation then null;
                end;
                if exists(select from public.watch_events where video_id=vid) then raise exception 'partial write'; end if;
                raise exception sqlstate 'ZX018';
            exception when sqlstate 'ZX018' then null;
            end;
            declare
                task jsonb;
                key uuid;
                contract text:='lexical-fnv1a-v1-768';
                unit jsonb:=to_jsonb(array[1]||array_fill(0,array[767]));
            begin
                insert into public.likes(user_id,video_id) values(other,vid);
                for i in 1..4 loop
                    task:=public.claim_embedding();
                    key:=(task->>'token')::uuid;
                    if task->>'id' is distinct from vid::text or key is null
                        or public.finish_embedding(vid,gen_random_uuid(),contract,unit)
                        then raise exception 'embedding lease'; end if;
                    if i=1 then
                        update public.videos set embedding_lease_until=now()-interval '1 second' where id=vid;
                        if public.finish_embedding(vid,key,contract,unit) then raise exception 'expired'; end if;
                        perform public.claim_embedding();
                    else
                        perform public.finish_embedding(vid,key,case when i=2 then 'old' else contract end,
                            case i when 2 then unit when 3 then to_jsonb(array_fill(0,array[768])) else null end);
                    end if;
                    if i<4 and not exists(select from public.videos where id=vid and embedding_next_retry_at>now())
                        then raise exception 'no backoff'; end if;
                    update public.videos set embedding_next_retry_at=null where id=vid;
                end loop;
                if not exists(select from public.videos x where id=vid and embedding_status='FAILED'
                    and embedding_attempts=4 and public.visible_video(x,other)) then raise exception 'failed vector'; end if;
                update public.videos set embedding_status='PENDING',embedding_attempts=0 where id=vid;
                insert into public.user_profiles(user_id,profile_dirty) values(other,false)
                    on conflict(user_id) do update set profile_dirty=false;
                key:=(public.claim_embedding()->>'token')::uuid;
                perform public.finish_embedding(vid,key,contract,unit);
                if not exists(select from public.videos where id=vid and embedding_status='READY')
                    or not exists(select from public.user_profiles where user_id=other and profile_dirty)
                    then raise exception 'missing READY invalidation'; end if;
                update public.user_profiles set profile_dirty=false where user_id=other;
                update public.users set is_banned=true where id=u;
                if not exists(select from public.user_profiles where user_id=other and profile_dirty)
                    then raise exception 'missing ban invalidation'; end if;
                raise exception sqlstate 'ZX015';
            exception when sqlstate 'ZX015' then null;
            end;
            declare
                batch jsonb;
                top_id uuid;
                first_key uuid:=gen_random_uuid();
                empty_key uuid:=gen_random_uuid();
                first_page jsonb;
                next_page jsonb;
            begin
                if public.feed_candidates(u,now(),false,'popular')->>'initial_empty_reason' is distinct from 'NO_CONTENT'
                    then raise exception 'own clip'; end if;
                batch:=public.feed_candidates(other,now(),false,'hybrid');
                if batch#>>'{items,0,id}' is distinct from vid::text or batch->>'cold_start' is distinct from 'true'
                    then raise exception 'cold clip'; end if;
                insert into public.watch_events(event_id,user_id,video_id,event_type,watch_duration_ms,video_duration_ms)
                    values(gen_random_uuid(),other,vid,'skip',0,3000);
                if public.feed_candidates(other,now(),false,'popular')->>'initial_empty_reason' is distinct from 'ALL_SEEN'
                    or public.feed_candidates(other,now(),true,'popular')#>>'{items,0,id}' is distinct from vid::text
                    or not exists(select from public.feed_rows(other,batch->'items',0,10) where dto->>'id'=vid::text)
                    then raise exception 'seen or replay'; end if;
                update public.operational_usage_daily set playback_allowed=false where policy_version is not null;
                if public.read_feed(other,other_session,empty_key,null,0,1,'popular',false)->>'code'
                    is distinct from 'DEMO_BUDGET_PAUSED' then raise exception 'closed playback'; end if;
                update public.operational_usage_daily set playback_allowed=true where policy_version is not null;
                perform public.read_feed(other,other_session,empty_key,null,0,1,'popular',false);
                update public.watch_events set received_at=now()-interval '24 hours' where user_id=other;
                if public.feed_candidates(other,now(),false,'popular')#>>'{items,0,id}' is distinct from vid::text
                    then raise exception '24h boundary'; end if;
                insert into public.blocks(blocker_id,blocked_user_id) values(other,u);
                if exists(select from public.feed_rows(other,batch->'items',0,10)) then raise exception 'blocked row'; end if;
                delete from public.blocks where blocker_id=other;
                update public.videos set view_count=100 where id=vid;
                -- Chỉ tạo các dòng tạm có FK hoãn trong khối luôn rollback.
                insert into public.videos(id,user_id,upload_request_id,caption,hashtags,status,video_url,thumbnail_url,
                    cloudinary_public_id,thumbnail_public_id,duration_ms,bytes,width,height,codec,created_at)
                    select gen_random_uuid(),u,gen_random_uuid(),'Test','{}','PUBLISHED','https://a','https://b',
                        gen_random_uuid()::text,gen_random_uuid()::text,3000,100,720,1280,'h264',now()+interval '1 hour'
                    from generate_series(1,200);
                select id into top_id from public.videos where user_id=u order by created_at desc,id desc limit 1;
                foreach hold in array array['popular','hybrid'] loop
                    batch:=public.feed_candidates(other,now(),false,hold);
                    if jsonb_array_length(batch->'items')<>200 or batch#>>'{items,0,id}' is distinct from top_id::text
                        then raise exception 'latest 200 or tie'; end if;
                end loop;
                declare
                    contract text:='lexical-fnv1a-v1-768';
                    vec extensions.vector(768):=(array[1]||array_fill(0,array[767]))::extensions.vector;
                    ids uuid[];
                begin
                    select array_agg(id order by id) into ids from public.videos where user_id=u;
                    update public.videos set embedding=vec,embedding_contract=contract,embedding_status='READY'
                        where id=any(ids[1:6]);
                    insert into public.likes(user_id,video_id) select other,unnest(ids[1:4]);
                    perform public.compute_user_profile(other,contract);
                    if exists(select from public.user_profiles where user_id=other and embedding is not null)
                        then raise exception 'four positives'; end if;
                    insert into public.likes(user_id,video_id) values(other,ids[5]);
                    insert into public.watch_events(user_id,video_id,event_id,event_type,watch_duration_ms,video_duration_ms)
                        select other,ids[5],gen_random_uuid(),'watch',3000,3000 from generate_series(1,2);
                    delete from public.likes where user_id=other and video_id=ids[5];
                    perform public.prepare_profile(other,other_session,gen_random_uuid());
                    if not exists(select from public.user_profiles p join public.users a on a.id=p.user_id
                        where p.user_id=other and p.source_version=a.input_version and not p.profile_dirty
                        and extensions.vector_norm(p.embedding)>0.999)
                        then raise exception 'five distinct with retained watch'; end if;
                    insert into public.likes(user_id,video_id) values(other,ids[6]);
                    update public.videos set embedding=(array[-1]||array_fill(0,array[767]))::extensions.vector
                        where id=any(ids[1:3]);
                    perform public.compute_user_profile(other,contract);
                    if exists(select from public.user_profiles where user_id=other and embedding is not null)
                        then raise exception 'zero mean'; end if;
                    raise exception sqlstate 'ZX019';
                exception when sqlstate 'ZX019' then null;
                end;
                declare
                    actors uuid[]:=array[other,gen_random_uuid()];
                    ids uuid[];
                    ranking jsonb;
                    part jsonb;
                    dimension int;
                    page_size int;
                    seed uuid;
                    spots int[]:='{}';
                    spot int;
                    vec extensions.vector(768);
                begin
                    insert into auth.users(id) values(actors[2]);
                    insert into public.users(id,username,display_name,admitted_at,notice_version,notice_accepted_at)
                        values(actors[2],'second_viewer','Test',now(),'poc-email-v1',now());
                    select array_agg(id order by id desc) into ids from public.videos where user_id=u
                        and created_at>now();
                    for dimension in 1..2 loop
                        vec:=(array[case dimension when 1 then 1 else -1 end]||array_fill(0,array[767]))::extensions.vector;
                        update public.videos set embedding=vec,embedding_status='READY',embedding_contract='lexical-fnv1a-v1-768'
                            where id=any(ids[(dimension-1)*60+1:dimension*60]);
                        insert into public.likes(user_id,video_id)
                            select actors[dimension],unnest(ids[(dimension-1)*60+1:(dimension-1)*60+5]);
                        perform public.compute_user_profile(actors[dimension],'lexical-fnv1a-v1-768');
                    end loop;
                    batch:=public.feed_candidates(other,now(),true,'hybrid');
                    for dimension in 1..2 loop
                        foreach page_size in array array[1,2,10,20] loop
                            seed:=gen_random_uuid();
                            insert into public.feed_sessions(user_id,creation_id,mode,replay,page_size,items,cold_start)
                                values(actors[dimension],seed,'hybrid',true,page_size,batch->'items',true)
                                returning items into ranking;
                            if (select count(distinct x->>'id') from jsonb_array_elements(ranking) x)<>200
                                or jsonb_array_length(ranking)<>200 then raise exception 'duplicates'; end if;
                            select jsonb_agg(x order by ord) into part from jsonb_array_elements(ranking)
                                with ordinality a(x,ord) where ord<=page_size;
                            if (select count(*) from jsonb_array_elements(part) x where x->>'reason'='exploration')<>
                                (case page_size when 1 then 0 when 20 then 3 else 1 end)
                                then raise exception 'exploration count'; end if;
                            if page_size=1 and (ranking#>>'{0,id}' is distinct from ids[(dimension-1)*60+1]::text
                                or ranking#>>'{49,id}' is distinct from ids[(dimension-1)*60+50]::text
                                or ranking#>>'{50,reason}' is distinct from 'popular')
                                then raise exception 'nearest or rerank %',dimension; end if;
                        end loop;
                    end loop;
                    for i in 1..8 loop
                        seed:=md5('fixture-'||i::text)::uuid;
                        insert into public.feed_sessions(id,user_id,creation_id,mode,replay,page_size,items,cold_start)
                            values(seed,other,seed,'hybrid',true,10,batch->'items',true) returning items into ranking;
                        select min(ord) into spot from jsonb_array_elements(ranking) with ordinality a(x,ord)
                            where x->>'reason'='exploration';
                        spots:=array_append(spots,spot);
                    end loop;
                    if (select count(distinct x) from unnest(spots) x)<2 then raise exception 'static slots'; end if;
                    raise exception sqlstate 'ZX020';
                exception when sqlstate 'ZX020' then null;
                end;
                if public.read_feed(other,other_session,empty_key,null,0,1,'popular',false)->>'empty_reason'
                    is distinct from 'ALL_SEEN' then raise exception 'unstable empty'; end if;
                first_page:=public.read_feed(other,other_session,first_key,null,0,1,'popular',false);
                if first_page#>>'{videos,0,id}' is distinct from top_id::text or first_page->>'has_more'<>'true'
                    or public.read_feed(other,other_session,first_key,null,0,1,'hybrid',false)->>'code'
                        is distinct from 'FEED_CREATION_CONFLICT' then raise exception 'snapshot conflict'; end if;
                for i in 1..3 loop
                    if public.read_feed(other,other_session,first_key,null,0,1,'popular',false) is distinct from first_page
                        then raise exception 'lost response'; end if;
                end loop;
                if (select count(*) from public.feed_sessions where user_id=other and invalidated_at is null)<>2
                    then raise exception 'unexpected eviction'; end if;
                update public.videos set status='HIDDEN',moderation_hidden=true where id=(batch#>>'{items,1,id}')::uuid;
                next_page:=public.read_feed(other,other_session,null,(first_page->>'session_id')::uuid,1,1,'popular',null);
                if next_page->>'offset' is distinct from '3' or next_page#>>'{videos,0,id}' is distinct from batch#>>'{items,2,id}'
                    then raise exception 'visibility gap'; end if;
                insert into public.blocks(blocker_id,blocked_user_id) values(u,other);
                if public.read_feed(other,other_session,first_key,null,0,1,'popular',false)->>'empty_reason'
                    is distinct from 'EXHAUSTED' then raise exception 'lost visibility'; end if;
                perform public.read_feed(other,other_session,gen_random_uuid(),null,0,1,'popular',false);
                if public.read_feed(other,other_session,empty_key,null,0,1,'popular',false)->>'code'
                    is distinct from 'FEED_SESSION_EXPIRED' then raise exception 'tombstone'; end if;
                raise exception sqlstate 'ZX016';
            exception when sqlstate 'ZX016' then null;
            end;
            if public.change_video(other,other_session,vid,'DELETE',null,null)->>'code' is distinct from 'NOT_FOUND'
                or public.change_video(other,other_session,vid,'MODERATION',true,null)->>'code' is distinct from 'NOT_FOUND'
                or public.read_videos(other,other_session,u,null,null,10,null,null)#>>'{items,0,id}' is distinct from vid::text
                or public.read_videos(other,other_session,null,vid,null,1,null,null)#>'{items,0}' ? 'upload_request_id'
                then raise exception 'private fields or permissions'; end if;
            insert into public.blocks(blocker_id,blocked_user_id) values(u,other);
            if public.read_videos(other,other_session,null,vid,null,1,null,null)->>'code' is distinct from 'NOT_FOUND'
                then raise exception 'blocked'; end if;
            delete from public.blocks where blocker_id=u;
            foreach hold in array array['OWNER','MODERATION'] loop
                second_hold:=case hold when 'OWNER' then 'MODERATION' else 'OWNER' end;
                update public.users set role='admin' where id=u;
                perform public.change_video(u,s,vid,hold,true,null);
                perform public.change_video(u,s,vid,second_hold,true,null);
                if public.change_video(u,s,vid,hold,false,null)->>'code' is distinct from 'CHECK'
                    then raise exception 'restore without lookup'; end if;
                perform public.change_video(u,s,vid,hold,false,token);
                if (select video_count from public.users where id=u)<>0
                    or public.read_videos(other,other_session,null,vid,null,1,null,null)->>'code' is distinct from 'NOT_FOUND'
                    or public.read_videos(u,s,u,null,'HIDDEN',1,null,null)#>>'{items,0,status}' is distinct from 'HIDDEN'
                    then raise exception 'lost hold'; end if;
                perform public.change_video(u,s,vid,second_hold,false,token);
                if (select video_count from public.users where id=u)<>1 then raise exception 'lost counter'; end if;
            end loop;
            for i in 1..2 loop
                if public.change_video(u,s,vid,'DELETE',null,null)->>'code' is distinct from 'PENDING'
                    then raise exception 'delete pending'; end if;
            end loop;
            perform public.complete_upload(u,s,k,token,meter);
            if (select video_count from public.users where id=u)<>0
                or public.change_video(u,s,vid,'OWNER',false,token)->>'code' is distinct from 'VIDEO_DELETED'
                or (select count(*) from public.cleanup_jobs where public_id like '%'||token||'%')<>2
                then raise exception 'deleted resurrected'; end if;
            update public.cleanup_jobs set state='DONE' where public_id like '%'||token||'%';
            if public.change_video(u,s,vid,'DELETE',null,null)->>'code' is distinct from 'EMPTY'
                then raise exception 'repeat delete'; end if;
            raise sqlstate 'Z0001';
        exception when sqlstate 'Z0001' then null;
        end;
        insert into public.upload_requests(user_id,request_id,kind,expected_avatar_version,metadata_hash,
            primary_bytes,primary_sha256,state,attempt_no,attempt_token,attempt_assets)
            values(u,avatar,'AVATAR',0,repeat('a',64),10,repeat('b',64),'SUCCEEDED',1,avatar,
                jsonb_build_array(jsonb_build_object('token',avatar,'provider','cloudinary','usage_day',current_date,
                    'spent_bytes',10,'reserved_bytes',10,'resolved',true,
                    'avatar',jsonb_build_object('resource_type','image','public_id','fixture'))));
        update public.users set avatar_url='https://example.invalid/a.jpg',avatar_public_id='fixture',avatar_version=1 where id=u;
        result := public.get_upload_status(u,s,avatar);
        if result->'resource'->>'kind' is distinct from 'AVATAR' or result->'resource'->>'id'<>u::text
            or result->>'avatar_url' is null or result->'status'<>'null' or result->'video_id'<>'null'
            or result->'embedding_status'<>'null' then raise exception 'avatar status'; end if;
        update public.users set avatar_version=2 where id=u;
        if public.get_upload_status(u,s,avatar) ? 'avatar_url' then raise exception 'replaced avatar'; end if;
    end;
    k := gen_random_uuid();
    token := (public.reserve_upload(u,s,k,data)->>'token')::uuid;
    if token is null or public.complete_upload(u,s,k,token,meter-'delivery')->>'code'
        is distinct from 'INVALID_MEDIA_METADATA' then raise exception 'unverified publish'; end if;
    if public.get_upload_status(u,s,k)->>'state' is distinct from 'FAILED'
        or (select video_count from public.users where id=u)<>1 then raise exception 'invalid state'; end if;
    update public.upload_requests set lease_until=now()-interval '1 second' where user_id=u and request_id=k;
    k := gen_random_uuid();
    token := (public.reserve_upload(u,s,k,data)->>'token')::uuid;
    update public.upload_requests set lease_until=now()-interval '1 second' where user_id=u and request_id=k;
    if token is null or public.reserve_upload(u,s,k,data)->>'code' is distinct from 'REPLAY'
        then raise exception 'expired unreconciled request'; end if;
    perform public.fail_upload(u,k,token,'{"calls":0,"spent_bytes":0}','STALE_UPLOAD');
    if (select count(*) from public.cleanup_jobs where public_id in (
        'zexen/'||k||'/'||token||'/video','zexen/'||k||'/'||token||'/thumbnail')
        and provider_version is null and state='PENDING')<>2 then raise exception 'missing crash inventory'; end if;
    select jsonb_build_object('spent_bytes',500,'calls',2,
        'video',(attempt_assets->0->'video')||'{"version":3,"asset_id":"late-video"}',
        'thumbnail',(attempt_assets->0->'thumbnail')||'{"version":4,"asset_id":"late-cover"}')
        into meter from public.upload_requests where user_id=u and request_id=k;
    perform public.complete_upload(u,s,k,token,meter);
    if public.get_upload_status(u,s,k)->>'state' is distinct from 'FAILED'
        or public.get_upload_status(u,s,k)->>'cleanup_pending' is distinct from 'true'
        or (select count(*) from public.cleanup_jobs where public_id like '%'||token||'%'
            and provider_version in (3,4))<>2
        or (select video_count from public.users where id=u)<>1 then raise exception 'late assets'; end if;
    perform public.record_usage_review(snapshot,true,false);
    if (select remaining_calls from public.operational_usage_daily where upload_allowed) is distinct from 1 then
        raise exception 'review reset spent';
    end if;
    if public.reserve_upload(u,s,gen_random_uuid(),data)->>'code' is distinct from 'UPLOAD_BUDGET_PAUSED' then
        raise exception 'two calls required for video';
    end if;
    perform public.record_usage_review(snapshot||'{"reflected_bytes":1600,"reflected_calls":7}',true,false);
    for i in 4..5 loop
        result := public.reserve_upload(u,s,gen_random_uuid(),data);
        if result->>'code' is distinct from 'OK' then raise exception 'intent %',i; end if;
        update public.upload_requests set lease_until=now()-interval '1 second'
            where user_id=u and attempt_token=(result->>'token')::uuid;
    end loop;
    if public.reserve_upload(u,s,gen_random_uuid(),data)->>'code' is distinct from 'UPLOAD_RATE_LIMITED'
        then raise exception 'sixth intent'; end if;
    update public.upload_requests set reserved_at=now()-interval '1 hour' where user_id=u and request_id=k;
    if public.reserve_upload(u,s,gen_random_uuid(),data)->>'code' is distinct from 'OK'
        then raise exception 'expired intent still counted'; end if;
    update public.app_sessions set revoked_at=now() where session_id=s;
    if public.get_upload_status(u,s,k) is not null then raise exception 'revoked status'; end if;
    if public.complete_upload(u,s,k,null,null)->>'code'<>'ACCESS_NOT_AVAILABLE' then raise exception 'revocation'; end if;
end
$$;

rollback;
