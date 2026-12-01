ALTER TABLE clubs DROP CONSTRAINT IF EXISTS clubs_invite_token_key;
ALTER TABLE clubs DROP COLUMN IF EXISTS invite_token;
