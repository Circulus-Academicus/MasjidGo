BEGIN;

CREATE TABLE IF NOT EXISTS infaq_subscriptions (
  id             uuid PRIMARY KEY,
  user_id        uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  mosque_id      uuid        NOT NULL REFERENCES mosques(id) ON DELETE CASCADE,
  amount         bigint      NOT NULL,
  frequency      varchar(20) NOT NULL DEFAULT 'monthly',
  next_charge_at timestamptz NOT NULL,
  status         varchar(20) NOT NULL DEFAULT 'active',
  created_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT infaq_sub_amount_chk CHECK (amount >= 10000),
  CONSTRAINT infaq_sub_freq_chk   CHECK (frequency IN ('weekly','monthly')),
  CONSTRAINT infaq_sub_status_chk CHECK (status IN ('active','paused','canceled'))
);
CREATE INDEX IF NOT EXISTS infaq_sub_due_idx ON infaq_subscriptions (next_charge_at) WHERE status = 'active';

COMMIT;
