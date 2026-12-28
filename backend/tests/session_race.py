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


for action in ("logout", "ban", "delete", "refresh"):
    u, s = uuid.uuid4(), uuid.uuid4()
    sql(f"""
        insert into auth.users(id) values('{u}');
        insert into auth.identities(id,user_id,provider,provider_id) values('{u}','{u}','email','{u}');
        insert into auth.sessions(id,user_id,created_at) values('{s}','{u}',now());
        insert into users(id,username,display_name,admitted_at,notice_version,notice_accepted_at)
            values('{u}','race_user','Race',now(),'old',now());
        insert into app_auth_bindings(user_id,provider,provider_subject,provenance)
            values('{u}','EMAIL','{u}','INVITED_EMAIL');
        select open_app_session('{u}','{s}','EMAIL','{u}','old',null);
    """)
    check = f"select refresh_app_session('{s}') is not null;"
    assert sql(check) == "t"
    mutation = {
        "ban": f"update users set is_banned=true where id='{u}';",
        "delete": f"update users set account_status='DELETING' where id='{u}';",
        "logout": f"select revoke_app_session('{u}','{s}');",
        "refresh": check,
    }[action]
    with subprocess.Popen(psql, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True) as holder:
        holder.stdin.write(f"begin; {mutation} select 'locked';\n")
        holder.stdin.flush()
        if action in ("logout", "refresh"):
            assert holder.stdout.readline().strip() == "t"
        assert holder.stdout.readline().strip() == "locked"
        request = f"set application_name='waiting_refresh'; set role service_role; {check}"
        with subprocess.Popen(psql + ["-c", request], stdout=subprocess.PIPE, text=True) as waiting:
            try:
                for _ in range(50):
                    if sql("""select exists(select from pg_stat_activity where application_name='waiting_refresh'
                           and cardinality(pg_blocking_pids(pid))>0)""") == "t":
                        break
                    time.sleep(.05)
                else:
                    raise AssertionError("no lock contention")
            finally:
                holder.stdin.write("commit;\n")
                holder.stdin.flush()
            output, _ = waiting.communicate(timeout=5)
            assert waiting.returncode == 0 and output.strip() == ("t" if action == "refresh" else "f")
    if action != "refresh":
        assert sql(f"select reserve_upload('{u}','{s}',gen_random_uuid(),'{{}}')->>'code'") == "ACCESS_NOT_AVAILABLE"
    assert sql("select count(*) from upload_requests where user_id='" + str(u) + "'") == "0"
    sql(f"delete from auth.users where id='{u}';")
    print(db, "refresh vs", action, "verified")
