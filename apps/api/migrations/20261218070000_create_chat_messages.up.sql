-- The club's chat room (task 040, F10, US-10.1). seq orders a club's messages
-- in the order the server received them (AC5): it counts per club from
-- clubs.chat_seq, bumped under the club row's lock in the same transaction as
-- the insert, so seq order is commit order and a client resuming after its
-- last seq never misses a message that commits later (RT-W6, E8).
-- client_msg_id is made by the sender's client (RT-W3): sending the same one
-- again gets the first message back instead of a second one (E9).
-- Messages stay when their sender leaves (US-10.1 AC11, US-5.1 AC4) and go
-- with the club.
ALTER TABLE clubs ADD COLUMN chat_seq BIGINT NOT NULL DEFAULT 0;

CREATE TABLE chat_messages (
    id            BIGSERIAL PRIMARY KEY,
    club_id       BIGINT      NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
    seq           BIGINT      NOT NULL,
    user_id       BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    client_msg_id VARCHAR(64) NOT NULL,
    -- 1–1,000 characters (graphemes) after trimming, checked by the API.
    body          TEXT        NOT NULL CHECK (body <> ''),
    created_at    TIMESTAMPTZ NOT NULL,
    CONSTRAINT chat_messages_club_seq_uniq UNIQUE (club_id, seq),
    CONSTRAINT chat_messages_client_msg_uniq UNIQUE (club_id, user_id, client_msg_id)
);

-- Deleting a user finds their messages without a scan.
CREATE INDEX chat_messages_user_id_idx ON chat_messages (user_id);
