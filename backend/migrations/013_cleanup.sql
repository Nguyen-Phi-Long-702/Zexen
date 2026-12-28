begin;

alter table public.cleanup_jobs
    add column absent_at timestamptz,
    add column retry_cycles int not null default 0;

-- Caller phải giữ khóa điều phối trước khi đọc và chuyển trạng thái.
create function public.cleanup_safe(j public.cleanup_jobs) returns boolean
language sql stable set search_path='' as $$
    select case when j.target_type='AUTH_USER' then
        j.provider='supabase' and exists(
            select from public.deletion_markers m, jsonb_array_elements(m.inventory) e
            where m.operation_id=j.deletion_operation_id and m.subject_user_id=j.auth_user_id
              and m.inventory_closed_at is not null and m.state<>'COMPLETED'
              and e->>'target_key'=j.auth_key and e->>'job_id'=j.id::text)
        and not exists(select from public.users where id=j.auth_user_id)
    else j.provider='cloudinary'
        and not exists(select from public.videos where status<>'DELETED'
            and j.public_id in (cloudinary_public_id,thumbnail_public_id))
        and not exists(select from public.users where avatar_public_id=j.public_id)
        and not exists(select from public.upload_requests r
            where r.state in ('RESERVED','UPLOADING','PROCESSING')
              and j.public_id in (r.attempt_assets#>>'{-1,video,public_id}',
                r.attempt_assets#>>'{-1,thumbnail,public_id}',r.attempt_assets#>>'{-1,avatar,public_id}'))
        and (j.deletion_operation_id is null or exists(
            select from public.deletion_markers m, jsonb_array_elements(m.inventory) e
            where m.operation_id=j.deletion_operation_id and m.state<>'COMPLETED'
              and e->>'target_key'=j.asset_key and e->>'job_id'=j.id::text
              and coalesce((e->>'settle_after')::timestamptz,'-infinity')<=statement_timestamp()))
    end;
$$;

create function public.claim_cleanup() returns jsonb
language plpgsql security definer set search_path='' as $$
declare
    j public.cleanup_jobs;
    r public.upload_requests;
    ts timestamptz;
begin
    perform pg_advisory_xact_lock(90101,1);
    perform pg_advisory_xact_lock(90101,2);
    ts := clock_timestamp();
    if exists(select from public.cleanup_jobs where state='RUNNING' and lease_until>ts) then return null; end if;

    select * into r from public.upload_requests where state in ('RESERVED','UPLOADING','PROCESSING')
        and lease_until<=ts and attempt_assets->-1->>'resolved'='false' order by lease_until limit 1;
    if found then
        perform 1 from public.users where id=r.user_id for update;
        perform 1 from public.operational_usage_daily where provider='cloudinary'
            and usage_day=(r.attempt_assets->-1->>'usage_day')::date for update;
        update public.videos set status='FAILED',updated_at=ts where id=r.video_id and status in ('UPLOADING','PROCESSING');
        update public.upload_requests set state='FAILED',error_code='STALE_UPLOAD',updated_at=ts,
            attempt_assets=jsonb_set(attempt_assets,'{-1,usage_unknown}','true')
            where user_id=r.user_id and request_id=r.request_id and attempt_token=r.attempt_token;
        perform public.settle_upload(r.user_id,null,r.request_id,r.attempt_token,
            '{"calls":0,"spent_bytes":0}','STALE_UPLOAD');
    end if;
    update public.cleanup_jobs set state=case when attempts>=4 then 'FAILED' else 'PENDING' end,
        last_error_code='LEASE_EXPIRED',lease_token=null,lease_until=null,updated_at=ts,
        next_retry_at=ts+make_interval(mins=>case attempts when 1 then 1 when 2 then 5 else 30 end)
        where state='RUNNING' and lease_until<=ts;
    select * into j from public.cleanup_jobs where state='PENDING' and attempts<4 and next_retry_at<=clock_timestamp()
        order by next_retry_at,id limit 1 for update;
    if not found then return null; end if;
    update public.cleanup_jobs set state='RUNNING',attempts=attempts+1,lease_token=gen_random_uuid(),
        lease_until=clock_timestamp()+interval '120 seconds',updated_at=clock_timestamp()
        where id=j.id returning * into j;
    return jsonb_build_object('id',j.id,'token',j.lease_token,'target',j.target_type,
        'key',coalesce(j.asset_key,j.auth_key),'resource',j.resource_type,'public_id',j.public_id,
        'auth_id',j.auth_user_id,'version',j.provider_version,'safe',public.cleanup_safe(j));
end
$$;

create function public.check_cleanup(p_id uuid,p_token uuid,p_key text,p_version bigint)
returns boolean language plpgsql security definer set search_path='' as $$
declare j public.cleanup_jobs;
begin
    perform pg_advisory_xact_lock(90101,2);
    select * into j from public.cleanup_jobs where id=p_id and state='RUNNING' and lease_token=p_token
        and coalesce(asset_key,auth_key)=p_key for update;
    if not found or j.lease_until<=clock_timestamp()+interval '30 seconds' or not public.cleanup_safe(j)
        then return false; end if;
    if j.target_type='AUTH_USER' then return p_version is null; end if;
    if p_version is null or p_version<=0 or j.provider_version<>p_version then return false; end if;
    update public.cleanup_jobs set provider_version=p_version,absent_at=null where id=j.id;
    return true;
end
$$;

create function public.finish_cleanup(p_id uuid,p_token uuid,p_key text,p_version bigint,p_result text,p_wait int)
returns boolean language plpgsql security definer set search_path='' as $$
declare
    j public.cleanup_jobs;
    ts timestamptz;
    done boolean;
    r public.upload_requests;
    a jsonb;
begin
    perform pg_advisory_xact_lock(90101,1);
    perform pg_advisory_xact_lock(90101,2);
    select * into j from public.cleanup_jobs where id=p_id and state='RUNNING' and lease_token=p_token
        and coalesce(asset_key,auth_key)=p_key and provider_version is not distinct from p_version;
    if not found or j.lease_until<=clock_timestamp() or p_result is null
        or p_result not in ('DESTROYED','ABSENT','UNKNOWN','UNSAFE') then return false; end if;
    if not public.cleanup_safe(j) then p_result:='UNSAFE'; end if;
    if j.target_type='ASSET' then
        select * into r from public.upload_requests where state in ('FAILED','CANCELLED')
            and j.public_id in (attempt_assets#>>'{-1,video,public_id}',
                attempt_assets#>>'{-1,thumbnail,public_id}',attempt_assets#>>'{-1,avatar,public_id}');
        if found then
            perform 1 from public.users where id=r.user_id for update;
            perform 1 from public.operational_usage_daily where provider='cloudinary'
                and usage_day=(r.attempt_assets->-1->>'usage_day')::date for update;
            select * into r from public.upload_requests where user_id=r.user_id and request_id=r.request_id for update;
            a:=r.attempt_assets->-1;
        end if;
    end if;
    ts:=clock_timestamp();
    done:=(p_result='DESTROYED' and (p_version is not null or j.target_type='AUTH_USER'))
        or (p_result='ABSENT' and (j.target_type='AUTH_USER' or j.absent_at is not null and j.absent_at<=ts-interval '1 minute'));
    update public.cleanup_jobs set state=case when done then 'DONE' when attempts>=4 then 'FAILED' else 'PENDING' end,
        lease_until=null,lease_token=null,updated_at=ts,
        absent_at=case when p_result='ABSENT' then coalesce(absent_at,ts) end,
        last_error_code=case when not done then p_result end,
        next_retry_at=ts+greatest(make_interval(secs=>greatest(p_wait,0)),
            make_interval(mins=>case attempts when 1 then 1 when 2 then 5 else 30 end))
        where id=p_id and lease_token=p_token and lease_until>clock_timestamp();
    if not found then return false; end if;
    if done and a is not null and r.lease_until<=ts and not exists(
        select from jsonb_each(a) e where e.key in ('video','thumbnail','avatar')
        and not exists(select from public.cleanup_jobs c where c.state='DONE'
            and c.asset_key='cloudinary/'||(e.value->>'resource_type')||'/'||(e.value->>'public_id'))
    ) then
        update public.upload_requests set attempt_assets=jsonb_set(attempt_assets,'{-1,resolved}','true'),
            updated_at=ts,lease_until=null where user_id=r.user_id and request_id=r.request_id
            and attempt_token=r.attempt_token and state in ('FAILED','CANCELLED');
    end if;
    return true;
end
$$;

create function public.retry_cleanup(p_actor uuid,p_session uuid,p_id uuid,p_key text,p_updated timestamptz,p_fixed boolean)
returns boolean language plpgsql security definer set search_path='' as $$
begin
    perform pg_advisory_xact_lock(90101,2);
    if p_fixed is not true or (public.lock_app_session(p_actor,p_session)).session_id is null
        or not exists(select from public.users where id=p_actor and role='admin') then return false; end if;
    update public.cleanup_jobs j set attempts=0,retry_cycles=retry_cycles+1,state='PENDING',
        next_retry_at=clock_timestamp(),updated_at=clock_timestamp(),absent_at=null
        where id=p_id and state='FAILED' and attempts=4 and updated_at=p_updated
          and coalesce(asset_key,auth_key)=p_key and public.cleanup_safe(j);
    if not found then return false; end if;
    insert into public.admin_audit_log(actor_id,action,target_type,target_id,result_code)
        values(p_actor,'RETRY_CLEANUP','CLEANUP_JOB',p_id,'CAUSE_FIXED');
    return true;
end
$$;

create function public.claim_embedding() returns jsonb
language plpgsql security definer set search_path='' as $$
declare v public.videos;
begin
    perform pg_advisory_xact_lock(90101,3);
    if exists(select from public.videos where embedding_lease_until>clock_timestamp()) then return null; end if;
    select * into v from public.videos where status='PUBLISHED' and embedding_status='PENDING'
        and embedding_attempts<4 and coalesce(embedding_next_retry_at,'-infinity')<=clock_timestamp()
        and embedding_lease_until is null order by id limit 1 for update;
    if not found then return null; end if;
    update public.videos set embedding_attempts=embedding_attempts+1,embedding_lease_token=gen_random_uuid(),
        embedding_lease_until=clock_timestamp()+interval '2 minutes' where id=v.id returning * into v;
    return jsonb_build_object('id',v.id,'token',v.embedding_lease_token);
end
$$;

-- Lần tra cứu trước đó không thấy nhưng callback nay đã chứng minh asset tồn tại.
create function public.late_asset() returns trigger language plpgsql set search_path='' as $$
begin
    if old.state='DONE' and old.provider_version is null and new.provider_version is not null then
        new.state:=case when old.attempts>=4 then 'FAILED' else 'PENDING' end;
        new.next_retry_at:=clock_timestamp();
        new.absent_at:=null;
        new.last_error_code:='LATE_ASSET';
    end if;
    return new;
end
$$;
create trigger late_asset before update of provider_version on public.cleanup_jobs
    for each row execute function public.late_asset();

revoke all on function public.cleanup_safe(public.cleanup_jobs),public.late_asset()
    from public,anon,authenticated,service_role;
revoke all on function public.claim_cleanup(),
    public.check_cleanup(uuid,uuid,text,bigint),
    public.finish_cleanup(uuid,uuid,text,bigint,text,int),
    public.retry_cleanup(uuid,uuid,uuid,text,timestamptz,boolean),
    public.claim_embedding() from public,anon,authenticated;
grant execute on function public.claim_cleanup(),
    public.check_cleanup(uuid,uuid,text,bigint),
    public.finish_cleanup(uuid,uuid,text,bigint,text,int),
    public.retry_cleanup(uuid,uuid,uuid,text,timestamptz,boolean),
    public.claim_embedding() to service_role;

commit;
