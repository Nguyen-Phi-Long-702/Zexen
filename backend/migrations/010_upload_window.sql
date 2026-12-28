begin;

-- Cửa sổ tính từ lần đặt chỗ đầu tiên. Retry chỉ đổi lease và inventory của attempt.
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
    cost bigint := (p_data->>'video_bytes')::bigint + (p_data->>'thumbnail_bytes')::bigint + 131072;
    inventory jsonb;
    tags text[];
begin
    perform pg_advisory_xact_lock(90101,1);
    access_result := public.upload_access(p_user_id,p_session_id,p_request_id,null);
    if access_result->>'code' <> 'OK' then return access_result; end if;
    select * into budget from public.operational_usage_daily
        where provider='cloudinary' and policy_reviewed_at is not null
        order by policy_reviewed_at desc limit 1 for update;
    select * into old_request from public.upload_requests
        where user_id=p_user_id and request_id=p_request_id for update;
    started := clock_timestamp();
    vid := coalesce(old_request.video_id,gen_random_uuid());
    if old_request.request_id is not null then
        if old_request.kind <> 'VIDEO' or old_request.metadata_hash is distinct from p_data->>'metadata_hash' then
            return '{"code":"IDEMPOTENCY_CONFLICT"}';
        end if;
        if old_request.state='CANCELLED' or exists(select from public.videos where id=vid and status='DELETED')
           or (old_request.state='FAILED' and old_request.attempt_no>=4) then
            return '{"code":"STALE_UPLOAD"}';
        end if;
        if old_request.state <> 'FAILED' or old_request.lease_until > started
           or old_request.attempt_assets->-1->>'resolved' is distinct from 'true' then
            return '{"code":"REPLAY"}';
        end if;
    elsif (select count(*) from public.upload_requests where user_id=p_user_id and kind='VIDEO'
        and reserved_at>started-interval '1 hour' and reserved_at<=started) >= 5 then
        return '{"code":"UPLOAD_RATE_LIMITED"}';
    end if;
    if (select count(*)>=2 or bool_or(user_id=p_user_id)
        from public.upload_requests where lease_until>started) then
        return '{"code":"UPLOAD_BUSY"}';
    end if;
    if budget.upload_allowed is not true or budget.remaining_bytes<cost or budget.remaining_calls<2
        or budget.policy_reviewed_at<started-interval '24 hours' or budget.measured_at<started-interval '24 hours' then
        return '{"code":"UPLOAD_BUDGET_PAUSED"}';
    end if;
    update public.operational_usage_daily set remaining_bytes=remaining_bytes-cost,remaining_calls=remaining_calls-2
        where provider=budget.provider and usage_day=budget.usage_day;
    base := 'zexen/'||p_request_id||'/'||token;
    inventory := jsonb_build_object('token',token,'provider','cloudinary','reserved_bytes',cost,
        'spent_bytes',0,'usage_day',(started at time zone 'UTC')::date,'resolved',false,
        'video',jsonb_build_object('resource_type','video','public_id',base||'/video'),
        'thumbnail',jsonb_build_object('resource_type','image','public_id',base||'/thumbnail'));
    if old_request.request_id is null then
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
    return jsonb_build_object('code','OK','token',token,'video_id',vid);
end
$$;

commit;
