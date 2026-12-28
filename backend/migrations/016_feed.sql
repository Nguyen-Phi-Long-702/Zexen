begin;

-- Khóa mốc thời gian ở lúc lập phiên. Chỉ áp dụng seen khi lập danh sách.
create function public.feed_candidates(actor uuid,cutoff timestamptz,replay_seen boolean,ranking text)
returns jsonb language sql stable set search_path='' as $$
    with base as materialized (
        select v.id,v.created_at,v.view_count from public.videos v
        where v.user_id<>actor and public.visible_video(v,actor)
    ), recent as (
        select b.* from base b where replay_seen or not exists(
            select from public.watch_events e where e.user_id=actor and e.video_id=b.id
            and e.event_type in ('watch','skip') and e.received_at>cutoff-interval '24 hours'
            and e.received_at<=cutoff)
        order by b.created_at desc,b.id desc limit 200
    ), ranked as (
        select id,created_at,case when ranking='popular' then view_count::double precision
            else 0.5*ln(1.0+view_count)/greatest(1,ln(1.0+max(view_count) over ()))
                +0.5/(1+greatest(0,extract(epoch from cutoff-created_at)/86400)) end score
        from recent
    )
    select jsonb_build_object('items',coalesce(jsonb_agg(jsonb_build_object('id',id,'reason','popular')
            order by score desc,created_at desc,id desc),'[]'),
        'cold_start',true,'initial_empty_reason',case when count(*)=0 then
            case when exists(select from base) then 'ALL_SEEN' else 'NO_CONTENT' end end)
    from ranked;
$$;

-- Đọc video, tác giả và trạng thái tương tác trong một truy vấn.
create function public.feed_rows(actor uuid,items jsonb,consumed int,take_count int)
returns table(pos int,dto jsonb) language sql stable set search_path='' as $$
    select i.ord::int,jsonb_build_object(
        'id',v.id,'user',jsonb_build_object('id',u.id,'username',u.username,
            'display_name',u.display_name,'avatar_url',u.avatar_url),
        'video_url',v.video_url,'thumbnail_url',v.thumbnail_url,'caption',v.caption,
        'hashtags',v.hashtags,'duration_ms',v.duration_ms,'view_count',v.view_count,
        'like_count',v.like_count,'comment_count',v.comment_count,'created_at',v.created_at,
        'is_liked',l.user_id is not null,'is_favorited',f.user_id is not null,
        'is_following_author',a.follower_id is not null,'recommendation_reason',i.item->>'reason')
    from jsonb_array_elements(items) with ordinality i(item,ord)
    join public.videos v on v.id=(i.item->>'id')::uuid
    join public.users u on u.id=v.user_id
    left join public.likes l on l.user_id=actor and l.video_id=v.id
    left join public.favorites f on f.user_id=actor and f.video_id=v.id
    left join public.follows a on a.follower_id=actor and a.following_id=v.user_id
    where i.ord>consumed and v.user_id<>actor and public.visible_video(v,actor)
    order by i.ord limit take_count;
$$;
revoke all on function public.feed_candidates(uuid,timestamptz,boolean,text),
    public.feed_rows(uuid,jsonb,int,int) from public,anon,authenticated,service_role;
commit;
