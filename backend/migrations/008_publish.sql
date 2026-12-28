begin;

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
    update public.users set video_count=video_count+1 where id=p_user_id;
    return result||'{"code":"DONE","status":"PUBLISHED"}'::jsonb;
end
$$;

create function public.get_upload_status(p_user_id uuid,p_session_id uuid,p_request_id uuid)
returns jsonb language sql stable security definer set search_path = '' as $$
    select jsonb_build_object(
        'upload_request_id',r.request_id,
        'resource',jsonb_build_object('kind',r.kind,'id',coalesce(r.video_id,r.user_id)),
        'state',r.state,'error_code',r.error_code,
        'cleanup_pending',exists (
            select from jsonb_array_elements(r.attempt_assets) a
            join public.cleanup_jobs j on j.asset_key in (
                'cloudinary/video/'||(a->'video'->>'public_id'),
                'cloudinary/image/'||(a->'thumbnail'->>'public_id'),
                'cloudinary/image/'||(a->'avatar'->>'public_id'))
            where j.state<>'DONE'
        ) or (r.state in ('CANCELLED','FAILED') and r.attempt_assets->-1->>'resolved' is distinct from 'true'),
        'video_id',r.video_id,'status',v.status,'embedding_status',v.embedding_status)
        || case when r.kind='AVATAR' and r.state='SUCCEEDED' and u.avatar_version=r.expected_avatar_version+1
                 and u.avatar_public_id=r.attempt_assets->-1->'avatar'->>'public_id'
            then jsonb_build_object('avatar_url',u.avatar_url) else '{}'::jsonb end
    from public.upload_requests r join public.users u on u.id=r.user_id
    left join public.videos v on v.id=r.video_id and v.user_id=r.user_id and v.upload_request_id=r.request_id
    where r.user_id=p_user_id and r.request_id=p_request_id
      and public.session_user_info(p_user_id,p_session_id) is not null;
$$;

revoke all on function public.get_upload_status(uuid,uuid,uuid) from public,anon,authenticated,service_role;
grant execute on function public.get_upload_status(uuid,uuid,uuid) to service_role;

commit;
