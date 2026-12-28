begin;

do $$
declare
    snapshot jsonb := jsonb_build_object('plan','Free','unit','credits','reconciled',true,
        'window_start',now()-interval '720 hours','window_end',now(),'measured_at',now(),
        'storage_bytes',10,'actual_credits',1,'forecast_credits',2,
        'upload_bytes',2000000,'upload_calls',2);
    version uuid;
begin
    if has_function_privilege('authenticated','public.record_usage_review(jsonb,boolean,boolean)','execute')
       or has_table_privilege('anon','public.operational_usage_daily','select')
       or has_table_privilege('service_role','public.operational_usage_daily','update') then
        raise exception 'unexpected grant';
    end if;
    set local role service_role;
    perform public.record_usage_review(null,true,true);
    if public.get_runtime_policy() @> '{"upload_allowed":true}' then raise exception 'missing'; end if;
    perform public.record_usage_review(snapshot || '{"actual_credits":20,"forecast_credits":20}',true,true);
    if public.get_runtime_policy() @> '{"playback_allowed":true}' then raise exception 'actual'; end if;
    perform public.record_usage_review(snapshot || '{"forecast_credits":21}',true,true);
    if public.get_runtime_policy() @> '{"upload_allowed":true}' then raise exception 'forecast'; end if;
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
