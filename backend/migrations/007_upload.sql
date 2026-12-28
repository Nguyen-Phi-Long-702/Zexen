begin;

create table public.videos (
    id uuid primary key,
    user_id uuid not null references public.users on delete cascade,
    upload_request_id uuid not null,
    unique (user_id,upload_request_id),
    unique (id,user_id,upload_request_id),
    caption text not null check (char_length(caption) between 1 and 300),
    hashtags text[] not null check (cardinality(hashtags) <= 10),
    status text not null check (status in ('UPLOADING','PROCESSING','PUBLISHED','HIDDEN','FAILED','DELETED')),
    owner_hidden boolean not null default false,
    moderation_hidden boolean not null default false,
    video_url text,
    thumbnail_url text,
    cloudinary_public_id text unique,
    thumbnail_public_id text,
    duration_ms int check (duration_ms between 1 and 60000),
    bytes bigint check (bytes between 1 and 52428800),
    width int check (width between 1 and 1280),
    height int check (height between 1 and 1280),
    codec text,
    check (status not in ('PUBLISHED','HIDDEN') or (
        (status = 'HIDDEN') = (owner_hidden or moderation_hidden)
        and num_nonnulls(video_url,thumbnail_url,cloudinary_public_id,thumbnail_public_id,
                         duration_ms,bytes,width,height,codec) = 9
        and least(width,height) <= 720)),
    embedding_status text not null default 'PENDING' check (embedding_status in ('PENDING','READY','FAILED')),
    embedding extensions.vector(768),
    embedding_contract text,
    embedding_attempts int not null default 0 check (embedding_attempts >= 0),
    embedding_next_retry_at timestamptz,
    embedding_lease_until timestamptz,
    embedding_lease_token uuid,
    check ((embedding_status = 'READY') = (embedding is not null)
       and (embedding is null) = (embedding_contract is null)),
    view_count int not null default 0 check (view_count >= 0),
    like_count int not null default 0 check (like_count >= 0),
    comment_count int not null default 0 check (comment_count >= 0),
    favorite_count int not null default 0 check (favorite_count >= 0),
    search_vector tsvector not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index idx_videos_owner_time on public.videos(user_id,created_at desc,id desc);
create index idx_videos_published_time on public.videos(created_at desc,id desc) where status='PUBLISHED';
create index idx_videos_search on public.videos using gin(search_vector);
create index idx_videos_hashtags on public.videos using gin(hashtags);

create function public.video_search_vector() returns trigger
language plpgsql set search_path = '' as $$
begin
    new.search_vector := to_tsvector('simple',new.caption || ' ' || array_to_string(new.hashtags,' '));
    return new;
end
$$;
create trigger video_search_vector before insert or update of caption,hashtags on public.videos
    for each row execute function public.video_search_vector();

create table public.upload_requests (
    user_id uuid references public.users on delete cascade,
    request_id uuid,
    primary key (user_id,request_id),
    kind text not null check (kind in ('VIDEO','AVATAR')),
    video_id uuid unique,
    expected_avatar_version bigint check (expected_avatar_version >= 0),
    check ((kind='VIDEO') = (video_id is not null) and (kind='AVATAR') = (expected_avatar_version is not null)),
    foreign key (video_id,user_id,request_id) references public.videos(id,user_id,upload_request_id)
        on delete no action deferrable initially deferred,
    metadata_hash text not null check (metadata_hash ~ '^[0-9a-f]{64}$'),
    primary_bytes bigint not null check (primary_bytes between 1 and 52428800),
    primary_sha256 text not null check (primary_sha256 ~ '^[0-9a-f]{64}$'),
    thumbnail_bytes bigint,
    thumbnail_sha256 text,
    check (case when kind='VIDEO' then thumbnail_bytes is not null and thumbnail_bytes between 1 and 524288
        and thumbnail_sha256 is not null and thumbnail_sha256 ~ '^[0-9a-f]{64}$'
        else thumbnail_bytes is null and thumbnail_sha256 is null and primary_bytes <= 5242880 end),
    state text not null check (state in ('RESERVED','UPLOADING','PROCESSING','SUCCEEDED','FAILED','CANCELLED')),
    reserved_at timestamptz not null default now(),
    lease_until timestamptz,
    attempt_no int not null check (attempt_no between 1 and 4),
    attempt_token uuid not null,
    attempt_assets jsonb not null check (jsonb_typeof(attempt_assets)='array' and jsonb_array_length(attempt_assets)=attempt_no),
    error_code text,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
alter table public.videos add foreign key (user_id,upload_request_id)
    references public.upload_requests(user_id,request_id) on delete no action deferrable initially deferred;

create table public.cleanup_jobs (
    id uuid primary key default gen_random_uuid(),
    operation text not null check (operation in ('DELETE_VIDEO','DELETE_IMAGE','DELETE_AUTH_USER')),
    provider text not null,
    target_type text not null check (target_type in ('ASSET','AUTH_USER')),
    resource_type text,
    public_id text,
    provider_version bigint,
    auth_user_id uuid,
    asset_key text unique,
    auth_key text unique,
    check (case when target_type='ASSET' then
        resource_type is not null and public_id is not null and public_id <> '' and asset_key is not null
        and resource_type in ('video','image') and operation = 'DELETE_'||upper(resource_type)
        and asset_key = provider||'/'||resource_type||'/'||public_id and auth_user_id is null and auth_key is null
        else operation='DELETE_AUTH_USER' and auth_user_id is not null and auth_key is not null
        and auth_key = provider||'/'||auth_user_id::text
        and num_nonnulls(resource_type,public_id,provider_version,asset_key)=0 end),
    state text not null default 'PENDING' check (state in ('PENDING','RUNNING','DONE','FAILED')),
    attempts int not null default 0 check (attempts between 0 and 4),
    next_retry_at timestamptz not null default now(),
    lease_until timestamptz,
    lease_token uuid,
    last_error_code text,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index idx_cleanup_pending on public.cleanup_jobs(next_retry_at) where state='PENDING' and attempts<4;
create index idx_cleanup_lease on public.cleanup_jobs(lease_until) where state='RUNNING';

alter table public.videos enable row level security;
alter table public.upload_requests enable row level security;
alter table public.cleanup_jobs enable row level security;
revoke all on public.videos, public.upload_requests, public.cleanup_jobs from public,anon,authenticated,service_role;

create function public.upload_access(p_user_id uuid, p_session_id uuid, p_request_id uuid, p_token uuid)
returns jsonb language plpgsql security definer set search_path = ''
as $$
declare
    accepted text;
    required_notice text;
    policy jsonb;
begin
    select notice_version into accepted from public.users
        where id=p_user_id and admitted_at is not null and account_status='ACTIVE' and not is_banned for update;
    if not found then return '{"code":"ACCESS_NOT_AVAILABLE"}'; end if;
    select case s.provider when 'GOOGLE' then 'poc-google-v1' else 'poc-email-v1' end
        into required_notice from public.app_sessions s
        where s.user_id=p_user_id and s.session_id=p_session_id and s.revoked_at is null
        and s.expires_at>clock_timestamp() for update;
    if not found then return '{"code":"ACCESS_NOT_AVAILABLE"}'; end if;
    if accepted <> required_notice then
        return jsonb_build_object('code','NOTICE_ACCEPTANCE_REQUIRED','notice',required_notice);
    end if;
    policy := public.get_runtime_policy();
    if not (policy->>'upload_allowed')::boolean then
        return jsonb_build_object('code',case when (policy->>'playback_allowed')::boolean
            then 'UPLOAD_BUDGET_PAUSED' else 'DEMO_BUDGET_PAUSED' end);
    end if;
    if p_token is not null and not exists (
        select from public.upload_requests r join public.videos v on v.id=r.video_id
        where r.user_id=p_user_id and r.request_id=p_request_id and r.kind='VIDEO'
          and r.attempt_token=p_token and r.state='UPLOADING' and r.lease_until>clock_timestamp()
          and v.status='UPLOADING'
    ) then return '{"code":"STALE_UPLOAD"}'; end if;
    return '{"code":"OK"}';
end
$$;

create function public.reserve_upload(p_user_id uuid, p_session_id uuid, p_request_id uuid, p_data jsonb)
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
        and created_at>started-interval '1 hour') >= 5 then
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
            reserved_at=started,lease_until=started+interval '4 minutes',error_code=null,
            attempt_assets=attempt_assets||jsonb_build_array(inventory),updated_at=started
            where user_id=p_user_id and request_id=p_request_id;
    end if;
    return jsonb_build_object('code','OK','token',token,'video_id',vid);
end
$$;

-- ACK không rõ kết quả có thể gọi lại. Chỉ cộng phần vượt mốc đã ghi của attempt.
create function public.settle_upload(p_user_id uuid,p_session_id uuid,p_request_id uuid,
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
        where u.user_id=p_user_id and u.request_id=p_request_id and u.kind='VIDEO' and a->>'token'=p_token::text;
    if not found then return '{"code":"STALE_UPLOAD"}'; end if;
    insert into public.operational_usage_daily(provider,usage_day) values ('cloudinary',usage_date)
        on conflict do nothing;
    perform 1 from public.operational_usage_daily where provider='cloudinary' and usage_day=usage_date for update;
    select * into v from public.videos where user_id=p_user_id and upload_request_id=p_request_id for update;
    select * into r from public.upload_requests where user_id=p_user_id and request_id=p_request_id for update;
    current_attempt := r.attempt_token=p_token and r.state='UPLOADING' and v.status='UPLOADING';
    if r.attempt_token=p_token and r.state in ('PROCESSING','SUCCEEDED') and v.status<>'DELETED' then
        return '{"code":"STALE_UPLOAD"}';
    end if;
    if not current_attempt or r.lease_until<=clock_timestamp() then p_error := 'STALE_UPLOAD'; end if;
    intent := r.attempt_assets->idx;
    delta := (p_result->>'spent_bytes')::bigint - (intent->>'spent_bytes')::bigint;
    units := (p_result->>'calls')::int - coalesce((intent->>'calls')::int,0);
    if delta is null or units is null or delta<0 or units<0 or (p_result->>'calls')::int>2
        or (p_result->>'spent_bytes')::bigint>(intent->>'reserved_bytes')::bigint then
        raise exception 'invalid usage';
    end if;
    update public.operational_usage_daily set outbound_bytes=outbound_bytes+delta,
        processing_units=processing_units+units where provider='cloudinary' and usage_day=usage_date;
    intent := intent || jsonb_build_object('spent_bytes',p_result->'spent_bytes','calls',p_result->'calls');
    foreach part in array array['video','thumbnail'] loop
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
                provider_version=coalesce(excluded.provider_version,public.cleanup_jobs.provider_version),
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

create function public.complete_upload(p_user_id uuid,p_session_id uuid,p_request_id uuid,p_token uuid,p_result jsonb)
returns jsonb language sql security definer set search_path = '' as $$
    select public.settle_upload(p_user_id,p_session_id,p_request_id,p_token,p_result,null);
$$;

create function public.fail_upload(p_user_id uuid,p_request_id uuid,p_token uuid,p_result jsonb,p_error text)
returns jsonb language sql security definer set search_path = '' as $$
    select public.settle_upload(p_user_id,null,p_request_id,p_token,p_result,coalesce(p_error,'STORAGE_UNAVAILABLE'));
$$;

revoke all on function public.video_search_vector(),public.settle_upload(uuid,uuid,uuid,uuid,jsonb,text),
    public.upload_access(uuid,uuid,uuid,uuid), public.reserve_upload(uuid,uuid,uuid,jsonb),
    public.complete_upload(uuid,uuid,uuid,uuid,jsonb), public.fail_upload(uuid,uuid,uuid,jsonb,text)
    from public,anon,authenticated,service_role;
grant execute on function public.upload_access(uuid,uuid,uuid,uuid), public.reserve_upload(uuid,uuid,uuid,jsonb),
    public.complete_upload(uuid,uuid,uuid,uuid,jsonb), public.fail_upload(uuid,uuid,uuid,jsonb,text)
    to service_role;

commit;
