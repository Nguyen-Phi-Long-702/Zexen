set -euo pipefail
sudo -u postgres psql -X -v ON_ERROR_STOP=1 -v runner="$(id -un)" <<'SQL'
create role anon;
create role authenticated;
create role service_role bypassrls;
create role :"runner" login noinherit;
grant anon,authenticated,service_role to :"runner";
SQL
for db in fresh upgrade; do
    sudo -u postgres createdb "$db"
    dbsql() { sudo -u postgres psql -X -v ON_ERROR_STOP=1 "$db" "$@"; }
    dbsql <<'SQL'
create schema extensions;
create schema auth;
create table auth.users(id uuid primary key, email text, encrypted_password text, created_at timestamptz, updated_at timestamptz);
create table auth.sessions(id uuid primary key, user_id uuid, created_at timestamptz, updated_at timestamptz);
create table auth.identities(id uuid, user_id uuid, provider text, provider_id text, identity_data jsonb,
    created_at timestamptz, updated_at timestamptz);
SQL
    for sql in migrations/*.sql; do
        echo "$db $sql"
        if [[ "$db" == upgrade && "$sql" == migrations/009_catalog.sql ]]; then
            cat tests/poc.sql "$sql" tests/upgrade.sql | dbsql
        else
            dbsql < "$sql"
        fi
        dbsql < tests/grants.sql
    done
    for sql in tests/{catalog,auth,google,sessions,usage,upload,cleanup,lexical}.sql; do
        echo "$db $sql"
        dbsql < "$sql"
    done
    python3 tests/session_race.py "$db"
    python3 tests/permissions.py "$db" "$RUNNER_TEMP/postgrest"
    python3 tests/budget_race.py "$db"
done
