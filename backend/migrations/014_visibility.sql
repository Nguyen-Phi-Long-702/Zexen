begin;

create function public.visible_video(v public.videos, actor uuid)
returns boolean language sql stable set search_path='' as $$
    select v.status='PUBLISHED' and not v.owner_hidden and not v.moderation_hidden
        and exists(select from public.users u where u.id=v.user_id and u.account_status='ACTIVE' and not u.is_banned)
        and not exists(select from public.blocks b where (b.blocker_id,b.blocked_user_id)
            in ((actor,v.user_id),(v.user_id,actor)));
$$;

create function public.video_dto(v public.videos,actor uuid,manage boolean)
returns jsonb language sql stable set search_path='' as $$
    select jsonb_build_object('id',v.id,'user',jsonb_build_object('id',u.id,'username',u.username,
        'display_name',u.display_name,'avatar_url',u.avatar_url),
        'caption',v.caption,'hashtags',v.hashtags,'view_count',v.view_count,
        'like_count',v.like_count,'comment_count',v.comment_count,'created_at',v.created_at,
        'is_liked',exists(select from public.likes where user_id=actor and video_id=v.id),
        'is_favorited',exists(select from public.favorites where user_id=actor and video_id=v.id),
        'is_following_author',exists(select from public.follows where follower_id=actor and following_id=u.id),
        'video_url',case when v.status in ('PUBLISHED','HIDDEN') then v.video_url end,
        'thumbnail_url',case when v.status in ('PUBLISHED','HIDDEN') then v.thumbnail_url end,
        'duration_ms',case when v.status in ('PUBLISHED','HIDDEN') then v.duration_ms end)
        || case when manage then jsonb_build_object('upload_request_id',v.upload_request_id,'status',v.status,
            'owner_hidden',v.owner_hidden,'moderation_hidden',v.moderation_hidden,
            'embedding_status',v.embedding_status,'error_code',r.error_code) else '{}'::jsonb end
    from public.users u join public.upload_requests r on r.user_id=u.id
    where u.id=v.user_id and r.video_id=v.id;
$$;

create function public.read_videos(p_actor uuid,p_session uuid,p_owner uuid,p_video uuid,p_filter text,
    p_limit int,p_before timestamptz,p_last uuid)
returns jsonb language plpgsql stable security definer set search_path='' as $$
declare
    manage boolean;
    data jsonb;
begin
    if public.session_user_info(p_actor,p_session) is null then return '{"code":"ACCESS_NOT_AVAILABLE"}'; end if;
    if (p_owner is null)=(p_video is null) or p_limit is null or p_limit not between 1 and 20
        or (p_before is null)<>(p_last is null) then return '{"code":"NOT_FOUND"}'; end if;
    if p_video is not null then select user_id into p_owner from public.videos where id=p_video; end if;
    manage:=p_owner=p_actor or exists(select from public.users where id=p_actor and role='admin');
    if p_owner is null or (not manage and (p_filter is not null or
        not exists(select from public.users where id=p_owner and account_status='ACTIVE' and not is_banned)
        or exists(select from public.blocks where (blocker_id,blocked_user_id)
            in ((p_owner,p_actor),(p_actor,p_owner))))) then return '{"code":"NOT_FOUND"}'; end if;
    if not exists(select from public.users where id=p_owner) then return '{"code":"NOT_FOUND"}'; end if;
    select coalesce(jsonb_agg(public.video_dto(x,p_actor,manage and (p_video is null or (x).status<>'PUBLISHED'))
            order by (x).created_at desc,(x).id desc),'[]') into data
    from (select v as x from public.videos v where v.user_id=p_owner and v.status<>'DELETED'
        and (p_video is null or v.id=p_video) and (p_filter is null or v.status=p_filter)
        and (manage or public.visible_video(v,p_actor))
        and (p_before is null or (v.created_at,v.id)<(p_before,p_last))
        order by v.created_at desc,v.id desc limit p_limit+1) items;
    if p_video is not null and data='[]' then return '{"code":"NOT_FOUND"}'; end if;
    return jsonb_build_object('code','OK','items',data);
end
$$;

create function public.change_video(p_actor uuid,p_session uuid,p_video uuid,p_action text,p_hidden boolean,
    p_checked uuid)
returns jsonb language plpgsql security definer set search_path='' as $$
declare
    v public.videos;
    r public.upload_requests;
    owner_id uuid;
    admin boolean;
    pending boolean;
    a jsonb;
    part jsonb;
begin
    perform pg_advisory_xact_lock(90101,1);
    select user_id into owner_id from public.videos where id=p_video;
    perform 1 from public.users where id in (owner_id,p_actor) order by id for update;
    if (public.lock_app_session(p_actor,p_session)).session_id is null then return '{"code":"ACCESS_NOT_AVAILABLE"}'; end if;
    select role='admin' into admin from public.users where id=p_actor;
    select * into v from public.videos where id=p_video for update;
    if not found then
        if p_action='DELETE' then return '{"code":"EMPTY"}'; end if;
        return '{"code":"NOT_FOUND"}';
    end if;
    if p_action is null or p_action not in ('OWNER','MODERATION','DELETE')
        or (p_action='MODERATION' and not admin)
        or (p_action='OWNER' and owner_id<>p_actor)
        or (p_action='DELETE' and not admin and owner_id<>p_actor) then return '{"code":"NOT_FOUND"}'; end if;
    select * into strict r from public.upload_requests where video_id=v.id for update;
    if p_action='DELETE' then
        if v.status<>'DELETED' then
            update public.videos set status='DELETED',updated_at=clock_timestamp(),
                embedding_lease_token=null,embedding_lease_until=null where id=v.id;
            update public.upload_requests set state='CANCELLED',updated_at=clock_timestamp()
                where video_id=v.id;
            for a in select value from jsonb_array_elements(r.attempt_assets) loop
                foreach part in array array[a->'video',a->'thumbnail'] loop
                    insert into public.cleanup_jobs(operation,provider,target_type,resource_type,public_id,
                        provider_version,asset_key,next_retry_at)
                    values('DELETE_'||upper(part->>'resource_type'),'cloudinary','ASSET',part->>'resource_type',
                        part->>'public_id',(part#>>'{metadata,version}')::bigint,
                        'cloudinary/'||(part->>'resource_type')||'/'||(part->>'public_id'),
                        greatest(clock_timestamp(),r.lease_until))
                    on conflict(asset_key) do nothing;
                end loop;
            end loop;
        end if;
        select exists(select from jsonb_array_elements(r.attempt_assets) item
            join public.cleanup_jobs j on j.public_id in (item#>>'{video,public_id}',item#>>'{thumbnail,public_id}')
            where j.state<>'DONE') into pending;
        if not pending then return '{"code":"EMPTY"}'; end if;
        return jsonb_build_object('code','PENDING','data',jsonb_build_object(
            'video_id',v.id,'status','DELETED','cleanup_pending',true));
    end if;
    if v.status='DELETED' then return '{"code":"VIDEO_DELETED"}'; end if;
    if p_hidden is null or v.status not in ('PUBLISHED','HIDDEN') then return '{"code":"VIDEO_NOT_READY"}'; end if;
    if not p_hidden then
        if r.state<>'SUCCEEDED' or v.cloudinary_public_id is distinct from r.attempt_assets#>>'{-1,video,public_id}'
            or v.thumbnail_public_id is distinct from r.attempt_assets#>>'{-1,thumbnail,public_id}'
            or exists(select from public.cleanup_jobs where public_id in (v.cloudinary_public_id,v.thumbnail_public_id))
            then return '{"code":"MEDIA_UNAVAILABLE"}'; end if;
        if p_checked is distinct from r.attempt_token then
            return jsonb_build_object('code','CHECK','token',r.attempt_token,
                'assets',jsonb_build_array(r.attempt_assets#>'{-1,video,metadata}',r.attempt_assets#>'{-1,thumbnail,metadata}'));
        end if;
    end if;
    if p_action='OWNER' then v.owner_hidden:=p_hidden; else v.moderation_hidden:=p_hidden; end if;
    update public.videos set owner_hidden=v.owner_hidden,moderation_hidden=v.moderation_hidden,
        status=case when v.owner_hidden or v.moderation_hidden then 'HIDDEN' else 'PUBLISHED' end,
        updated_at=clock_timestamp() where id=v.id returning * into v;
    return jsonb_build_object('code','OK','data',jsonb_build_object('video_id',v.id,'status',v.status,
        'owner_hidden',v.owner_hidden,'moderation_hidden',v.moderation_hidden));
end
$$;
revoke all on function public.visible_video(public.videos,uuid),public.video_dto(public.videos,uuid,boolean)
    from public,anon,authenticated,service_role;
revoke all on function public.read_videos(uuid,uuid,uuid,uuid,text,int,timestamptz,uuid),
    public.change_video(uuid,uuid,uuid,text,boolean,uuid) from public,anon,authenticated;
grant execute on function public.read_videos(uuid,uuid,uuid,uuid,text,int,timestamptz,uuid),
    public.change_video(uuid,uuid,uuid,text,boolean,uuid) to service_role;

commit;
