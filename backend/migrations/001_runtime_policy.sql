begin;

create extension if not exists vector with schema extensions;
create extension if not exists pg_trgm with schema extensions;

do $$
begin
    if not exists (
        select from pg_extension
        where extname = 'vector'
          and string_to_array(extversion, '.')::int[] >= array[0, 7, 0]
          and to_regprocedure(format('%I.l2_normalize(%I.vector)',
              extnamespace::regnamespace, extnamespace::regnamespace)) is not null
    ) then
        raise exception 'Required vector normalization unavailable';
    end if;
end
$$;

-- Chưa có sổ đối soát, không cấp quyền tải hoặc phát.
create function public.get_runtime_policy()
returns jsonb
language sql stable security invoker
set search_path = ''
as $$
    select jsonb_build_object('version', 'unreviewed', 'upload_allowed', false,
                              'playback_allowed', false, 'lease_ttl_seconds', 60);
$$;

revoke execute on function public.get_runtime_policy() from public, anon, authenticated;
grant execute on function public.get_runtime_policy() to service_role;

commit;
