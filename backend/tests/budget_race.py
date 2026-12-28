"""Wait for real lock contention before releasing each transaction."""
import subprocess
import sys
import time
import uuid

db = sys.argv[1]
assert db in ("fresh", "upgrade")
psql = ["sudo", "-u", "postgres", "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", db]


def sql(query):
    return subprocess.check_output(psql + ["-c", query], text=True, timeout=10).strip()



import concurrent.futures
import threading

users = [uuid.uuid4() for _ in range(3)]
for i,u in enumerate(users):
    sql(f"""
        insert into auth.users(id) values('{u}');
        insert into users(id,username,display_name,admitted_at,notice_version,notice_accepted_at)
            values('{u}','budget_{i}','Race',now(),'poc-email-v1',now());
        insert into app_auth_bindings(user_id,provider,provider_subject,provenance)
            values('{u}','EMAIL','{u}','ADMIN_REVIEW');
        insert into app_sessions(session_id,user_id,provider,provider_subject,expires_at)
            values('{u}','{u}','EMAIL','{u}',now()+interval '168 hours');
    """)

review = """select record_usage_review(jsonb_build_object('plan','Free','unit','credits','reconciled',true,
    'window_start',now()-interval '720 hours','window_end',now(),'measured_at',now(),
    'storage_bytes',10,'actual_credits',1,'forecast_credits',2,'upload_bytes',3000000,'upload_calls',8,
    'reflected_calls',(select sum(processing_units) from operational_usage_daily),
    'reconciled_attempts',(select jsonb_agg(attempt_token) from upload_requests where state='FAILED')),true,true)"""


def race(queries):
    barrier = threading.Barrier(len(queries))
    def run(q):
        barrier.wait(timeout=5)
        return sql(q)
    with concurrent.futures.ThreadPoolExecutor(len(queries)) as pool:
        return list(pool.map(run, queries))


assert len(set(race([review]*3))) == 3
actor, creation = users[0], uuid.uuid4()
page = f"select read_feed('{actor}','{actor}','{creation}',null,0,1,'hybrid',false)->>'session_id'"
sessions = race([page]*5)
assert sessions[0] and len(set(sessions)) == 1
assert sql(f"select count(*) from feed_sessions where user_id='{actor}'") == "1"
print(db, "five concurrent creates, one snapshot")

def reserve(u):
    return f"""select reserve_upload('{u}','{u}',gen_random_uuid(),jsonb_build_object(
        'kind','AVATAR','avatar_bytes',100,'avatar_sha256',repeat('a',64),'metadata_hash',repeat('b',64)))->>'code'"""


assert sorted(race([reserve(users[0])]*3)) == ['OK','UPLOAD_BUSY','UPLOAD_BUSY']
assert sorted(race([reserve(u) for u in users[1:]])) == ['OK','UPLOAD_BUSY']
sql(review)
assert sql("select remaining_calls from operational_usage_daily where upload_allowed order by policy_reviewed_at desc limit 1") == "6"
assert sql("select count(*) from upload_requests where lease_until>now()") == "2"
print(db, "concurrent reviews, same owner, global leases and pending reservations passed")

sql("update upload_requests set lease_until=now() where state='UPLOADING'")
for name in ("cleanup", "embedding"):
    outcomes = race([f"select claim_{name}() is not null"]*5)
    assert outcomes.count("t") == 1, name
    print(db, name, "five contenders, one lease")

actor_a, actor_b = users[:2]
def follow(a, b, desired):
    return f"select set_relation('{a}','{a}','follow','{b}',{desired})->>'following'"


for desired in ("true", "false"):
    results = race([follow(actor_a,actor_b,desired), follow(actor_b,actor_a,desired)]*2)
    assert results == [desired]*4
    expected = int(desired == "true")
    assert sql(f"""select count(*) from users where id in ('{actor_a}','{actor_b}')
        and follower_count={expected} and following_count={expected}""") == "2"
print(db, "reciprocal follow retry counters passed")

target = sql("select id from videos where status='PUBLISHED' order by id limit 1")
assert target
before = int(sql(f"select like_count from videos where id='{target}'"))
for desired in ("true","false"):
    results = race([f"select set_relation('{a}','{a}','like','{target}',{desired})->>'liked'"
                    for a in [actor_a,actor_b]*2])
    assert results == [desired]*4
    assert int(sql(f"select like_count from videos where id='{target}'")) == before + 2*int(desired=="true")
print(db, "two viewers repeated likes and unlikes passed")
