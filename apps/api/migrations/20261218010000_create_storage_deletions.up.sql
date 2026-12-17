-- Outbox of storage objects to delete (task 032, E21). A row is written in the
-- same transaction that drops the last reference to the object (files row,
-- check-in, club, avatar), and a worker deletes the object later and retries
-- until it succeeds, so a restart or a storage outage leaves no orphan.
CREATE TABLE storage_deletions (
    id              BIGSERIAL PRIMARY KEY,
    storage_key     TEXT        NOT NULL UNIQUE,
    reason          VARCHAR(20) NOT NULL CHECK (reason IN
        ('club_deleted', 'checkin_cancelled', 'avatar_replaced', 'unused_upload', 'orphan_object')),
    attempts        INTEGER     NOT NULL DEFAULT 0,
    last_error      TEXT,
    created_at      TIMESTAMPTZ NOT NULL,
    next_attempt_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX storage_deletions_next_attempt_at_idx ON storage_deletions (next_attempt_at);
