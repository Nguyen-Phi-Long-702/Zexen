begin;

-- EXECUTE mặc định của PUBLIC là quyền toàn cục, không thể thu hồi chỉ trong một schema.
alter default privileges for role current_user revoke execute on functions from public;
alter default privileges for role current_user in schema public
    revoke all on functions from public, anon, authenticated, service_role;
alter default privileges for role current_user in schema public
    revoke all on tables from public, anon, authenticated, service_role;
alter default privileges for role current_user in schema public
    revoke all on sequences from public, anon, authenticated, service_role;

create table public.users (
    id uuid primary key references auth.users(id) on delete cascade,
    username text collate "C" not null check (username ~ '^[a-zA-Z0-9_]{3,20}$'),
    display_name text not null check (char_length(display_name) between 1 and 50),
    bio text check (char_length(bio) <= 160),
    avatar_url text,
    avatar_public_id text,
    avatar_version bigint not null default 0 check (avatar_version >= 0),
    role text not null default 'user' check (role in ('user', 'admin')),
    is_banned boolean not null default false,
    account_status text not null default 'ACTIVE' check (account_status in ('ACTIVE', 'DELETING')),
    admitted_at timestamptz not null,
    notice_version text not null check (btrim(notice_version) <> ''),
    notice_accepted_at timestamptz not null,
    input_version bigint not null default 0 check (input_version >= 0),
    follower_count int not null default 0 check (follower_count >= 0),
    following_count int not null default 0 check (following_count >= 0),
    video_count int not null default 0 check (video_count >= 0),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    check ((avatar_url is null) = (avatar_public_id is null))
);
create unique index idx_users_username_ci on public.users (lower(username));
create index idx_users_username_search on public.users using gin (username extensions.gin_trgm_ops);
create index idx_users_display_name_search on public.users using gin (display_name extensions.gin_trgm_ops);

create table public.user_profiles (
    user_id uuid primary key references public.users(id) on delete cascade,
    embedding extensions.vector(768),
    embedding_contract text,
    source_version bigint not null default 0 check (source_version >= 0),
    profile_dirty boolean not null default true,
    updated_at timestamptz not null default now(),
    check (embedding is null or embedding_contract is not null)
);

create table public.auth_invitations (
    id uuid primary key default gen_random_uuid(),
    code_hash text not null unique check (code_hash ~ '^[0-9a-f]{64}$'),
    email_normalized text check (email_normalized <> '' and email_normalized = lower(btrim(email_normalized))),
    expires_at timestamptz not null,
    consumed_at timestamptz,
    consumed_by uuid,
    claim_until timestamptz,
    check (consumed_by is null or consumed_at is not null),
    check (consumed_at is null or (claim_until is null and consumed_at < expires_at))
);

create table public.app_auth_bindings (
    user_id uuid primary key references public.users(id) on delete cascade,
    provider text not null check (provider in ('EMAIL', 'GOOGLE')),
    provider_subject text not null check (btrim(provider_subject) <> ''),
    approved_at timestamptz not null default now(),
    provenance text not null check (provenance in ('INVITED_EMAIL', 'INVITED_GOOGLE', 'ADMIN_REVIEW')),
    invitation_id uuid,
    check (provenance = 'ADMIN_REVIEW' or provenance = 'INVITED_' || provider),
    unique (provider, provider_subject),
    unique (user_id, provider, provider_subject)
);

alter table public.auth_invitations add foreign key (consumed_by)
    references public.users(id) on delete set null;
alter table public.app_auth_bindings add foreign key (invitation_id)
    references public.auth_invitations(id) on delete set null;

create table public.app_sessions (
    session_id uuid primary key,
    user_id uuid not null references public.users(id) on delete cascade,
    provider text not null,
    provider_subject text not null,
    created_at timestamptz not null default now(),
    expires_at timestamptz not null,
    revoked_at timestamptz,
    foreign key (user_id, provider, provider_subject)
        references public.app_auth_bindings(user_id, provider, provider_subject),
    check (expires_at = created_at + interval '168 hours')
);

create table public.app_auth_challenges (
    id uuid primary key default gen_random_uuid(),
    nonce_hash text not null unique check (nonce_hash ~ '^[0-9a-f]{64}$'),
    expires_at timestamptz not null default now() + interval '10 minutes',
    consumed_at timestamptz,
    created_at timestamptz not null default now(),
    check (expires_at = created_at + interval '10 minutes'),
    check (consumed_at is null or consumed_at < expires_at)
);

alter table public.users enable row level security;
alter table public.user_profiles enable row level security;
alter table public.auth_invitations enable row level security;
alter table public.app_auth_bindings enable row level security;
alter table public.app_sessions enable row level security;
alter table public.app_auth_challenges enable row level security;

revoke all on public.users, public.user_profiles, public.auth_invitations,
    public.app_auth_bindings, public.app_sessions, public.app_auth_challenges
    from public, anon, authenticated, service_role;

grant select on public.users, public.user_profiles, public.auth_invitations,
    public.app_auth_bindings, public.app_sessions, public.app_auth_challenges to service_role;
grant insert (id, username, display_name, admitted_at, notice_version, notice_accepted_at),
    update (notice_version, notice_accepted_at, updated_at) on public.users to service_role;
grant insert (user_id) on public.user_profiles to service_role;
grant update (claim_until, consumed_at, consumed_by) on public.auth_invitations to service_role;
grant insert (user_id, provider, provider_subject, provenance, invitation_id)
    on public.app_auth_bindings to service_role;
grant insert (session_id, user_id, provider, provider_subject, created_at, expires_at),
    update (revoked_at) on public.app_sessions to service_role;
grant insert (nonce_hash), update (consumed_at) on public.app_auth_challenges to service_role;

commit;
