BEGIN;

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS status varchar(20) NOT NULL DEFAULT 'active';

DO $$ BEGIN
  ALTER TABLE users ADD CONSTRAINT users_status_chk CHECK (status IN ('active','blocked'));
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

COMMIT;
