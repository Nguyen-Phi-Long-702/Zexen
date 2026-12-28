begin;

-- Profile và watermark được khóa cùng dòng khi tính lại. Upsert cũng giữ được
-- invalidation nếu lần tính đầu tiên vừa tạo profile nhưng chưa commit.
create function public.invalidate_video_inputs() returns trigger language plpgsql set search_path='' as $$
declare author uuid; clip uuid;
begin
    if tg_table_name='users' then
        author:=new.id;
    else
        author:=new.user_id;
        clip:=new.id;
    end if;
    insert into public.user_profiles(user_id,profile_dirty)
        select distinct s.user_id,true from public.videos v
        join lateral (
            select user_id from public.likes where video_id=v.id
            union all select user_id from public.favorites where video_id=v.id
            union all select user_id from public.watch_events where video_id=v.id and event_type='watch'
                and received_at>=now()-interval '90 days' and watch_duration_ms*10>video_duration_ms*7
        ) s on s.user_id<>author
        where v.user_id=author and (clip is null or v.id=clip)
        order by s.user_id
        on conflict(user_id) do update set profile_dirty=true;
    return new;
end
$$;
create trigger invalidate_clip after update of status,embedding_status on public.videos
    for each row when (old.status<>new.status or old.embedding_status<>new.embedding_status)
    execute function public.invalidate_video_inputs();
create trigger invalidate_author after update of account_status,is_banned on public.users
    for each row when (old.account_status<>new.account_status or old.is_banned<>new.is_banned)
    execute function public.invalidate_video_inputs();

create function public.defer_embedding(clip uuid) returns void language sql set search_path='' as $$
    update public.videos set embedding_lease_until=null,embedding_lease_token=null,
        embedding_status=case when embedding_attempts>=4 then 'FAILED' else 'PENDING' end,
        embedding_next_retry_at=clock_timestamp()+case embedding_attempts
            when 1 then interval '1 minute' when 2 then interval '5 minutes' when 3 then interval '30 minutes' end
        where id=clip and embedding_status='PENDING';
$$;

create or replace function public.claim_embedding() returns jsonb
language plpgsql security definer set search_path='' as $$
declare v public.videos;
begin
    perform pg_advisory_xact_lock(90101,3);
    select * into v from public.videos where embedding_lease_until is not null
        order by embedding_lease_until,id limit 1 for update;
    if found then
        if v.embedding_lease_until>clock_timestamp() then return null; end if;
        perform public.defer_embedding(v.id);
    end if;
    select * into v from public.videos x where x.status='PUBLISHED' and public.visible_video(x,null)
        and embedding_status='PENDING' and embedding_attempts<4
        and coalesce(embedding_next_retry_at,'-infinity')<=clock_timestamp()
        and embedding_lease_until is null order by created_at,id limit 1 for update;
    if not found then return null; end if;
    update public.videos set embedding_attempts=embedding_attempts+1,embedding_lease_token=gen_random_uuid(),
        embedding_lease_until=clock_timestamp()+interval '2 minutes' where id=v.id returning * into v;
    return jsonb_build_object('id',v.id,'token',v.embedding_lease_token,'caption',v.caption,'hashtags',v.hashtags);
end
$$;

create function public.finish_embedding(p_id uuid,p_token uuid,p_contract text,p_vector jsonb)
returns boolean language plpgsql security definer set search_path='' as $$
declare v public.videos; vec extensions.vector(768);
begin
    select * into v from public.videos where id=p_id and embedding_status='PENDING'
        and embedding_lease_token=p_token for update;
    if not found or v.embedding_lease_until<=clock_timestamp() then return false; end if;
    if p_contract='lexical-fnv1a-v1-768' and jsonb_typeof(p_vector)='array' and public.visible_video(v,null) then
        if jsonb_array_length(p_vector)=768 then
            begin
                vec:=p_vector::text::extensions.vector(768);
            exception when data_exception then vec:=null;
            end;
        end if;
    end if;
    if vec is null or abs(extensions.vector_norm(vec)-1)>0.0001 then
        perform public.defer_embedding(p_id);
        return true;
    end if;
    update public.videos set embedding=vec,embedding_status='READY',embedding_contract=p_contract,
        embedding_lease_until=null,embedding_lease_token=null,embedding_next_retry_at=null
        where id=p_id and embedding_lease_until>clock_timestamp();
    return found;
end
$$;

revoke all on function public.invalidate_video_inputs(),public.defer_embedding(uuid)
    from public,anon,authenticated,service_role;
revoke all on function public.finish_embedding(uuid,uuid,text,jsonb) from public,anon,authenticated;
grant execute on function public.finish_embedding(uuid,uuid,text,jsonb) to service_role;
commit;
