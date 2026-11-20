BEGIN;

CREATE TABLE IF NOT EXISTS partners (
  id         uuid PRIMARY KEY,
  name       varchar(150) NOT NULL,
  api_key    varchar(128) NOT NULL UNIQUE,
  status     varchar(20)  NOT NULL DEFAULT 'active',
  created_at timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT partners_status_chk CHECK (status IN ('active','suspended'))
);

CREATE TABLE IF NOT EXISTS audit_logs (
  id          uuid PRIMARY KEY,
  actor_id    uuid,
  action      varchar(100) NOT NULL,
  entity_type varchar(50)  NOT NULL,
  entity_id   uuid,
  meta        jsonb,
  created_at  timestamptz  NOT NULL DEFAULT now()
);

ALTER TABLE voucher_campaigns
  ADD COLUMN IF NOT EXISTS partner_id uuid REFERENCES partners(id);
ALTER TABLE voucher_campaigns
  DROP COLUMN IF EXISTS sponsor_name;

ALTER TABLE payment_transactions
  ADD COLUMN IF NOT EXISTS settlement_status varchar(20) NOT NULL DEFAULT 'pending';
ALTER TABLE payment_transactions
  ADD CONSTRAINT pay_tx_settle_chk CHECK (settlement_status IN ('pending','settled','reverted'));

COMMIT;
