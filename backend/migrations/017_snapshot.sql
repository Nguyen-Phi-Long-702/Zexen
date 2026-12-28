begin;

create function public.read_feed(p_actor uuid,p_session uuid,p_creation uuid,p_feed uuid,p_offset int,
    p_limit int,p_mode text,p_replay boolean)
returns jsonb language plpgsql security definer set search_path='' as $$
declare
    f public.feed_sessions;
    ts timestamptz;
    candidates jsonb;
    videos jsonb;
    more boolean;
    last_pos int;
begin
    if (p_creation is null)=(p_feed is null) or p_offset is null or p_offset not between 0 and 200
        or p_limit is null or p_limit not between 1 and 20 or p_mode is null or p_mode not in ('popular','hybrid')
        or (p_creation is not null and (p_offset<>0 or p_replay is null))
        then return '{"code":"INVALID_FEED_REQUEST"}'; end if;
    perform from public.users where id=p_actor for update;
    if public.session_user_info(p_actor,p_session) is null then return '{"code":"ACCESS_NOT_AVAILABLE"}'; end if;
    if (public.get_runtime_policy()->>'playback_allowed')::boolean is not true then
        return '{"code":"DEMO_BUDGET_PAUSED"}';
    end if;
    ts:=clock_timestamp();
    select * into f from public.feed_sessions where user_id=p_actor
        and (creation_id=p_creation or id=p_feed) for update;
    if found then
        if f.invalidated_at is not null or f.expires_at<=ts then return '{"code":"FEED_SESSION_EXPIRED"}'; end if;
        if f.mode<>p_mode or f.page_size<>p_limit or (p_creation is not null and f.replay<>p_replay)
            then return jsonb_build_object('code',case when p_creation is null then 'INVALID_CURSOR'
                else 'FEED_CREATION_CONFLICT' end); end if;
    elsif p_feed is not null then
        return '{"code":"NOT_FOUND"}';
    else
        delete from public.feed_sessions where user_id=p_actor
            and coalesce(invalidated_at,expires_at)<ts-interval '24 hours';
        update public.feed_sessions set invalidated_at=ts where id in (
            select id from public.feed_sessions where user_id=p_actor and invalidated_at is null
                and expires_at>ts order by created_at desc,id desc offset 1);
        candidates:=public.feed_candidates(p_actor,ts,p_replay,p_mode);
        insert into public.feed_sessions(user_id,creation_id,mode,replay,page_size,items,cold_start,
            initial_empty_reason,created_at,expires_at)
            values(p_actor,p_creation,p_mode,p_replay,p_limit,candidates->'items',
                (candidates->>'cold_start')::boolean,candidates->>'initial_empty_reason',ts,ts+interval '30 minutes')
            returning * into f;
    end if;
    with page as (
        select *,row_number() over(order by pos) as n from public.feed_rows(p_actor,f.items,p_offset,p_limit+1)
    )
    select coalesce(jsonb_agg(dto order by pos) filter(where n<=p_limit),'[]'),
        count(*)>p_limit,max(pos) filter(where n<=p_limit)
    into videos,more,last_pos from page;
    return jsonb_build_object('code','OK','session_id',f.id,'expires_at',f.expires_at,'offset',last_pos,
        'replay',f.replay,'videos',videos,'has_more',more,'feed_mode',f.mode,'cold_start',f.cold_start,
        'empty_reason',case when videos='[]' then coalesce(f.initial_empty_reason,'EXHAUSTED') end);
end
$$;
revoke all on function public.read_feed(uuid,uuid,uuid,uuid,int,int,text,boolean) from public,anon,authenticated;
grant execute on function public.read_feed(uuid,uuid,uuid,uuid,int,int,text,boolean) to service_role;
commit;
