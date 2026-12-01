-- Generic per-user rate limiting (BR-L): profile uploads, club creation, check-in uploads.
CREATE TABLE rate_limit_events (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    action     VARCHAR(40) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX rate_limit_events_lookup_idx ON rate_limit_events (user_id, action, created_at);
