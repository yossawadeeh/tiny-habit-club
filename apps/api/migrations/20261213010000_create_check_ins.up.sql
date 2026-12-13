-- One check-in per member, club and day (BR-C1). check_date is the calendar
-- day in the server timezone (BR-T). A cancelled check-in is deleted outright
-- (US-6.3 AC2), so a new one can be made the same day.
CREATE TABLE check_ins (
    id           BIGSERIAL PRIMARY KEY,
    public_id    VARCHAR(26) NOT NULL UNIQUE,
    club_id      BIGINT      NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
    user_id      BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    check_date   DATE        NOT NULL,
    -- ≤ 500 characters (US-6.1 AC1.1), counted as graphemes by the API.
    message      TEXT,
    is_backdated BOOLEAN     NOT NULL DEFAULT false,
    edited_at    TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL,
    UNIQUE (club_id, user_id, check_date)
);
CREATE INDEX check_ins_club_date_idx ON check_ins (club_id, check_date);
