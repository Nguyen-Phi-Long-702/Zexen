begin;

create function public.set_relation(p_actor uuid,p_session uuid,p_kind text,p_target uuid,p_desired boolean)
returns jsonb language plpgsql security definer set search_path='' as $$
declare
    author uuid;
    available boolean;
    total int;
    clip public.videos;
begin
    if p_target is null or p_desired is null or p_kind is null or p_kind not in ('like','follow')
        then return '{"code":"NOT_FOUND"}'; end if;
    if p_kind='like' then
        select user_id into author from public.videos where id=p_target;
    else
        author:=p_target;
    end if;
    perform from public.users where id in (author,p_actor) order by id for update;
    if (public.lock_app_session(p_actor,p_session)).session_id is null then
        return '{"code":"ACCESS_NOT_AVAILABLE"}';
    end if;
    if p_kind='like' then
        select * into clip from public.videos where id=p_target for update;
        available:=found and public.visible_video(clip,p_actor);
        if p_desired then
            if available is not true then return '{"code":"NOT_FOUND"}'; end if;
            insert into public.likes(user_id,video_id) values(p_actor,p_target) on conflict do nothing;
        else
            delete from public.likes where user_id=p_actor and video_id=p_target;
        end if;
        if available then select like_count into total from public.videos where id=p_target; end if;
        return jsonb_build_object('code','OK','liked',p_desired,'like_count',total);
    end if;
    if p_actor=p_target then return '{"code":"SELF_FOLLOW_NOT_ALLOWED"}'; end if;
    available:=exists(select from public.users where id=p_target and account_status='ACTIVE'
        and not is_banned and admitted_at is not null)
        and not exists(select from public.blocks where (blocker_id,blocked_user_id)
            in ((p_actor,p_target),(p_target,p_actor)));
    if p_desired then
        if not available then return '{"code":"NOT_FOUND"}'; end if;
        insert into public.follows(follower_id,following_id) values(p_actor,p_target) on conflict do nothing;
    else
        delete from public.follows where follower_id=p_actor and following_id=p_target;
    end if;
    if available then select follower_count into total from public.users where id=p_target; end if;
    return jsonb_build_object('code','OK','following',p_desired,'follower_count',total);
end
$$;
revoke all on function public.set_relation(uuid,uuid,text,uuid,boolean) from public,anon,authenticated;
grant execute on function public.set_relation(uuid,uuid,text,uuid,boolean) to service_role;
commit;
