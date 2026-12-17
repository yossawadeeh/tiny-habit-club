-- The club's permanent activity feed (task 021, US-9.1). Separate from
-- club_stream_events (task 020), which is a short-lived replay log: an item
-- here can be deleted (a cancelled check-in leaves no trace, US-6.3 AC2) and
-- stays for as long as the club does. Rows are written in the same
-- transaction as the change, under the club row's lock, so within a club ids
-- grow in commit order: the feed pages by "id < before" and never skips or
-- repeats an item when new ones arrive while scrolling.
CREATE TABLE activities (
    id          BIGSERIAL PRIMARY KEY,
    club_id     BIGINT      NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
    actor_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type        VARCHAR(40) NOT NULL,
    -- A check-in item shows the check-in as it is now (message, photo).
    check_in_id BIGINT      REFERENCES check_ins (id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL,
    CHECK (type <> 'checkin' OR check_in_id IS NOT NULL)
);

CREATE INDEX activities_club_id_idx ON activities (club_id, id DESC);
-- One item per check-in (editing the message adds none, US-6.1 AC1.4).
CREATE UNIQUE INDEX activities_check_in_uniq ON activities (check_in_id) WHERE type = 'checkin';
-- Cascade deletes of a check-in or a user find their items without a scan
-- (the unique index above covers check-in items only).
CREATE INDEX activities_check_in_id_idx ON activities (check_in_id);
CREATE INDEX activities_actor_id_idx ON activities (actor_id);

-- Check-ins made before this table existed get their item, oldest first.
INSERT INTO activities (club_id, actor_id, type, check_in_id, created_at)
SELECT club_id, user_id, 'checkin', id, created_at FROM check_ins ORDER BY created_at, id;
