begin;

-- AVATAR bỏ qua FK từ request vì video_id NULL. Chiều này buộc mỗi video
-- có đúng một request VIDEO, FK ba cột cũ đối chiếu cả chủ và khóa.
alter table public.videos
    add foreign key (id) references public.upload_requests(video_id)
        on delete no action deferrable initially deferred,
    add check (embedding_attempts <= 4),
    add check ((embedding_lease_until is null) = (embedding_lease_token is null)),
    add check (status not in ('PUBLISHED','HIDDEN') or
        (codec='h264' and video_url like 'https://%' and thumbnail_url like 'https://%'
         and cloudinary_public_id <> '' and thumbnail_public_id <> ''));

alter table public.cleanup_jobs add check ((state='RUNNING' and lease_until is not null and lease_token is not null)
    or (state<>'RUNNING' and lease_until is null and lease_token is null));

create table public.likes (
    user_id uuid references public.users on delete cascade,
    video_id uuid references public.videos on delete cascade,
    created_at timestamptz not null default now(),
    primary key (user_id,video_id)
);
create index idx_likes_video on public.likes(video_id);

create table public.favorites (
    user_id uuid references public.users on delete cascade,
    video_id uuid references public.videos on delete cascade,
    created_at timestamptz not null default now(),
    primary key (user_id,video_id)
);
create index idx_favorites_video on public.favorites(video_id);

create table public.follows (
    follower_id uuid references public.users on delete cascade,
    following_id uuid references public.users on delete cascade,
    created_at timestamptz not null default now(),
    primary key (follower_id,following_id),
    check (follower_id <> following_id)
);
create index idx_follows_following on public.follows(following_id);

create table public.comments (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references public.users on delete cascade,
    video_id uuid not null references public.videos on delete cascade,
    content text not null check (char_length(content) between 1 and 500),
    created_at timestamptz not null default now()
);
create index idx_comments_video_time on public.comments(video_id,created_at desc,id desc);

create table public.watch_events (
    id bigserial primary key,
    event_id uuid not null,
    user_id uuid not null references public.users on delete cascade,
    video_id uuid not null references public.videos on delete cascade,
    event_type text not null check (event_type in ('watch','skip','share')),
    watch_duration_ms integer,
    video_duration_ms integer not null check (video_duration_ms between 1 and 60000),
    received_at timestamptz not null default now(),
    unique (user_id,event_id),
    check (
        (event_type='share' and watch_duration_ms is null) or
        (event_type='watch' and watch_duration_ms is not null
            and watch_duration_ms between 3000 and video_duration_ms) or
        (event_type='skip' and watch_duration_ms is not null
            and watch_duration_ms between 0 and least(2999,video_duration_ms))
    )
);
create index idx_events_user_recent on public.watch_events(user_id,received_at desc,id desc);
create index idx_events_video on public.watch_events(video_id);

create table public.daily_video_views (
    user_id uuid references public.users on delete cascade,
    video_id uuid references public.videos on delete cascade,
    view_date date not null default ((now() at time zone 'UTC')::date),
    primary key (user_id,video_id,view_date)
);
create index idx_daily_views_video on public.daily_video_views(video_id);

create table public.blocks (
    blocker_id uuid references public.users on delete cascade,
    blocked_user_id uuid references public.users on delete cascade,
    created_at timestamptz not null default now(),
    primary key (blocker_id,blocked_user_id),
    check (blocker_id <> blocked_user_id)
);

create table public.reports (
    id uuid primary key default gen_random_uuid(),
    reporter_id uuid not null references public.users on delete cascade,
    target_video_id uuid references public.videos on delete cascade,
    target_user_id uuid references public.users on delete cascade,
    reason text not null check (reason in ('spam','violence','harassment','other')),
    status text not null default 'PENDING' check (status in ('PENDING','REVIEWED','RESOLVED','DISMISSED')),
    admin_note text,
    created_at timestamptz not null default now(),
    resolved_at timestamptz,
    check (num_nonnulls(target_video_id,target_user_id)=1)
);

create table public.feed_sessions (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references public.users on delete cascade,
    creation_id uuid not null,
    mode text not null check (mode in ('hybrid','popular')),
    replay boolean not null,
    page_size int not null check (page_size between 1 and 20),
    items jsonb not null check (jsonb_typeof(items)='array' and jsonb_array_length(items)<=200),
    cold_start boolean not null,
    initial_empty_reason text check (initial_empty_reason in ('NO_CONTENT','ALL_SEEN')),
    created_at timestamptz not null default now(),
    expires_at timestamptz not null default now()+interval '30 minutes',
    invalidated_at timestamptz,
    constraint idx_feed_creation unique (user_id,creation_id),
    check (expires_at=created_at+interval '30 minutes'),
    check ((items='[]') = (initial_empty_reason is not null)),
    check (not replay or initial_empty_reason is distinct from 'ALL_SEEN')
);
create index idx_feed_sessions_expiry on public.feed_sessions(expires_at);

create table public.admin_audit_log (
    id uuid primary key default gen_random_uuid(),
    actor_id uuid not null,
    action text not null,
    target_type text not null,
    target_id uuid not null,
    created_at timestamptz not null default now(),
    result_code text not null
);

create table public.deletion_markers (
    operation_id uuid primary key default gen_random_uuid(),
    subject_user_id uuid not null unique,
    state text not null default 'ACCEPTED' check (state in ('ACCEPTED','CLEANUP_PENDING','FAILED','COMPLETED')),
    requested_at timestamptz not null default now(),
    completed_at timestamptz,
    last_error_code text,
    inventory jsonb not null check (jsonb_typeof(inventory)='array'),
    inventory_closed_at timestamptz,
    check ((state='COMPLETED') = (completed_at is not null)),
    check (completed_at is null or (inventory_closed_at is not null and completed_at>=inventory_closed_at))
);
alter table public.cleanup_jobs add column deletion_operation_id uuid
    references public.deletion_markers(operation_id) on delete no action;
create index idx_cleanup_operation on public.cleanup_jobs(deletion_operation_id)
    where deletion_operation_id is not null;

alter table public.likes enable row level security;
alter table public.favorites enable row level security;
alter table public.follows enable row level security;
alter table public.comments enable row level security;
alter table public.watch_events enable row level security;
alter table public.daily_video_views enable row level security;
alter table public.blocks enable row level security;
alter table public.reports enable row level security;
alter table public.feed_sessions enable row level security;
alter table public.admin_audit_log enable row level security;
alter table public.deletion_markers enable row level security;
revoke all on public.likes,public.favorites,public.follows,public.comments,public.watch_events,
    public.daily_video_views,public.blocks,public.reports,public.feed_sessions,
    public.admin_audit_log,public.deletion_markers from public,anon,authenticated,service_role;
revoke all on sequence public.watch_events_id_seq from public,anon,authenticated,service_role;

-- Giữ inventory ngoài cascade. Kết quả từng job được kiểm dưới khóa khi đóng operation.
create function public.valid_inventory(entries jsonb) returns boolean
language sql immutable set search_path = '' as $$
    select not exists (
        select from jsonb_array_elements(entries) e
        where jsonb_typeof(e) <> 'object'
            or not (e ?& array['target_key','job_id','request_id','attempt_token','settle_after'])
            or jsonb_typeof(e->'target_key') <> 'string' or e->>'target_key'=''
            or not coalesce(pg_input_is_valid(e->>'job_id','uuid'),false)
            or not coalesce(pg_input_is_valid(e->>'request_id','uuid'),true)
            or not coalesce(pg_input_is_valid(e->>'attempt_token','uuid'),true)
            or jsonb_typeof(e->'settle_after') not in ('null','string')
    ) and jsonb_array_length(entries)=(select count(distinct e->>'target_key') from jsonb_array_elements(entries) e);
$$;
alter table public.deletion_markers add check (public.valid_inventory(inventory) and jsonb_array_length(inventory)>0);

create function public.valid_attempts(kind text, entries jsonb) returns boolean
language sql immutable set search_path = '' as $$
    select not exists (
        select from jsonb_array_elements(entries) a where (
            (a->>'token')::uuid is not null and a->>'provider'='cloudinary'
            and (a->>'usage_day') ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$'
            and jsonb_typeof(a->'resolved')='boolean'
            and jsonb_typeof(a->'spent_bytes')='number' and jsonb_typeof(a->'reserved_bytes')='number'
            and (a->>'spent_bytes')::bigint between 0 and (a->>'reserved_bytes')::bigint
            and case when kind='VIDEO' then
                a#>>'{video,resource_type}'='video' and a#>>'{video,public_id}'<>''
                and a#>>'{thumbnail,resource_type}'='image' and a#>>'{thumbnail,public_id}'<>''
            else a#>>'{avatar,resource_type}'='image' and a#>>'{avatar,public_id}'<>'' end
        ) is not true
    );
$$;
alter table public.upload_requests add check (public.valid_attempts(kind,attempt_assets)
    and (attempt_assets->-1->>'token')::uuid=attempt_token);

create function public.count_published() returns trigger language plpgsql set search_path = '' as $$
begin
    if old.status='PUBLISHED' and (new.status is distinct from 'PUBLISHED' or old.user_id is distinct from new.user_id) then
        update public.users set video_count=video_count-1 where id=old.user_id;
    end if;
    if new.status='PUBLISHED' and (old.status is distinct from 'PUBLISHED' or old.user_id is distinct from new.user_id) then
        update public.users set video_count=video_count+1 where id=new.user_id;
    end if;
    return null;
end
$$;
create trigger count_published after insert or delete or update of status,user_id on public.videos
    for each row execute function public.count_published();

-- Chuyển quyền cập nhật bộ đếm từ RPC sang trigger trong cùng migration.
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

create function public.count_interactions() returns trigger language plpgsql set search_path = '' as $$
declare
    delta int := case when tg_op='INSERT' then 1 else -1 end;
    vid uuid := coalesce(new.video_id,old.video_id);
begin
    case tg_table_name
        when 'likes' then update public.videos set like_count=like_count+delta where id=vid;
        when 'favorites' then update public.videos set favorite_count=favorite_count+delta where id=vid;
        when 'comments' then update public.videos set comment_count=comment_count+delta where id=vid;
        when 'daily_video_views' then update public.videos set view_count=view_count+delta where id=vid;
    end case;
    return null;
end
$$;
create trigger count_likes after insert or delete on public.likes
    for each row execute function public.count_interactions();
create trigger count_favorites after insert or delete on public.favorites
    for each row execute function public.count_interactions();
create trigger count_comments after insert or delete on public.comments
    for each row execute function public.count_interactions();
create trigger count_views after insert or delete on public.daily_video_views
    for each row execute function public.count_interactions();

create function public.count_follows() returns trigger language plpgsql set search_path = '' as $$
declare
    delta int := case when tg_op='INSERT' then 1 else -1 end;
    src uuid := coalesce(new.follower_id,old.follower_id);
    dst uuid := coalesce(new.following_id,old.following_id);
begin
    perform 1 from public.users where id in (src,dst) order by id for update;
    update public.users set following_count=following_count+delta where id=src;
    update public.users set follower_count=follower_count+delta where id=dst;
    return null;
end
$$;
create trigger count_follows after insert or delete on public.follows
    for each row execute function public.count_follows();

revoke all on function public.count_published(), public.count_interactions(), public.count_follows(),
    public.valid_inventory(jsonb), public.valid_attempts(text,jsonb) from public,anon,authenticated,service_role;

commit;
