-- Replay log of the club's SSE stream (task 020, RT-S3/RT-S4). A row is
-- written in the same transaction as the change it describes; seq counts per
-- club from clubs.event_seq, which is bumped under the club row's lock, so seq
-- order is commit order and a client resuming with Last-Event-ID never skips
-- an event that commits later. Short-lived: rows older than 24 hours are
-- deleted by the API (the permanent feed is task 021's activities table).
ALTER TABLE clubs ADD COLUMN event_seq BIGINT NOT NULL DEFAULT 0;

CREATE TABLE club_stream_events (
    id         BIGSERIAL PRIMARY KEY,
    club_id    BIGINT      NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
    seq        BIGINT      NOT NULL,
    type       VARCHAR(40) NOT NULL,
    payload    JSONB       NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (club_id, seq)
);

CREATE INDEX club_stream_events_created_at_idx ON club_stream_events (created_at);
