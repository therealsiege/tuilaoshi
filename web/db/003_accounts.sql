-- The verified email Apple last gave each user, so ALLOW_LIST entries
-- that are emails also cover the user's paired devices (lib/invite.ts).
-- Only an allow-listed email is kept; deleting the account removes it.
-- The same table as the content routes' 002_content.sql; safe to run again.
CREATE TABLE IF NOT EXISTS accounts (
  user_id     text PRIMARY KEY,
  email       text NOT NULL,
  updated_at  timestamptz NOT NULL
);
