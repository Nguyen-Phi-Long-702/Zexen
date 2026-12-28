"""Exercise the runner's isolated PostgREST with temporary roles and signing key."""
import base64
import hmac
import json
import os
import secrets
import signal
import subprocess
import sys
import time
import urllib.error
import urllib.request
import uuid

db, binary = sys.argv[1:]
assert db in ("fresh", "upgrade")
secret = secrets.token_hex(32)


def encode(value):
    return base64.urlsafe_b64encode(value).rstrip(b"=")


def jwt(role):
    claims = {"role": role, "sub": str(uuid.uuid4()), "exp": int(time.time()) + 120}
    payload = encode(b'{"alg":"HS256","typ":"JWT"}') + b"." + encode(json.dumps(claims).encode())
    return (payload + b"." + encode(hmac.digest(secret.encode(), payload, "sha256"))).decode()


def request(path, token, data=None, method=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request("http://127.0.0.1:3000/" + path, data, headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=3) as response:
            return response.status, response.read()
    except urllib.error.HTTPError as error:
        return error.code, error.read()


def sql(query):
    result = subprocess.run(["sudo", "-u", "postgres", "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", db],
                            input=query, text=True, capture_output=True, timeout=15)
    if result.returncode:
        raise RuntimeError("isolated SQL fixture failed")
    return result.stdout.splitlines()


env = dict(os.environ, PGRST_DB_URI="postgresql:///" + db + "?host=/var/run/postgresql",
           PGRST_DB_ANON_ROLE="anon", PGRST_JWT_SECRET=secret, PGRST_SERVER_HOST="127.0.0.1",
           PGRST_DB_SCHEMAS="public", PGRST_LOG_LEVEL="error")
server = subprocess.Popen([binary], env=env)
try:
    for _ in range(60):
        try:
            status, body = request("rpc/get_runtime_policy", jwt("service_role"), b"{}")
            if status == 200:
                assert json.loads(body)["upload_allowed"] is False
                break
        except urllib.error.URLError:
            pass
        time.sleep(0.25)
    else:
        raise RuntimeError("service control failed")
    tables = sql("select tablename from pg_tables where schemaname='public'")
    assert len(tables) == 21
    for role, token, expected in [("anonymous", None, 401), ("anon", jwt("anon"), 401),
                                  ("authenticated", jwt("authenticated"), 403)]:
        checks = [(table + "?limit=1", None, "GET") for table in tables]
        checks += [("users", b'{"role":"admin"}', "PATCH"), ("videos", b'{"view_count":700}', "PATCH"),
                   ("rpc/get_runtime_policy", b"{}", "POST"),
                   ("rpc/create_auth_challenge", json.dumps({"p_nonce_hash": "f"*64}).encode(), "POST")]
        for rpc, params in {
            "refresh_app_session": ["session_id"],
            "claim_cleanup": [],
            "read_feed": ["actor","session","creation","feed","offset","limit","mode","replay"],
            "record_events": ["actor","session","events"],
            "compute_user_profile": ["actor","contract"],
            "prepare_profile": ["actor","session","creation"],
            "set_relation": ["actor","session","kind","target","desired"],
            "comments_api": ["actor","session","target","action","text","limit","before","last"],
            "claim_embedding": [],
            "finish_embedding": ["id","token","contract","vector"],
            "read_videos": ["actor","session","owner","video","filter","limit","before","last"],
            "change_video": ["actor","session","video","action","hidden","checked"],
            "check_cleanup": ["id","token","key","version"],
            "finish_cleanup": ["id","token","key","version","result","wait"],
            "retry_cleanup": ["actor","session","id","key","updated","fixed"],
            "record_usage_review": ["snapshot","upload","playback"],
            "upload_progress": ["user_id","request_id","token","result"],
            "reserve_upload": ["user_id","session_id","request_id","data"],
            "complete_upload": ["user_id","session_id","request_id","token","result"],
            "fail_upload": ["user_id","request_id","token","result","error"],
            "get_upload_status": ["user_id","session_id","request_id"],
            "revoke_app_session": ["user_id", "session_id"],
            "review_auth_binding": ["actor_id", "session_id", "target_id", "approved_at",
                                    "auth_updated_at", "identity_id", "provider", "verified_subject"],
        }.items():
            checks.append(("rpc/" + rpc, json.dumps({"p_" + k: None for k in params}).encode(), "POST"))
        for path, data, method in checks:
            status, body = request(path, token, data, method)
            assert status == expected and json.loads(body)["code"] == "42501", (role, method, path, status)
        print(db, role, len(checks), "denied with SQLSTATE 42501", expected)
    assert sql("""select not exists(select from users where role='admin')
        and not exists(select from videos where view_count=700)
        and not exists(select from app_auth_challenges where nonce_hash=repeat('f',64))""") == ["t"]
    u = "24a7162f-1720-4726-a5f4-d58519d1e434"
    sql(f"""
        insert into auth.users(id) values('{u}');
        insert into users(id,username,display_name,admitted_at,notice_version,notice_accepted_at)
            values('{u}','api_fixture','Test',now(),'poc-email-v1',now());
        insert into app_auth_bindings(user_id,provider,provider_subject,provenance)
            values('{u}','EMAIL','{u}','ADMIN_REVIEW');
        insert into app_sessions(session_id,user_id,provider,provider_subject,expires_at)
            values('{u}','{u}','EMAIL','{u}',now()+interval '168 hours');
        select record_usage_review(jsonb_build_object('plan','Free','unit','credits','reconciled',true,
            'window_start',now()-interval '720 hours','window_end',now(),'measured_at',now(),
            'storage_bytes',10,'actual_credits',1,'forecast_credits',2,'upload_bytes',3000000,'upload_calls',12),true,true);
    """)
    subprocess.run(["go","test","-count=1","-race","-v","-tags=integration","-run","^TestPostgRESTUpload$",
                    "./internal/modules/videos"], check=True, env=dict(os.environ,RUNNER_JWT=jwt("service_role")))
    assert sql(f"""select video_count=1 and (select count(*) from upload_requests where user_id='{u}'
        and state='SUCCEEDED' and attempt_no=1 and (attempt_assets->0->>'calls')::int=2)=1
        from users where id='{u}'""") == ["t"]
    binary = os.path.join(os.environ["RUNNER_TEMP"],"upload-fixture")
    subprocess.run(["go","test","-race","-tags=integration","-c","-o",binary,"./internal/modules/videos"], check=True)
    sql("update cleanup_jobs set next_retry_at=now()+interval '1 day'")
    for stage in ("reserved","received","before_commit","after_commit"):
        key = uuid.uuid4()
        child = subprocess.run([binary,"-test.run=^TestPostgRESTUpload$"], timeout=20,
            env=dict(os.environ,RUNNER_JWT=jwt("service_role"),KILL_STAGE=stage,CRASH_ID=str(key)))
        assert child.returncode == -signal.SIGKILL, stage
        published = stage == "after_commit"
        assert sql(f"""select state, jsonb_array_length(attempt_assets), coalesce(attempt_assets->0->>'calls','0')
            from upload_requests where request_id='{key}'""") == [
            ("SUCCEEDED" if published else "UPLOADING")+"|1|"+("2" if stage.endswith("commit") else "0")]
        if published:
            assert sql(f"select video_count from users where id='{u}'") == ["2"]
            assert sql(f"select count(*) from cleanup_jobs where public_id like 'zexen/{key}/%'") == ["0"]
        else:
            sql(f"update upload_requests set lease_until=now() where request_id='{key}'")
            for _ in range(2):
                j = json.loads(sql("select claim_cleanup()")[0])
                assert j["safe"] and str(key) in j["public_id"]
                assert sql(f"""select check_cleanup('{j['id']}','{j['token']}','{j['key']}',1)""") == ["t"]
                assert sql(f"""select finish_cleanup('{j['id']}','{j['token']}','{j['key']}',1,'DESTROYED',0)""") == ["t"]
            assert sql(f"select state,attempt_assets->0->>'resolved' from upload_requests where request_id='{key}'")==["FAILED|true"]
        print(db,"SIGKILL",stage,"inventory and publication passed")
finally:
    server.terminate()
    server.wait(timeout=5)
