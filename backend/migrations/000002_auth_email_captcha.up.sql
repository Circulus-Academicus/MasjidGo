BEGIN;

UPDATE users
SET email = phone || '@placeholder.masjidgo.id'
WHERE system_role <> 'system' AND email IS NULL;

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS email_verified_at timestamptz;

DO $$ BEGIN
  ALTER TABLE users ADD CONSTRAINT users_email_uq UNIQUE (email);
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

DO $$ BEGIN
  ALTER TABLE users ADD CONSTRAINT users_auth_req_chk CHECK (
    system_role = 'system' OR (email IS NOT NULL AND password_hash IS NOT NULL)
  );
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

CREATE INDEX IF NOT EXISTS users_email_idx ON users (email) WHERE email IS NOT NULL;

COMMIT;
