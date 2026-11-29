BEGIN;

DROP INDEX IF EXISTS ledger_att_ledger_idx;
DROP TABLE IF EXISTS ledger_attachments CASCADE;

COMMIT;
