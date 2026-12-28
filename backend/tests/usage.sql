begin;

do $$
declare
    processing numeric;
    estimate numeric;
begin
    select 2 * sum(ceil(seconds)) / 1000 into processing
    from (values (3.1),(3.1),(15.0)) as rendition(seconds);
    if processing is distinct from 0.046 then raise exception 'fractional duration'; end if;

    -- Chỉ lấy ảnh chụp mới nhất. Tệp tải lại đã dọn vẫn tính xử lý và đọc Range.
    with snapshots(measured_at,storage,delivery,units) as (
        values (1,178862783,277816655,20), (2,180080524,277816655,29)
    ), latest as (
        select * from snapshots order by measured_at desc limit 1
    )
    select (storage + 50*(5000000+22588) + 10*100000
           + delivery + 1050*(1.3*5000000+22588+100000) + 55*1048576)/1000000000.0
           + (units + 55*2 + 11)/1000.0 into estimate from latest;
    if estimate is distinct from 7.871415659 then raise exception 'forecast %', estimate; end if;
    raise notice 'forecast %, extra 720p processing %', estimate, processing;
end
$$;

do $$
declare
    snapshot jsonb := jsonb_build_object('plan','Free','unit','credits','reconciled',true,
        'window_start',now()-interval '720 hours','window_end',now(),'measured_at',now(),
        'storage_bytes',10,'actual_credits',1,'forecast_credits',2,
        'upload_bytes',2000000,'upload_calls',2);
    version uuid;
    sample record;
    decision text;
begin
    if has_function_privilege('authenticated','public.record_usage_review(jsonb,boolean,boolean)','execute')
       or has_table_privilege('anon','public.operational_usage_daily','select')
       or has_table_privilege('service_role','public.operational_usage_daily','update') then
        raise exception 'unexpected grant';
    end if;
    set local role service_role;
    perform public.record_usage_review(null,true,true);
    if public.get_runtime_policy() @> '{"upload_allowed":true}' then raise exception 'missing'; end if;
    for sample in select * from (values
        ('{"unit":"GB"}'::jsonb), ('{"reconciled":false}'), ('{"reflected_bytes":1}'),
        ('{"actual_credits":"invalid"}'), ('{"window_start":"invalid"}'),
        (jsonb_build_object('window_start',now()-interval '719 hours'))
    ) as cases(patch) loop
        perform public.record_usage_review(snapshot||sample.patch,true,true);
        if not public.get_runtime_policy() @> '{"upload_allowed":false,"playback_allowed":false}' then
            raise exception 'invalid evidence accepted';
        end if;
    end loop;
    for sample in select * from (values
        (14.999, 15, 'ok'), (15, 20, 'warn'), (19.9, 20, 'warn'),
        (20, 20, 'pause'), (1, 20.001, 'pause'), (null, 2, 'pause'), (1, null, 'pause')
    ) as cases(actual,forecast,expected) loop
        perform public.record_usage_review(snapshot || jsonb_build_object(
            'actual_credits',sample.actual,'forecast_credits',sample.forecast),true,true);
        decision := case
            when public.get_runtime_policy() @> '{"upload_allowed":false,"playback_allowed":false}' then 'pause'
            when not (public.get_runtime_policy() @> '{"upload_allowed":true,"playback_allowed":true}') then 'partial'
            when sample.actual >= 0.60 * 25 then 'warn'
            else 'ok' end;
        if decision <> sample.expected then raise exception 'review %: %', sample, decision; end if;
        raise notice 'actual %, forecast %, decision %', sample.actual, sample.forecast, decision;
    end loop;
    perform public.record_usage_review(snapshot || jsonb_build_object(
        'measured_at',now()-interval '25 hours','window_end',now()-interval '25 hours',
        'window_start',now()-interval '745 hours'),true,true);
    if not (public.get_runtime_policy() @> '{"upload_allowed":false,"playback_allowed":false}') then
        raise exception 'stale snapshot';
    end if;
    version := public.record_usage_review(snapshot,false,true);
    if not public.get_runtime_policy() @> jsonb_build_object('version',version,'lease_ttl_seconds',60,
        'upload_allowed',false,'playback_allowed',true) then raise exception 'pause'; end if;
    reset role;
    update public.operational_usage_daily set policy_reviewed_at = now()-interval '25 hours'
        where policy_version = version;
    if public.get_runtime_policy() @> '{"playback_allowed":true}' then raise exception 'expired'; end if;
end
$$;

rollback;
