-- Reactions to check-ins (task 023, F8, BR-R). One row per member per
-- check-in: the unique key is what keeps it at one when the same member
-- reacts twice at once (two tabs, a double tap). Cancelling the check-in, or
-- deleting the club, deletes its reactions with it (E10).
CREATE TABLE reactions (
    id          BIGSERIAL PRIMARY KEY,
    check_in_id BIGINT      NOT NULL REFERENCES check_ins (id) ON DELETE CASCADE,
    user_id     BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- 🔥 👏 💪 ❤️ 🎉 (the heart with its emoji selector U+FE0F)
    emoji       VARCHAR(16) NOT NULL CHECK (emoji IN (
        E'\U0001F525', E'\U0001F44F', E'\U0001F4AA', E'❤️', E'\U0001F389')),
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    CONSTRAINT reactions_check_in_user_uniq UNIQUE (check_in_id, user_id)
);

-- Deleting a user finds their reactions without a scan (the unique key above
-- starts with check_in_id).
CREATE INDEX reactions_user_id_idx ON reactions (user_id);

-- A reaction's feed item (US-9.1 AC1): "X กด 🔥 ให้ Check-in ของ Y". It points
-- at the reaction, so the emoji it shows is always the reaction's current one
-- (changing it edits the item) and removing the reaction removes the item.
-- check_in_id is the check-in reacted to, so cancelling it removes the item too.
ALTER TABLE activities ADD COLUMN reaction_id BIGINT REFERENCES reactions (id) ON DELETE CASCADE;
CREATE UNIQUE INDEX activities_reaction_uniq ON activities (reaction_id) WHERE reaction_id IS NOT NULL;
ALTER TABLE activities ADD CONSTRAINT activities_reaction_refs
    CHECK (type <> 'reaction' OR (reaction_id IS NOT NULL AND check_in_id IS NOT NULL));
