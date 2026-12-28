begin;

create table public.operational_usage_daily (
    provider text not null,
    usage_day date not null,
    outbound_bytes bigint not null default 0 check (outbound_bytes >= 0),
    processing_units bigint not null default 0 check (processing_units >= 0),
    provider_snapshot jsonb,
    measured_at timestamptz,
    policy_version uuid,
    policy_reviewed_at timestamptz,
    upload_allowed boolean,
    playback_allowed boolean,
    remaining_bytes bigint not null default 0 check (remaining_bytes >= 0),
    remaining_calls int not null default 0 check (remaining_calls >= 0),
    primary key (provider, usage_day),
    check ((provider_snapshot is null) = (measured_at is null)),
    check (num_nonnulls(policy_version, policy_reviewed_at, upload_allowed, playback_allowed) in (0,4)),
    check (not (upload_allowed or playback_allowed) or measured_at is not null)
);

alter table public.operational_usage_daily enable row level security;
revoke all on public.operational_usage_daily from public, anon, authenticated, service_role;

-- Hạn mức mỗi lần đối soát là phần còn lại đã trừ mọi cam kết đang treo.
create function public.record_usage_review(p_snapshot jsonb, p_upload boolean, p_playback boolean)
returns uuid language plpgsql security definer set search_path = ''
as $$
declare
    reviewed timestamptz;
    measured timestamptz := (p_snapshot->>'measured_at')::timestamptz;
    window_end timestamptz := (p_snapshot->>'window_end')::timestamptz;
    actual numeric := (p_snapshot->>'actual_credits')::numeric;
    forecast numeric := (p_snapshot->>'forecast_credits')::numeric;
    allowance bigint := (p_snapshot->>'upload_bytes')::bigint;
    calls int := (p_snapshot->>'upload_calls')::int;
    version uuid;
    valid boolean;
begin
    perform pg_advisory_xact_lock(90101,4);
    reviewed := clock_timestamp();
    version := gen_random_uuid();
    valid := p_snapshot->>'plan' = 'Free' and p_snapshot->>'unit' = 'credits'
        and p_snapshot->'reconciled' = 'true'::jsonb
        and measured between reviewed - interval '24 hours' and reviewed
        and window_end between measured - interval '24 hours' and measured
        and window_end - (p_snapshot->>'window_start')::timestamptz = interval '720 hours'
        and (p_snapshot->>'storage_bytes')::bigint >= 0
        and actual >= 0 and actual < 20 and forecast between actual and 20;
    p_playback := coalesce(valid and p_playback, false);
    p_upload := coalesce(valid and p_upload and allowance > 0 and calls >= 2
        and actual + allowance / 1000000000.0 + calls / 1000.0 <= 20, false);
    insert into public.operational_usage_daily as d
        (provider, usage_day, provider_snapshot, measured_at, policy_version, policy_reviewed_at,
         upload_allowed, playback_allowed, remaining_bytes, remaining_calls)
    values ('cloudinary', (reviewed at time zone 'UTC')::date,
        case when measured is not null then p_snapshot end, measured, version, reviewed,
        p_upload, p_playback, case when p_upload then allowance else 0 end,
        case when p_upload then calls else 0 end)
    on conflict (provider, usage_day) do update set
        provider_snapshot = excluded.provider_snapshot, measured_at = excluded.measured_at,
        policy_version = excluded.policy_version, policy_reviewed_at = excluded.policy_reviewed_at,
        upload_allowed = excluded.upload_allowed, playback_allowed = excluded.playback_allowed,
        remaining_bytes = excluded.remaining_bytes, remaining_calls = excluded.remaining_calls;
    return version;
end
$$;

create or replace function public.get_runtime_policy()
returns jsonb language sql stable security definer set search_path = ''
as $$
    with latest as (
        select *, policy_reviewed_at >= statement_timestamp() - interval '24 hours'
            and measured_at >= statement_timestamp() - interval '24 hours' as fresh
        from public.operational_usage_daily
        where provider = 'cloudinary' and policy_reviewed_at is not null
        order by policy_reviewed_at desc limit 1
    )
    select jsonb_build_object(
        'version', coalesce((select policy_version::text from latest), 'unreviewed'),
        'upload_allowed', coalesce((select fresh and upload_allowed from latest), false),
        'playback_allowed', coalesce((select fresh and playback_allowed from latest), false),
        'lease_ttl_seconds', 60);
$$;

revoke all on function public.record_usage_review(jsonb,boolean,boolean),
    public.get_runtime_policy() from public, anon, authenticated, service_role;
grant execute on function public.record_usage_review(jsonb,boolean,boolean),
    public.get_runtime_policy() to service_role;

commit;
