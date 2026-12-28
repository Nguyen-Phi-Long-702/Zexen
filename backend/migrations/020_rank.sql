begin;

-- Chỉ xếp hạng khi tạo snapshot. Các trang sau đọc lại cùng dãy ID và lý do.
create function public.rank_snapshot() returns trigger language plpgsql set search_path='' as $$
declare
    contract constant text:='lexical-fnv1a-v1-768';
    interest extensions.vector(768);
    pool jsonb;
    result jsonb:='[]';
    chosen jsonb;
    extra jsonb;
    slots int[];
    n int;
    e int;
    main_idx int;
    explore_idx int;
    salt text;
begin
    if new.mode<>'hybrid' or new.items='[]' then return new; end if;
    select p.embedding into interest from public.user_profiles p join public.users u on u.id=p.user_id
        where u.id=new.user_id and p.embedding_contract=contract and not p.profile_dirty
        and p.updated_at>new.created_at-interval '6 hours' and u.input_version-p.source_version between 0 and 4
        and extensions.vector_norm(p.embedding)>1e-8 and extensions.vector_norm(p.embedding)<'Infinity'::float8;
    if interest is not null and 20<=(
        select count(*) from (select 1 from public.videos v where v.embedding_status='READY'
            and v.embedding_contract=contract and public.visible_video(v,new.user_id)
            and extensions.vector_norm(v.embedding)>1e-8 and extensions.vector_norm(v.embedding)<'Infinity'::float8
            limit 20) valid
    ) then
        new.cold_start:=false;
        with candidates as materialized (
            select v.* from jsonb_array_elements(new.items) x
                join public.videos v on v.id=(x->>'id')::uuid
        ), vectors as materialized (
            select id,embedding from candidates where embedding_status='READY' and embedding_contract=contract
                and extensions.vector_norm(embedding)>1e-8 and extensions.vector_norm(embedding)<'Infinity'::float8
        ), nearest as materialized (
            select id,embedding operator(extensions.<=>) interest as distance from vectors
                order by distance,id desc limit 50
        ), scores as (
            select v.id,v.created_at,v.view_count,n.distance,
                case when n.id is not null then
                    0.5*greatest(0,least(1,1-n.distance/2))+
                    0.2*least(1,v.like_count::float8/greatest(v.view_count,1))+
                    0.2/(1+greatest(0,extract(epoch from new.created_at-v.created_at)/86400))+
                    case when f.following_id is not null then 0.1 else 0 end
                end as score
            from candidates v left join nearest n on n.id=v.id
                left join public.follows f on f.following_id=v.user_id and f.follower_id=new.user_id
        )
        select jsonb_agg(jsonb_build_object('id',id,'reason',
            case when distance is null then 'popular' else 'personalized' end)
            order by score desc nulls last,case when distance is null then view_count end desc,created_at desc,id desc)
            into pool from scores;
    else
        new.cold_start:=true;
        pool:=new.items;
    end if;
    while jsonb_array_length(pool)>0 loop
        n:=least(new.page_size,jsonb_array_length(pool));
        e:=least(n-1,greatest(1,floor(n*0.15)::int));
        salt:=new.id::text||':'||jsonb_array_length(result)::text||':';
        select jsonb_agg(x order by ord) into chosen
            from jsonb_array_elements(pool) with ordinality a(x,ord) where ord<=n-e;
        select coalesce(jsonb_agg(x order by ord),'[]') into pool
            from jsonb_array_elements(pool) with ordinality a(x,ord) where ord>n-e;
        if e>0 then
            select jsonb_agg(x order by priority desc,draw) into extra from (
                select x,v.created_at>=new.created_at-interval '7 days' priority,md5(salt||v.id::text) draw
                from jsonb_array_elements(pool) x join public.videos v on v.id=(x->>'id')::uuid
                order by priority desc,draw limit e
            ) sample;
            select coalesce(jsonb_agg(x order by ord),'[]') into pool
                from jsonb_array_elements(pool) with ordinality a(x,ord) where not extra @> jsonb_build_array(x);
        end if;
        slots:=array(select i from generate_series(1,n) i order by md5(salt||'slot'||i::text) limit e);
        main_idx:=0;
        explore_idx:=0;
        for i in 1..n loop
            if i=any(slots) then
                result:=result||jsonb_build_array((extra->explore_idx)||'{"reason":"exploration"}'::jsonb);
                explore_idx:=explore_idx+1;
            else
                result:=result||jsonb_build_array(chosen->main_idx);
                main_idx:=main_idx+1;
            end if;
        end loop;
    end loop;
    new.items:=result;
    return new;
end
$$;

revoke all on function public.rank_snapshot() from public,anon,authenticated,service_role;
create trigger rank_snapshot before insert on public.feed_sessions
    for each row when (new.mode='hybrid' and new.items<>'[]'::jsonb)
    execute function public.rank_snapshot();
commit;
