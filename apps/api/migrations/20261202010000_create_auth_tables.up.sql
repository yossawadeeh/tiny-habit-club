CREATE TABLE users (
    id                  BIGSERIAL PRIMARY KEY,
    public_id           VARCHAR(26) NOT NULL UNIQUE,
    email               CITEXT      NOT NULL UNIQUE,
    password_hash       TEXT        NOT NULL,
    display_name        VARCHAR(120) NOT NULL,
    avatar_key          TEXT,
    password_changed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One row per signed-in device. The refresh token is stored only as a hash.
CREATE TABLE sessions (
    id                 BIGSERIAL PRIMARY KEY,
    public_id          VARCHAR(26) NOT NULL UNIQUE,
    user_id            BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    refresh_token_hash CHAR(64)    NOT NULL UNIQUE,
    user_agent         TEXT        NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at         TIMESTAMPTZ
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id) WHERE revoked_at IS NULL;

-- Failed logins per email (US-1.2 AC2, BR-L). Cleared on successful login.
CREATE TABLE login_failures (
    id        BIGSERIAL PRIMARY KEY,
    email     CITEXT      NOT NULL,
    failed_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX login_failures_email_failed_at_idx ON login_failures (email, failed_at);

CREATE TABLE login_locks (
    email        CITEXT PRIMARY KEY,
    locked_until TIMESTAMPTZ NOT NULL
);
