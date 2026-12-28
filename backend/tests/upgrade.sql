do $$
declare
    before_row record;
    unchanged boolean;
begin
    for before_row in select * from prior_data loop
        execute format('select count(*)=1 and bool_and(to_jsonb(x) @> $1) from public.%I x',before_row.name)
            into unchanged using before_row.data;
        if unchanged is not true then raise exception 'lost data: %',before_row.name; end if;
    end loop;
    if not (public.get_runtime_policy() @> '{"upload_allowed":false,"playback_allowed":false}')
        or exists(select from public.cleanup_jobs where deletion_operation_id is not null)
        then raise exception 'policy or job changed'; end if;
    raise notice 'upgrade preserved all ten populated tables';
end
$$;
