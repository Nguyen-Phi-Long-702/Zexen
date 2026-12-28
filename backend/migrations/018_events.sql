begin;

create function public.record_events(p_actor uuid,p_session uuid,p_events jsonb)
returns jsonb language plpgsql security definer set search_path='' as $$
declare
    item jsonb;
    event_key uuid;
    clip_id uuid;
    kind text;
    duration bigint;
    clip public.videos;
    previous public.watch_events;
    received timestamptz;
    accepted int:=0;
    duplicates int:=0;
    views int:=0;
    signals int:=0;
    rejected jsonb:='[]';
    reason text;
begin
    if jsonb_typeof(p_events) is distinct from 'array' or jsonb_array_length(p_events) not between 1 and 20
        then raise exception 'invalid batch'; end if;
    perform from public.users where id=p_actor for update;
    if public.session_user_info(p_actor,p_session) is null then return '{"code":"ACCESS_NOT_AVAILABLE"}'; end if;
    received:=clock_timestamp();
    -- Khóa theo UUID trước khi trigger trên ledger ghi bộ đếm.
    perform from public.videos where id in (select (e->>'video_id')::uuid from jsonb_array_elements(p_events) e)
        order by id for update;
    for item in select value from jsonb_array_elements(p_events) loop
        event_key:=(item->>'event_id')::uuid;
        clip_id:=(item->>'video_id')::uuid;
        kind:=item->>'event_type';
        duration:=(item->>'watch_duration_ms')::bigint;
        reason:=null;
        select * into previous from public.watch_events where user_id=p_actor and event_id=event_key;
        if found then
            if (previous.video_id,previous.event_type,previous.watch_duration_ms)
                is not distinct from (clip_id,kind,duration) then
                duplicates:=duplicates+1;
                continue;
            end if;
            reason:='EVENT_ID_CONFLICT';
        else
            select * into clip from public.videos where id=clip_id;
            if not found or not public.visible_video(clip,p_actor) then
                reason:='VIDEO_UNAVAILABLE';
            elsif duration is null or duration not between 0 and clip.duration_ms or
                kind is distinct from (case when duration>=3000 then 'watch' else 'skip' end) then
                reason:='INVALID_DURATION';
            end if;
        end if;
        if reason is not null then
            rejected:=rejected||jsonb_build_array(jsonb_build_object('event_id',event_key,'code',reason));
            continue;
        end if;
        insert into public.watch_events(user_id,event_id,video_id,event_type,watch_duration_ms,video_duration_ms,received_at)
            values(p_actor,event_key,clip_id,kind,duration,clip.duration_ms,received)
            on conflict(user_id,event_id) do nothing;
        if not found then raise exception 'unexpected event race'; end if;
        accepted:=accepted+1;
        if clip.user_id<>p_actor then
            signals:=signals+1;
            if kind='watch' then
                insert into public.daily_video_views(user_id,video_id,view_date)
                    values(p_actor,clip_id,(received at time zone 'UTC')::date) on conflict do nothing;
                if found then views:=views+1; end if;
            end if;
        end if;
    end loop;
    if signals>0 then
        update public.users set input_version=input_version+signals where id=p_actor;
    end if;
    return jsonb_build_object('accepted',accepted,'duplicates',duplicates,'rejected',rejected,'counted_views',views);
end
$$;
revoke all on function public.record_events(uuid,uuid,jsonb) from public,anon,authenticated;
grant execute on function public.record_events(uuid,uuid,jsonb) to service_role;
commit;
