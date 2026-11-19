BEGIN;

CREATE TABLE IF NOT EXISTS plans (
  id              uuid PRIMARY KEY,
  code            varchar(50)  NOT NULL UNIQUE,
  name            varchar(100) NOT NULL,
  price_idr       bigint       NOT NULL,
  billing_period  varchar(20)  NOT NULL DEFAULT 'monthly',
  features        jsonb        NOT NULL DEFAULT '{}'::jsonb,
  is_active       boolean      NOT NULL DEFAULT true,
  created_at      timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT plans_price_chk CHECK (price_idr >= 0),
  CONSTRAINT plans_billing_period_chk CHECK (billing_period IN ('monthly','yearly','lifetime'))
);

CREATE TABLE IF NOT EXISTS subscriptions (
  id                   uuid PRIMARY KEY,
  mosque_id            uuid        NOT NULL REFERENCES mosques(id) ON DELETE CASCADE,
  plan_id              uuid        NOT NULL REFERENCES plans(id),
  status               varchar(20) NOT NULL DEFAULT 'active',
  current_period_start timestamptz NOT NULL,
  current_period_end   timestamptz NOT NULL,
  canceled_at          timestamptz,
  created_at           timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT subs_status_chk CHECK (status IN ('active','past_due','canceled','expired')),
  CONSTRAINT subs_period_chk CHECK (current_period_end > current_period_start)
);
CREATE UNIQUE INDEX IF NOT EXISTS subscriptions_one_live_uq ON subscriptions (mosque_id) WHERE status IN ('active','past_due');

COMMIT;
