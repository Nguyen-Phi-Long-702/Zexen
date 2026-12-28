begin;

create function public.comments_api(p_actor uuid,p_session uuid,p_target uuid,p_action text,
    p_text text,p_limit int,p_before timestamptz,p_last uuid)
returns jsonb language plpgsql security definer set search_path='' as $$
declare
    admin boolean;
    clip public.videos;
    note public.comments;
    target_id uuid;
    rows_json jsonb;
begin
    if public.session_user_info(p_actor,p_session) is null then return '{"code":"ACCESS_NOT_AVAILABLE"}'; end if;
    select role='admin' into admin from public.users where id=p_actor;
    if p_action='DELETE' then
        select video_id into target_id from public.comments where id=p_target;
        if not found then return '{"code":"EMPTY"}'; end if;
        perform from public.videos where id=target_id for update;
        select * into note from public.comments where id=p_target for update;
        if not found then return '{"code":"EMPTY"}'; end if;
        if note.user_id<>p_actor and not admin then return '{"code":"NOT_FOUND"}'; end if;
        delete from public.comments where id=p_target;
        return '{"code":"EMPTY"}';
    end if;
    if p_action='POST' then
        select user_id into target_id from public.videos where id=p_target;
        perform from public.users where id in (p_actor,target_id) order by id for update;
        if (public.lock_app_session(p_actor,p_session)).session_id is null then return '{"code":"ACCESS_NOT_AVAILABLE"}'; end if;
        select * into clip from public.videos where id=p_target for update;
        if not found or not public.visible_video(clip,p_actor) then return '{"code":"NOT_FOUND"}'; end if;
        if p_text is null or char_length(p_text) not between 1 and 500 or btrim(p_text)=''
            or p_text<>normalize(p_text,NFC) then raise exception 'invalid comment'; end if;
        insert into public.comments(user_id,video_id,content) values(p_actor,p_target,p_text) returning * into note;
    elsif p_action='GET' then
        if p_limit is null or p_limit not between 1 and 20 or (p_before is null)<>(p_last is null)
            then return '{"code":"INVALID_CURSOR"}'; end if;
    else
        return '{"code":"NOT_FOUND"}';
    end if;
    select jsonb_agg(x.dto order by x.created_at desc,x.id desc) into rows_json from (
        select c.id,c.created_at,jsonb_build_object('id',c.id,'video_id',c.video_id,
            'content',c.content,'created_at',c.created_at,'can_delete',admin or c.user_id=p_actor,
            'user',jsonb_build_object('id',u.id,'username',u.username,'display_name',u.display_name,
                'avatar_url',u.avatar_url)) dto
        from public.comments c join public.users u on u.id=c.user_id
        where c.video_id=p_target and (note.id is null or c.id=note.id)
            and (p_before is null or (c.created_at,c.id)<(p_before,p_last))
            and u.account_status='ACTIVE' and not u.is_banned and u.admitted_at is not null
            and not exists(select from public.blocks b where (b.blocker_id,b.blocked_user_id)
                in ((p_actor,u.id),(u.id,p_actor)))
        order by c.created_at desc,c.id desc limit coalesce(p_limit,1)+1
    ) x;
    select * into clip from public.videos where id=p_target;
    if not found or not public.visible_video(clip,p_actor) then return '{"code":"NOT_FOUND"}'; end if;
    if p_action='POST' then
        return jsonb_build_object('code','CREATED','comment',rows_json->0,'comment_count',clip.comment_count);
    end if;
    return jsonb_build_object('code','OK','items',coalesce(rows_json,'[]'));
end
$$;
revoke all on function public.comments_api(uuid,uuid,uuid,text,text,int,timestamptz,uuid) from public,anon,authenticated;
grant execute on function public.comments_api(uuid,uuid,uuid,text,text,int,timestamptz,uuid) to service_role;
commit;
