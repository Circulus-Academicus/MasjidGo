BEGIN;

ALTER TABLE voucher_campaigns
  DROP CONSTRAINT IF EXISTS voucher_campaigns_partner_id_fkey;
ALTER TABLE voucher_campaigns
  DROP COLUMN IF EXISTS partner_id;
ALTER TABLE voucher_campaigns
  ADD COLUMN IF NOT EXISTS sponsor_name varchar(150);

DROP TABLE IF EXISTS partners CASCADE;
DROP TABLE IF EXISTS audit_logs CASCADE;

ALTER TABLE payment_transactions
  DROP CONSTRAINT IF EXISTS pay_tx_settle_chk;
ALTER TABLE payment_transactions
  DROP COLUMN IF EXISTS settlement_status;

COMMIT;
