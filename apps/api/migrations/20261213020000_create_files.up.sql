-- Uploaded images (ADR 0004). A file is uploaded first and then attached to a
-- check-in by check_ins.file_id; a file no check-in points at is unused
-- (e.g. the sheet was closed) and is left for a cleanup job.
CREATE TABLE files (
    id           BIGSERIAL PRIMARY KEY,
    public_id    VARCHAR(26) NOT NULL UNIQUE,
    owner_id     BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    purpose      VARCHAR(20) NOT NULL CHECK (purpose IN ('checkin')),
    storage_key  TEXT        NOT NULL UNIQUE,
    content_type VARCHAR(50) NOT NULL,
    size_bytes   INTEGER     NOT NULL,
    width        INTEGER     NOT NULL,
    height       INTEGER     NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL
);

-- One photo per check-in, and a file can belong to one check-in only.
ALTER TABLE check_ins ADD COLUMN file_id BIGINT UNIQUE REFERENCES files (id);
