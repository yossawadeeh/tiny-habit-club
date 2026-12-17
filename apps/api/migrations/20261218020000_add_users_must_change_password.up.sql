-- Set by the admin password reset (US-12.1): the user logged in with a
-- temporary password and must set a new one before using the app.
ALTER TABLE users ADD COLUMN must_change_password BOOLEAN NOT NULL DEFAULT false;
