begin;

create or replace function public.record_usage_review(p_snapshot jsonb, p_upload boolean, p_playback boolean)
returns uuid language plpgsql security definer set search_path = ''
as $$
declare
    reviewed timestamptz;
    measured timestamptz;
    window_end timestamptz;
    actual numeric;
    forecast numeric;
    allowance bigint;
    calls int;
    version uuid;
    valid boolean;
    pending_bytes bigint;
    pending_calls bigint;
    reflected_bytes bigint;
    reflected_calls bigint;
begin
    perform pg_advisory_xact_lock(90101,1);
    perform pg_advisory_xact_lock(90101,4);
    begin
        measured := (p_snapshot->>'measured_at')::timestamptz;
        window_end := (p_snapshot->>'window_end')::timestamptz;
        actual := (p_snapshot->>'actual_credits')::numeric;
        forecast := (p_snapshot->>'forecast_credits')::numeric;
        allowance := (p_snapshot->>'upload_bytes')::bigint;
        calls := (p_snapshot->>'upload_calls')::int;
        reflected_bytes := coalesce((p_snapshot->>'reflected_bytes')::bigint,0);
        reflected_calls := coalesce((p_snapshot->>'reflected_calls')::bigint,0);
        perform (p_snapshot->>'window_start')::timestamptz, (p_snapshot->>'storage_bytes')::bigint;
        if allowance<0 or calls<0 or reflected_bytes<0 or reflected_calls<0 then
            p_snapshot:=null;
        end if;
    exception when data_exception then
        p_snapshot:=null;
    end;
    if p_snapshot is null then
        measured:=null;
        allowance:=0;
        calls:=0;
        reflected_bytes:=0;
        reflected_calls:=0;
    end if;
    reviewed := clock_timestamp();
    version := gen_random_uuid();
    -- Operator xác nhận phần đã nằm trong snapshot trên cùng tập ngày UTC còn lưu.
    select coalesce(sum(outbound_bytes),0)-reflected_bytes,
           coalesce(sum(processing_units),0)-reflected_calls
      into pending_bytes,pending_calls from public.operational_usage_daily where provider='cloudinary';
    valid := reflected_bytes>=0 and reflected_calls>=0 and pending_bytes>=0 and pending_calls>=0
        and window_end>=reviewed-interval '24 hours' and actual >= (p_snapshot->>'storage_bytes')::numeric/1000000000
        and p_snapshot->>'plan' = 'Free' and p_snapshot->>'unit' = 'credits'
        and p_snapshot->'reconciled' = 'true'::jsonb
        and measured between reviewed - interval '24 hours' and reviewed
        and window_end between measured - interval '24 hours' and measured
        and window_end - (p_snapshot->>'window_start')::timestamptz = interval '720 hours'
        and (p_snapshot->>'storage_bytes')::bigint >= 0
        and actual >= 0 and actual < 20 and forecast between actual and 20;
    select pending_bytes+coalesce(sum((a->>'reserved_bytes')::bigint-(a->>'spent_bytes')::bigint),0),
           pending_calls+coalesce(sum(case kind when 'VIDEO' then 2 else 1 end-coalesce((a->>'calls')::int,0)),0)
      into pending_bytes,pending_calls
      from public.upload_requests r, jsonb_array_elements(r.attempt_assets) a
      where a->>'resolved'='false' or (a->>'usage_unknown'='true'
        and not coalesce(p_snapshot->'reconciled_attempts' ? (a->>'token'),false));
    -- Biên trên thận trọng cho storage và xử lý, không ghi thành credit đã bill.
    valid := valid and actual+pending_bytes/1000000000.0+pending_calls/1000.0 < 20;
    allowance := allowance-pending_bytes;
    calls := calls-pending_calls;
    p_snapshot := p_snapshot||jsonb_build_object('warning',actual>=15);
    p_playback := coalesce(valid and p_playback, false);
    p_upload := coalesce(valid and p_upload and allowance > 0 and calls >= 1
        and actual + (allowance+pending_bytes) / 1000000000.0 + (calls+pending_calls) / 1000.0 <= 20, false);
    insert into public.operational_usage_daily as d
        (provider, usage_day, provider_snapshot, measured_at, policy_version, policy_reviewed_at,
         upload_allowed, playback_allowed, remaining_bytes, remaining_calls)
    values ('cloudinary', (reviewed at time zone 'UTC')::date,
        case when measured is not null then p_snapshot end, measured, version, reviewed,
        p_upload, p_playback, case when p_upload then allowance else 0 end,
        case when p_upload then calls else 0 end)
    on conflict (provider, usage_day) do update set
        provider_snapshot = excluded.provider_snapshot, measured_at = excluded.measured_at,
        policy_version = excluded.policy_version, policy_reviewed_at = excluded.policy_reviewed_at,
        upload_allowed = excluded.upload_allowed, playback_allowed = excluded.playback_allowed,
        remaining_bytes = excluded.remaining_bytes, remaining_calls = excluded.remaining_calls;
    return version;
end
$$;

create or replace function public.reserve_upload(p_user_id uuid, p_session_id uuid, p_request_id uuid, p_data jsonb)
returns jsonb language plpgsql security definer set search_path = ''
as $$
declare
    access_result jsonb;
    old_request public.upload_requests;
    budget public.operational_usage_daily;
    started timestamptz;
    token uuid := gen_random_uuid();
    vid uuid;
    base text;
    media text := coalesce(p_data->>'kind','VIDEO');
    calls int := case media when 'AVATAR' then 1 else 2 end;
    avatar_version bigint;
    cost bigint := case media when 'AVATAR' then (p_data->>'avatar_bytes')::bigint+65536 else (p_data->>'video_bytes')::bigint + (p_data->>'thumbnail_bytes')::bigint + 131072 end;
    inventory jsonb;
    tags text[];
begin
    perform pg_advisory_xact_lock(90101,1);
    access_result := public.upload_access(p_user_id,p_session_id,p_request_id,null);
    if access_result->>'code' <> 'OK' then return access_result; end if;
    select * into budget from public.operational_usage_daily
        where provider='cloudinary' and policy_reviewed_at is not null
        order by policy_reviewed_at desc limit 1 for update;
    if media not in ('VIDEO','AVATAR') then raise exception 'invalid kind'; end if;
    select u.avatar_version into avatar_version from public.users u where id=p_user_id;
    insert into public.operational_usage_daily(provider,usage_day)
        values ('cloudinary',(clock_timestamp() at time zone 'UTC')::date) on conflict do nothing;
    select * into old_request from public.upload_requests
        where user_id=p_user_id and request_id=p_request_id for update;
    started := clock_timestamp();
    vid := coalesce(old_request.video_id,gen_random_uuid());
    if old_request.request_id is not null then
        if old_request.kind <> media or old_request.metadata_hash is distinct from p_data->>'metadata_hash' then
            return '{"code":"IDEMPOTENCY_CONFLICT"}';
        end if;
        if old_request.state='CANCELLED' or (media='AVATAR' and old_request.state='FAILED'
            and old_request.expected_avatar_version<>avatar_version) or exists(select from public.videos where id=vid and status='DELETED')
           or (old_request.state='FAILED' and old_request.attempt_no>=4) then
            return '{"code":"STALE_UPLOAD"}';
        end if;
        if old_request.state <> 'FAILED' or old_request.lease_until > started
           or old_request.attempt_assets->-1->>'resolved' is distinct from 'true' then
            return '{"code":"REPLAY"}';
        end if;
    elsif (select count(*) from public.upload_requests where user_id=p_user_id and kind=media
        and reserved_at>started-interval '1 hour' and reserved_at<=started) >= 5 then
        return jsonb_build_object('code','UPLOAD_RATE_LIMITED','retry_after',
            (select ceil(extract(epoch from min(reserved_at)+interval '1 hour'-started))
             from public.upload_requests where user_id=p_user_id and kind=media
                and reserved_at>started-interval '1 hour' and reserved_at<=started));
    elsif (p_data->>'wait_seconds')::int>0 then
        return jsonb_build_object('code','UPLOAD_RATE_LIMITED','retry_after',(p_data->>'wait_seconds')::int);
    end if;
    if (select count(*)>=2 or bool_or(user_id=p_user_id)
        from public.upload_requests where lease_until>started) then
        return '{"code":"UPLOAD_BUSY"}';
    end if;
    if budget.upload_allowed is not true or budget.remaining_bytes<cost or budget.remaining_calls<calls
        or budget.policy_reviewed_at<started-interval '24 hours' or budget.measured_at<started-interval '24 hours' then
        return '{"code":"UPLOAD_BUDGET_PAUSED"}';
    end if;
    update public.operational_usage_daily set remaining_bytes=remaining_bytes-cost,remaining_calls=remaining_calls-calls
        where provider=budget.provider and usage_day=budget.usage_day;
    base := 'zexen/'||p_request_id||'/'||token;
    inventory := jsonb_build_object('token',token,'provider','cloudinary','reserved_bytes',cost,
        'spent_bytes',0,'usage_day',(started at time zone 'UTC')::date,'resolved',false,
        'video',jsonb_build_object('resource_type','video','public_id',base||'/video'),
        'thumbnail',jsonb_build_object('resource_type','image','public_id',base||'/thumbnail'));
    if media='AVATAR' then
        vid := null;
        inventory := (inventory-'video'-'thumbnail')||jsonb_build_object('avatar',
            jsonb_build_object('resource_type','image','public_id',base||'/avatar'));
    end if;
    if old_request.request_id is null and media='AVATAR' then
        insert into public.upload_requests(user_id,request_id,kind,expected_avatar_version,metadata_hash,
            primary_bytes,primary_sha256,state,reserved_at,lease_until,attempt_no,attempt_token,attempt_assets)
        values(p_user_id,p_request_id,media,avatar_version,p_data->>'metadata_hash',
            (p_data->>'avatar_bytes')::bigint,p_data->>'avatar_sha256','UPLOADING',started,
            started+interval '4 minutes',1,token,jsonb_build_array(inventory));
    elsif old_request.request_id is null then
        tags := array(select jsonb_array_elements_text(p_data->'hashtags'));
        if jsonb_typeof(p_data->'hashtags') is distinct from 'array' or exists (
            select from unnest(tags) t where t is null or length(t) not between 1 and 30
        ) then raise exception 'invalid tags'; end if;
        insert into public.videos(id,user_id,upload_request_id,caption,hashtags,status)
            values (vid,p_user_id,p_request_id,p_data->>'caption',tags,'UPLOADING');
        insert into public.upload_requests(user_id,request_id,kind,video_id,metadata_hash,
            primary_bytes,primary_sha256,thumbnail_bytes,thumbnail_sha256,state,reserved_at,lease_until,
            attempt_no,attempt_token,attempt_assets)
        values (p_user_id,p_request_id,'VIDEO',vid,p_data->>'metadata_hash',
            (p_data->>'video_bytes')::bigint,p_data->>'video_sha256',
            (p_data->>'thumbnail_bytes')::bigint,p_data->>'thumbnail_sha256','UPLOADING',started,
            started+interval '4 minutes',1,token,jsonb_build_array(inventory));
    else
        update public.videos set status='UPLOADING', updated_at=started where id=vid;
        update public.upload_requests set state='UPLOADING',attempt_no=attempt_no+1,attempt_token=token,
            lease_until=started+interval '4 minutes',error_code=null,
            attempt_assets=attempt_assets||jsonb_build_array(inventory),updated_at=started
            where user_id=p_user_id and request_id=p_request_id;
    end if;
    return jsonb_build_object('code','OK','token',token,'video_id',vid,'new_intent',old_request.request_id is null);
end
$$;

create or replace function public.settle_upload(p_user_id uuid,p_session_id uuid,p_request_id uuid,
    p_token uuid,p_result jsonb,p_error text)
returns jsonb language plpgsql set search_path = ''
as $$
declare
    r public.upload_requests;
    v public.videos;
    intent jsonb;
    access_result jsonb;
    idx int;
    part text;
    identity jsonb;
    delta bigint;
    units int;
    usage_date date;
    current_attempt boolean;
begin
    if p_token is null then
        access_result := public.upload_access(p_user_id,p_session_id,p_request_id,null);
        if access_result->>'code'<>'OK' then return access_result; end if;
        select * into v from public.videos where user_id=p_user_id and upload_request_id=p_request_id for update;
        select * into r from public.upload_requests where user_id=p_user_id and request_id=p_request_id for update;
        if r.kind is distinct from 'VIDEO' or v.status='DELETED' or r.state='CANCELLED'
            or (r.state='FAILED' and r.attempt_no>=4) then return '{"code":"STALE_UPLOAD"}'; end if;
        return jsonb_build_object('code',case when r.state='SUCCEEDED' then 'DONE' else 'PENDING' end,
            'video_id',v.id,'status',v.status,'embedding_status',v.embedding_status);
    end if;
    perform 1 from public.users where id=p_user_id for update;
    if p_error is null then
        access_result := public.upload_access(p_user_id,p_session_id,p_request_id,p_token);
        if access_result->>'code'<>'OK' then p_error := access_result->>'code'; end if;
    end if;
    select (a->>'usage_day')::date, (n-1)::int into usage_date,idx
        from public.upload_requests u, jsonb_array_elements(u.attempt_assets) with ordinality as assets(a,n)
        where u.user_id=p_user_id and u.request_id=p_request_id and a->>'token'=p_token::text;
    if not found then return '{"code":"STALE_UPLOAD"}'; end if;
    insert into public.operational_usage_daily(provider,usage_day) values ('cloudinary',usage_date)
        on conflict do nothing;
    perform 1 from public.operational_usage_daily where provider='cloudinary' and usage_day=usage_date for update;
    select * into v from public.videos where user_id=p_user_id and upload_request_id=p_request_id for update;
    select * into r from public.upload_requests where user_id=p_user_id and request_id=p_request_id for update;
    current_attempt := r.attempt_token=p_token and r.state='UPLOADING' and (r.kind='AVATAR' or v.status='UPLOADING');
    if r.attempt_token=p_token and r.state in ('PROCESSING','SUCCEEDED') and v.status is distinct from 'DELETED' then
        return '{"code":"STALE_UPLOAD"}';
    end if;

    intent := r.attempt_assets->idx;
    if (p_result->>'calls')::int<0 or (p_result->>'spent_bytes')::bigint<0 then raise exception 'negative usage'; end if;
    p_result := p_result || jsonb_build_object(
        'spent_bytes',greatest((p_result->>'spent_bytes')::bigint,(intent->>'spent_bytes')::bigint),
        'calls',greatest((p_result->>'calls')::int,coalesce((intent->>'calls')::int,0)));
    delta := (p_result->>'spent_bytes')::bigint - (intent->>'spent_bytes')::bigint;
    units := (p_result->>'calls')::int - coalesce((intent->>'calls')::int,0);
    if delta is null or units is null or delta<0 or units<0 or (p_result->>'calls')::int>(case r.kind when 'VIDEO' then 2 else 1 end)
        or (p_result->>'spent_bytes')::bigint>(intent->>'reserved_bytes')::bigint then
        raise exception 'invalid usage';
    end if;
    update public.operational_usage_daily set outbound_bytes=outbound_bytes+delta,
        processing_units=processing_units+units where provider='cloudinary' and usage_day=usage_date;
    intent := intent || jsonb_build_object('spent_bytes',p_result->'spent_bytes','calls',p_result->'calls');
    if p_error='PROGRESS_ONLY' then
        update public.upload_requests set attempt_assets=jsonb_set(attempt_assets,array[idx::text],intent)
            where user_id=p_user_id and request_id=p_request_id;
        return jsonb_build_object('code',case when current_attempt and r.lease_until>clock_timestamp()
            then 'OK' else 'STALE_UPLOAD' end);
    end if;
    if not current_attempt or r.lease_until is null or r.lease_until<=clock_timestamp() then p_error := 'STALE_UPLOAD'; end if;
    foreach part in array (case r.kind when 'VIDEO' then array['video','thumbnail'] else array['avatar'] end) loop
        identity := intent->part;
        if p_result->part->>'public_id'=identity->>'public_id'
            and p_result->part->>'resource_type'=identity->>'resource_type'
            and (p_result->part->>'version')::bigint>0 then
            intent := jsonb_set(intent,array[part,'metadata'],p_result->part);
        elsif p_error is null then
            raise exception 'missing asset';
        end if;
        if p_error is not null then
            insert into public.cleanup_jobs(operation,provider,target_type,resource_type,public_id,
                provider_version,asset_key,next_retry_at)
            values ('DELETE_'||upper(identity->>'resource_type'),'cloudinary','ASSET',identity->>'resource_type',
                identity->>'public_id',(intent->part->'metadata'->>'version')::bigint,
                'cloudinary/'||(identity->>'resource_type')||'/'||(identity->>'public_id'),
                greatest(clock_timestamp(),r.lease_until))
            on conflict (asset_key) do update set
                provider_version=coalesce(public.cleanup_jobs.provider_version,excluded.provider_version),
                updated_at=clock_timestamp();
        end if;
    end loop;
    update public.upload_requests set attempt_assets=jsonb_set(attempt_assets,array[idx::text],intent),
        updated_at=clock_timestamp() where user_id=p_user_id and request_id=p_request_id;
    if not current_attempt then return '{"code":"STALE_UPLOAD"}'; end if;
    update public.upload_requests set state=case when p_error is null then 'PROCESSING' else 'FAILED' end,
        error_code=p_error,updated_at=clock_timestamp() where user_id=p_user_id and request_id=p_request_id;
    update public.videos set status=case when p_error is null then 'PROCESSING' else 'FAILED' end,
        updated_at=clock_timestamp() where id=v.id returning * into v;
    if p_error is not null then
        return case when access_result->>'code'<>'OK' then access_result else jsonb_build_object('code',p_error) end;
    end if;
    return jsonb_build_object('code','PENDING','video_id',v.id,'status',v.status,'embedding_status',v.embedding_status);
end
$$;

create or replace function public.complete_upload(p_user_id uuid,p_session_id uuid,p_request_id uuid,
    p_token uuid,p_result jsonb)
returns jsonb language plpgsql security definer set search_path = '' as $$
declare
    r public.upload_requests;
    v jsonb := p_result->'video';
    t jsonb := p_result->'thumbnail';
    delivery jsonb := p_result->'delivery';
    prefix text := 'https://res.cloudinary.com/'||(p_result->>'cloud')||'/';
    result jsonb;
    valid boolean;
begin
    perform pg_advisory_xact_lock(90101,1);
    if p_token is null then
        return public.settle_upload(p_user_id,p_session_id,p_request_id,null,null,null);
    end if;
    perform 1 from public.users where id=p_user_id for update;
    select * into r from public.upload_requests where user_id=p_user_id and request_id=p_request_id;
    if not found or r.kind<>'VIDEO' then return '{"code":"STALE_UPLOAD"}'; end if;

    valid := p_result->>'cloud' ~ '^[a-zA-Z0-9_-]{1,128}$'
        and delivery->>'video_url'=prefix||'video/upload/fl_original/v'||(v->>'version')||'/'||(v->>'public_id')||'.mp4'
        and delivery->>'thumbnail_url'=prefix||'image/upload/fl_original/v'||(t->>'version')||'/'||(t->>'public_id')||'.jpg'
        and (p_result->>'calls')::int=2
        and (p_result->>'spent_bytes')::bigint>=r.primary_bytes+r.thumbnail_bytes
        and (v->>'bytes')::bigint=r.primary_bytes and (t->>'bytes')::bigint=r.thumbnail_bytes
        and length(v->>'asset_id')>0 and length(t->>'asset_id')>0 and v->>'asset_id'<>t->>'asset_id'
        and v->>'format'='mp4' and t->>'format' in ('jpg','jpeg') and v->'video'->>'codec'='h264'
        and (not (v ? 'audio') or v->'audio'->>'codec'='aac')
        and (v->>'duration')::numeric>0 and (v->>'duration')::numeric<=60
        and (v->>'width')::int between 1 and 1280 and (v->>'height')::int between 1 and 1280
        and least((v->>'width')::int,(v->>'height')::int)<=720
        and (t->>'width')::int between 1 and (v->>'width')::int
        and (t->>'height')::int between 1 and (v->>'height')::int
        and (t->>'width')::int*(v->>'height')::int=(v->>'width')::int*(t->>'height')::int;

    -- Giữ cùng giao dịch với đối soát để không lộ PROCESSING giữa hai lần ghi.
    result := public.settle_upload(p_user_id,p_session_id,p_request_id,p_token,p_result,
        case when valid then null else 'INVALID_MEDIA_METADATA' end);
    if result->>'code' is distinct from 'PENDING' then return result; end if;
    update public.upload_requests set state='SUCCEEDED',lease_until=null,updated_at=clock_timestamp(),
        attempt_assets=jsonb_set(attempt_assets,array[(attempt_no-1)::text,'resolved'],'true')
        where user_id=p_user_id and request_id=p_request_id and state='PROCESSING'
          and attempt_token=p_token and lease_until>clock_timestamp();
    if not found then raise exception 'expired upload'; end if;
    update public.videos set status='PUBLISHED',video_url=delivery->>'video_url',
        thumbnail_url=delivery->>'thumbnail_url',cloudinary_public_id=v->>'public_id',
        thumbnail_public_id=t->>'public_id',duration_ms=ceil((v->>'duration')::numeric*1000)::int,
        bytes=r.primary_bytes,width=(v->>'width')::int,height=(v->>'height')::int,
        codec='h264',updated_at=clock_timestamp()
        where id=r.video_id and user_id=p_user_id and upload_request_id=p_request_id
          and status='PROCESSING' and not owner_hidden and not moderation_hidden;
    if not found then raise exception 'video unavailable'; end if;
    return result||'{"code":"DONE","status":"PUBLISHED"}'::jsonb;
end
$$;

create or replace function public.fail_upload(p_user_id uuid,p_request_id uuid,p_token uuid,p_result jsonb,p_error text)
returns jsonb language sql security definer set search_path = '' as $$
    select pg_advisory_xact_lock(90101,1);
    select public.settle_upload(p_user_id,null,p_request_id,p_token,p_result,coalesce(p_error,'STORAGE_UNAVAILABLE'));
$$;

create function public.upload_progress(p_user_id uuid,p_request_id uuid,p_token uuid,p_result jsonb)
returns jsonb language sql security definer set search_path = '' as $$
    select pg_advisory_xact_lock(90101,1);
    select public.settle_upload(p_user_id,null,p_request_id,p_token,p_result,'PROGRESS_ONLY');
$$;
revoke all on function public.upload_progress(uuid,uuid,uuid,jsonb) from public,anon,authenticated;
grant execute on function public.upload_progress(uuid,uuid,uuid,jsonb) to service_role;

commit;
