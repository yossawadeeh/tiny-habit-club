-- One active invite link per club (US-4.1 AC1). Unguessable (AC4): the app
-- creates 128-bit tokens; existing rows get a random UUID (122 bits).
ALTER TABLE clubs
    ADD COLUMN invite_token VARCHAR(64) NOT NULL DEFAULT replace(gen_random_uuid()::text, '-', '');
ALTER TABLE clubs ADD CONSTRAINT clubs_invite_token_key UNIQUE (invite_token);
