BEGIN;

DROP INDEX IF EXISTS infaq_sub_due_idx;
DROP TABLE IF EXISTS infaq_subscriptions CASCADE;

COMMIT;
