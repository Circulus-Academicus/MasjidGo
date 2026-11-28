BEGIN;

ALTER TABLE voucher_campaigns
  DROP COLUMN IF EXISTS title;

ALTER TABLE voucher_campaigns
  DROP COLUMN IF EXISTS mosque_id;

ALTER TABLE voucher_campaigns
  ALTER COLUMN event_id SET NOT NULL;

ALTER TABLE voucher_campaigns
  ADD CONSTRAINT voucher_campaigns_event_id_key UNIQUE (event_id);

COMMIT;
