begin;

create function public.compute_user_profile(p_actor uuid,p_contract text)
returns boolean language plpgsql security definer set search_path='' as $$
declare
    watermark bigint;
    center extensions.vector(768);
    total integer;
begin
    if p_contract is distinct from 'lexical-fnv1a-v1-768' then return false; end if;
    select input_version into watermark from public.users where id=p_actor and account_status='ACTIVE'
        and not is_banned and admitted_at is not null for update;
    if not found then return false; end if;
    insert into public.user_profiles(user_id) values(p_actor) on conflict do nothing;
    perform from public.user_profiles where user_id=p_actor for update;
    with signals as (
        select video_id,created_at as at_time from public.likes where user_id=p_actor
        union all select video_id,created_at from public.favorites where user_id=p_actor
        union all select video_id,received_at from public.watch_events where user_id=p_actor
            and event_type='watch' and watch_duration_ms*10>video_duration_ms*7
            and received_at>=now()-interval '90 days'
    ), recent as (
        select video_id,max(at_time) as last_positive from signals group by video_id
    ), chosen as (
        select v.embedding from recent r join public.videos v on v.id=r.video_id
        where public.visible_video(v,p_actor) and v.user_id<>p_actor and v.embedding_status='READY'
            and v.embedding_contract=p_contract and extensions.vector_norm(v.embedding)>1e-8
            and extensions.vector_norm(v.embedding)<'Infinity'::float8
        order by r.last_positive desc,v.id desc limit 30
    )
    select count(*),extensions.avg(embedding) into total,center from chosen;
    if total>=5 and extensions.vector_norm(center)>1e-8 and extensions.vector_norm(center)<'Infinity'::float8 then
        center:=extensions.l2_normalize(center);
    else
        center:=null;
    end if;
    update public.user_profiles set embedding=center,embedding_contract=p_contract,
        source_version=watermark,updated_at=clock_timestamp(),profile_dirty=false where user_id=p_actor;
    return true;
end
$$;

create function public.prepare_profile(p_actor uuid,p_session uuid,p_creation uuid)
returns boolean language plpgsql security definer set search_path='' set lock_timeout='800ms' as $$
declare contract constant text:='lexical-fnv1a-v1-768'; watermark bigint;
begin
    select input_version into watermark from public.users where id=p_actor for update;
    if public.session_user_info(p_actor,p_session) is null
        or (public.get_runtime_policy()->>'playback_allowed')::boolean is not true then return false; end if;
    if exists(select from public.feed_sessions where user_id=p_actor and creation_id=p_creation) then return true; end if;
    if exists(select from public.user_profiles where user_id=p_actor and not profile_dirty
        and embedding_contract=contract and updated_at>clock_timestamp()-interval '6 hours'
        and watermark-source_version between 0 and 4) then return true; end if;
    return public.compute_user_profile(p_actor,contract);
end
$$;

create function public.signal_changed() returns trigger language plpgsql set search_path='' as $$
declare actor uuid; counterpart uuid;
begin
    if tg_table_name='blocks' then
        actor:=coalesce(new.blocker_id,old.blocker_id);
        counterpart:=coalesce(new.blocked_user_id,old.blocked_user_id);
    elsif tg_table_name='follows' then
        actor:=coalesce(new.follower_id,old.follower_id);
    else
        actor:=coalesce(new.user_id,old.user_id);
    end if;
    perform from public.users where id in (actor,counterpart) order by id for update;
    update public.users set input_version=input_version+1 where id in (actor,counterpart);
    if tg_op='DELETE' or counterpart is not null then
        update public.user_profiles set profile_dirty=true where user_id in (actor,counterpart);
    end if;
    if tg_op='DELETE' then return old; end if;
    return new;
end
$$;
create trigger signal_like after insert or delete on public.likes for each row execute function public.signal_changed();
create trigger signal_favorite after insert or delete on public.favorites for each row execute function public.signal_changed();
create trigger signal_follow after insert or delete on public.follows for each row execute function public.signal_changed();
create trigger signal_block after insert or delete on public.blocks for each row execute function public.signal_changed();

revoke all on function public.signal_changed() from public,anon,authenticated,service_role;
revoke all on function public.compute_user_profile(uuid,text),public.prepare_profile(uuid,uuid,uuid)
    from public,anon,authenticated;
grant execute on function public.compute_user_profile(uuid,text),public.prepare_profile(uuid,uuid,uuid) to service_role;
commit;
