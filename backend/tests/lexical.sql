begin;
set local search_path = pg_temp, extensions, pg_catalog;

select extversion, extnamespace::regnamespace from pg_extension where extname = 'vector';

do $$
begin
    if not exists (select from pg_extension where extname = 'vector'
                   and extnamespace = 'extensions'::regnamespace
                   and string_to_array(extversion, '.')::int[] >= array[0,7,0]) then
        raise exception 'pgvector version or schema';
    end if;
    if vector_norm('[0,0]'::vector) <> 0 or vector_norm(l2_normalize('[0,0]'::vector)) <> 0
       or abs(vector_norm(l2_normalize('[3,4]'::vector)) - 1) > 1e-7 then
        raise exception 'normalization';
    end if;
end
$$;

-- Cửa sổ đã lọc quyền. Token "nam" có bucket 543, dấu dương.
create temporary table fixture(id uuid, status text, contract text, v vector(768)) on commit drop;
insert into fixture
select lpad(i::text,32,'0')::uuid,
       case i when 25 then 'PENDING' when 26 then 'FAILED' else 'READY' end,
       case i when 24 then 'old' when 25 then null when 26 then null else 'lexical-fnv1a-v1-768' end,
       case when i in (25,26) then null else
           array_fill(0::real,array[543]) ||
           array[case when i in (21,23) then 0 when i=22 then -1 else 1 end,
                 case when i=21 then 1 else 0 end]::real[] || array_fill(0::real,array[223])
       end
from generate_series(1,26) i;

do $$
begin
    if (select vector_norm(avg(v)) from fixture where right(id::text,2) in ('01','22')) is distinct from 0
       or (select vector_norm(avg(v)) from fixture where right(id::text,2)='23') is distinct from 0
       or (select vector_norm(avg(v)) from fixture where id <= lpad('5',32,'0')::uuid) is distinct from 1 then
        raise exception 'unexpected average';
    end if;
end
$$;

create temporary view nearest as
with candidates as materialized (
    select id,v from fixture
    where status='READY' and contract='lexical-fnv1a-v1-768' and v is not null and vector_norm(v)>1e-8
), profile as (
    select l2_normalize(avg(v)) as p from fixture
    where id <= lpad('5',32,'0')::uuid
    having count(distinct id)>=5 and vector_norm(avg(v))>1e-8
)
select id, v <=> p as distance from candidates cross join profile
where (select count(*) from candidates)>=20
order by distance, id desc limit 50;

explain (analyze,buffers) select * from nearest;

do $$
declare
    ids int[];
    distances float8[];
begin
    select array_agg(right(id::text,2)::int), array_agg(distance) into ids, distances from nearest;
    if ids is distinct from array(select generate_series(20,1,-1)) || array[21,22]
       or distances is distinct from array_fill(0::float8,array[20]) || array[1,2]::float8[] then
        raise exception 'wrong neighbors: %, %', ids, distances;
    end if;
    insert into fixture select lpad(i::text,32,'0')::uuid, status, contract, v
        from fixture cross join generate_series(27,76) i where id = lpad('1',32,'0')::uuid;
    select array_agg(right(id::text,2)::int) into ids from nearest;
    if ids is distinct from array(select generate_series(76,27,-1)) then
        raise exception 'top 50 tie';
    end if;
end
$$;

rollback;
