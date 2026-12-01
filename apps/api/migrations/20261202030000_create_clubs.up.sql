CREATE TABLE clubs (
    id          BIGSERIAL PRIMARY KEY,
    public_id   VARCHAR(26)  NOT NULL UNIQUE,
    name        VARCHAR(200) NOT NULL,
    description TEXT,
    emoji       VARCHAR(16)  NOT NULL,
    owner_id    BIGINT       NOT NULL REFERENCES users (id),
    -- The club counts from this calendar day in the server timezone (US-3.1 AC6).
    start_date  DATE         NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- One row per join. Leaving/removal sets left_at; joining again adds a new row,
-- so a returning member's streak starts over (PRD A6).
CREATE TABLE club_members (
    id        BIGSERIAL PRIMARY KEY,
    club_id   BIGINT      NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
    user_id   BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role      VARCHAR(10) NOT NULL CHECK (role IN ('owner', 'member')),
    joined_at TIMESTAMPTZ NOT NULL,
    left_at   TIMESTAMPTZ
);
CREATE UNIQUE INDEX club_members_active_uniq ON club_members (club_id, user_id) WHERE left_at IS NULL;
CREATE INDEX club_members_user_active_idx ON club_members (user_id) WHERE left_at IS NULL;

-- Goal history. The goal in force on a day is the latest row with
-- effective_from <= that day; a row in the future is the pending goal (US-3.2).
CREATE TABLE club_goals (
    id             BIGSERIAL PRIMARY KEY,
    club_id        BIGINT      NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
    goal_type      VARCHAR(10) NOT NULL CHECK (goal_type IN ('daily', 'weekly', 'monthly')),
    target         SMALLINT    NOT NULL,
    effective_from DATE        NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (goal_type = 'daily'   AND target = 1) OR
        (goal_type = 'weekly'  AND target BETWEEN 1 AND 7) OR
        (goal_type = 'monthly' AND target BETWEEN 1 AND 28)
    ),
    UNIQUE (club_id, effective_from)
);
