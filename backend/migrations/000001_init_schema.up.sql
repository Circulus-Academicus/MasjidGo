-- MasjidGo: migrasi awal (PostgreSQL 14+)
-- Catatan: PK uuid dibangkitkan aplikasi (UUIDv7). Di PostgreSQL 18+ boleh ditambah DEFAULT uuidv7().
BEGIN;

CREATE EXTENSION IF NOT EXISTS cube;
CREATE EXTENSION IF NOT EXISTS earthdistance;

-- ========== IDENTITAS & MASJID ==========
CREATE TABLE users (
  id            uuid PRIMARY KEY,
  phone         varchar(20)  NOT NULL UNIQUE,
  email         varchar(255),
  name          varchar(150) NOT NULL,
  password_hash varchar(255),
  system_role   varchar(20)  NOT NULL DEFAULT 'jamaah',
  last_lat      double precision,
  last_lng      double precision,
  created_at    timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT users_system_role_chk CHECK (system_role IN ('jamaah','admin','system')),
  CONSTRAINT users_last_lat_chk    CHECK (last_lat IS NULL OR last_lat BETWEEN -90 AND 90),
  CONSTRAINT users_last_lng_chk    CHECK (last_lng IS NULL OR last_lng BETWEEN -180 AND 180),
  -- Nomor HP format E.164 (+628...). Akun sistem seed memakai phone 'system' dan dikecualikan.
  CONSTRAINT users_phone_chk       CHECK (system_role = 'system' OR phone ~ '^\+[1-9][0-9]{7,14}$')
);

CREATE TABLE mosques (
  id         uuid PRIMARY KEY,
  name       varchar(150) NOT NULL,
  slug       varchar(150) NOT NULL UNIQUE,
  address    text NOT NULL,
  lat        double precision NOT NULL,
  lng        double precision NOT NULL,
  status     varchar(20) NOT NULL DEFAULT 'pending',
  qris_ref   varchar(100),
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT mosques_status_chk CHECK (status IN ('pending','verified','suspended')),
  CONSTRAINT mosques_lat_chk CHECK (lat BETWEEN -90 AND 90),
  CONSTRAINT mosques_lng_chk CHECK (lng BETWEEN -180 AND 180)
);
CREATE INDEX mosques_geo_gist ON mosques USING gist (ll_to_earth(lat, lng));

CREATE TABLE mosque_members (
  id          uuid PRIMARY KEY,
  mosque_id   uuid NOT NULL REFERENCES mosques(id),
  user_id     uuid NOT NULL REFERENCES users(id),
  member_role varchar(30) NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT mosque_members_role_chk CHECK (member_role IN ('owner','treasurer','committee')),
  CONSTRAINT mosque_members_uq UNIQUE (mosque_id, user_id)
);
CREATE INDEX mosque_members_user_idx ON mosque_members (user_id);

-- Relasi 1:1 dengan mosques (UNIQUE). Pengajuan ulang memperbarui baris yang sama.
CREATE TABLE mosque_verifications (
  id              uuid PRIMARY KEY,
  mosque_id       uuid NOT NULL UNIQUE REFERENCES mosques(id),
  sk_document_url text NOT NULL,                        -- path relatif di penyimpanan privat, bukan URL penuh
  dmi_number      varchar(100),
  status          varchar(20) NOT NULL DEFAULT 'submitted',
  reviewed_by     uuid REFERENCES users(id),
  review_note     text,
  reviewed_at     timestamptz,
  CONSTRAINT mosque_verif_status_chk CHECK (status IN ('submitted','approved','rejected')),
  CONSTRAINT mosque_verif_review_chk CHECK (
    (status = 'submitted' AND reviewed_at IS NULL)
    OR (status IN ('approved','rejected') AND reviewed_by IS NOT NULL AND reviewed_at IS NOT NULL)
  ),
  CONSTRAINT mosque_verif_reject_note_chk CHECK (status <> 'rejected' OR review_note IS NOT NULL),
  CONSTRAINT mosque_verif_path_chk CHECK (sk_document_url !~ '^([a-zA-Z][a-zA-Z0-9+.-]*:|/)' AND sk_document_url !~ '\.\.')
);

-- ========== LANGGANAN ==========
CREATE TABLE plans (
  id            uuid PRIMARY KEY,
  code          varchar(50) NOT NULL UNIQUE,
  price_monthly bigint NOT NULL,
  limits        jsonb  NOT NULL DEFAULT '{}'::jsonb,
  CONSTRAINT plans_price_chk CHECK (price_monthly >= 0)
);

CREATE TABLE subscriptions (
  id              uuid PRIMARY KEY,
  mosque_id       uuid NOT NULL REFERENCES mosques(id),
  plan_id         uuid NOT NULL REFERENCES plans(id),
  status          varchar(20) NOT NULL,
  period_end      timestamptz NOT NULL,
  recurring_token varchar(255),
  CONSTRAINT subscriptions_status_chk CHECK (status IN ('active','past_due','canceled'))
);
-- Hanya satu langganan berjalan per masjid
CREATE UNIQUE INDEX subscriptions_one_live_uq ON subscriptions (mosque_id) WHERE status IN ('active','past_due');

-- ========== PETUGAS SHOLAT ==========
CREATE TABLE duty_rosters (
  id        uuid PRIMARY KEY,
  mosque_id uuid NOT NULL REFERENCES mosques(id),
  user_id   uuid NOT NULL REFERENCES users(id),
  duty      varchar(30) NOT NULL,
  prayer    varchar(30) NOT NULL,
  duty_date date NOT NULL,
  status    varchar(20) NOT NULL DEFAULT 'scheduled',
  CONSTRAINT duty_rosters_duty_chk   CHECK (duty IN ('imam','khotib','muazin')),
  CONSTRAINT duty_rosters_prayer_chk CHECK (prayer IN ('subuh','dzuhur','ashar','maghrib','isya','jumat')),
  CONSTRAINT duty_rosters_status_chk CHECK (status IN ('scheduled','confirmed','swapped')),
  CONSTRAINT duty_rosters_uq UNIQUE (mosque_id, duty, prayer, duty_date, user_id)
);
CREATE INDEX duty_rosters_date_idx ON duty_rosters (mosque_id, duty_date);

CREATE TABLE duty_swaps (
  id         uuid PRIMARY KEY,
  roster_id  uuid NOT NULL REFERENCES duty_rosters(id),
  to_user_id uuid NOT NULL REFERENCES users(id),
  status     varchar(20) NOT NULL DEFAULT 'pending',
  CONSTRAINT duty_swaps_status_chk CHECK (status IN ('pending','approved','rejected'))
);
-- Satu pengajuan tukar yang masih menunggu per jadwal
CREATE UNIQUE INDEX duty_swaps_one_pending_uq ON duty_swaps (roster_id) WHERE status = 'pending';

-- ========== EVENT ==========
CREATE TABLE events (
  id                uuid PRIMARY KEY,
  mosque_id         uuid NOT NULL REFERENCES mosques(id),
  title             varchar(200) NOT NULL,
  speaker           varchar(150) NOT NULL,
  starts_at         timestamptz NOT NULL,
  quota             integer NOT NULL,
  status            varchar(20) NOT NULL DEFAULT 'draft',
  moderation_status varchar(20) NOT NULL DEFAULT 'ok',
  CONSTRAINT events_quota_chk  CHECK (quota >= 0),
  CONSTRAINT events_status_chk CHECK (status IN ('draft','published','closed')),
  CONSTRAINT events_moderation_chk CHECK (moderation_status IN ('ok','flagged','removed'))
);
CREATE INDEX events_mosque_start_idx ON events (mosque_id, starts_at);

CREATE TABLE event_registrations (
  id            uuid PRIMARY KEY,
  event_id      uuid NOT NULL REFERENCES events(id),
  user_id       uuid NOT NULL REFERENCES users(id),
  ticket_secret varchar(64) NOT NULL,
  status        varchar(20) NOT NULL DEFAULT 'registered',
  checked_in_at timestamptz,
  CONSTRAINT event_reg_status_chk CHECK (status IN ('registered','checked_in','canceled')),
  CONSTRAINT event_reg_checkin_chk CHECK ((status = 'checked_in') = (checked_in_at IS NOT NULL)),
  CONSTRAINT event_reg_uq UNIQUE (event_id, user_id)
);
CREATE INDEX event_reg_user_idx ON event_registrations (user_id);

-- ========== VOUCHER ==========
CREATE TABLE partners (
  id     uuid PRIMARY KEY,
  name   varchar(150) NOT NULL,
  type   varchar(50)  NOT NULL,
  status varchar(20)  NOT NULL DEFAULT 'active',
  CONSTRAINT partners_type_chk   CHECK (type IN ('katering','sponsor')),
  CONSTRAINT partners_status_chk CHECK (status IN ('active','inactive'))
);

-- Relasi 1:1 dengan events (UNIQUE)
CREATE TABLE voucher_campaigns (
  id             uuid PRIMARY KEY,
  event_id       uuid NOT NULL UNIQUE REFERENCES events(id),
  partner_id     uuid NOT NULL REFERENCES partners(id),
  quota_total    integer NOT NULL,
  quota_claimed  integer NOT NULL DEFAULT 0,
  claim_opens_at timestamptz NOT NULL,
  status         varchar(20) NOT NULL DEFAULT 'scheduled',
  CONSTRAINT voucher_camp_quota_chk  CHECK (quota_total > 0 AND quota_claimed BETWEEN 0 AND quota_total),
  CONSTRAINT voucher_camp_status_chk CHECK (status IN ('scheduled','open','closed'))
);

CREATE TABLE voucher_claims (
  id             uuid PRIMARY KEY,
  campaign_id    uuid NOT NULL REFERENCES voucher_campaigns(id),
  user_id        uuid NOT NULL REFERENCES users(id),
  voucher_secret varchar(64) NOT NULL,
  status         varchar(20) NOT NULL DEFAULT 'claimed',
  redeemed_by    uuid REFERENCES users(id),
  redeemed_at    timestamptz,
  CONSTRAINT voucher_claims_status_chk CHECK (status IN ('claimed','redeemed','expired')),
  CONSTRAINT voucher_claims_redeem_chk CHECK (
    (status = 'redeemed' AND redeemed_by IS NOT NULL AND redeemed_at IS NOT NULL)
    OR (status <> 'redeemed' AND redeemed_by IS NULL AND redeemed_at IS NULL)
  ),
  CONSTRAINT voucher_claims_uq UNIQUE (campaign_id, user_id)
);
CREATE INDEX voucher_claims_status_idx ON voucher_claims (campaign_id, status);

-- ========== DONASI & PEMBAYARAN ==========
CREATE TABLE donation_campaigns (
  id               uuid PRIMARY KEY,
  mosque_id        uuid NOT NULL REFERENCES mosques(id),
  title            varchar(200) NOT NULL,
  target_amount    bigint NOT NULL,
  collected_amount bigint NOT NULL DEFAULT 0,
  status           varchar(20) NOT NULL DEFAULT 'active',
  CONSTRAINT donation_camp_amount_chk CHECK (target_amount > 0 AND collected_amount >= 0),
  CONSTRAINT donation_camp_status_chk CHECK (status IN ('active','completed','closed'))
);
CREATE INDEX donation_camp_mosque_idx ON donation_campaigns (mosque_id, status);

CREATE TABLE donations (
  id              uuid PRIMARY KEY,
  campaign_id     uuid NOT NULL REFERENCES donation_campaigns(id),
  user_id         uuid REFERENCES users(id),           -- NULL = donatur anonim
  amount          bigint NOT NULL,
  channel         varchar(50) NOT NULL,
  status          varchar(20) NOT NULL DEFAULT 'pending',
  idempotency_key varchar(100) NOT NULL UNIQUE,
  created_at      timestamptz NOT NULL DEFAULT now(),   -- urutan kronologis untuk status pending, failed, expired
  paid_at         timestamptz,
  CONSTRAINT donations_amount_chk  CHECK (amount > 0),
  CONSTRAINT donations_channel_chk CHECK (channel IN ('qris','ewallet')),
  CONSTRAINT donations_status_chk  CHECK (status IN ('pending','paid','failed','expired')),
  CONSTRAINT donations_paid_chk    CHECK ((status = 'paid') = (paid_at IS NOT NULL))
);
CREATE INDEX donations_campaign_idx ON donations (campaign_id, status);
CREATE INDEX donations_user_created_idx ON donations (user_id, created_at DESC) WHERE user_id IS NOT NULL;

-- Relasi 1:1 dengan donations (UNIQUE)
CREATE TABLE payment_transactions (
  id                uuid PRIMARY KEY,
  donation_id       uuid NOT NULL UNIQUE REFERENCES donations(id),
  gateway_provider  varchar(50)  NOT NULL,              -- midtrans, xendit, mock; diisi eksplisit oleh aplikasi
  gateway_ref       varchar(150) NOT NULL,
  gross_amount      bigint NOT NULL,
  fee_amount        bigint NOT NULL,
  net_amount        bigint NOT NULL,
  settlement_status varchar(30) NOT NULL DEFAULT 'pending',
  CONSTRAINT pay_tx_amount_chk CHECK (gross_amount > 0 AND fee_amount >= 0 AND net_amount = gross_amount - fee_amount),
  CONSTRAINT pay_tx_settle_chk CHECK (settlement_status IN ('pending','settled','failed')),
  CONSTRAINT pay_tx_gateway_uq UNIQUE (gateway_provider, gateway_ref)
);

CREATE TABLE webhook_events (
  id             uuid PRIMARY KEY,
  provider       varchar(50)  NOT NULL,
  event_id       varchar(150) NOT NULL,
  payload_hash   varchar(64)  NOT NULL,                 -- SHA-256 dari body mentah (byte asli)
  payload        jsonb NOT NULL,                        -- isi webhook untuk replay dan debugging
  process_status varchar(20)  NOT NULL DEFAULT 'received',
  received_at    timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT webhook_events_status_chk CHECK (process_status IN ('received','processed','failed')),
  CONSTRAINT webhook_events_uq UNIQUE (provider, event_id)
);
CREATE INDEX webhook_events_status_idx ON webhook_events (process_status, received_at);

CREATE TABLE infaq_subscriptions (
  id               uuid PRIMARY KEY,
  user_id          uuid NOT NULL REFERENCES users(id),
  mosque_id        uuid NOT NULL REFERENCES mosques(id),
  amount           bigint NOT NULL,
  status           varchar(20) NOT NULL DEFAULT 'active',
  next_charge_date date NOT NULL,
  CONSTRAINT infaq_amount_chk CHECK (amount > 0),
  CONSTRAINT infaq_status_chk CHECK (status IN ('active','paused','canceled'))
);
CREATE INDEX infaq_due_idx ON infaq_subscriptions (next_charge_date) WHERE status = 'active';

-- ========== BUKU KAS (APPEND-ONLY) ==========
CREATE TABLE ledger_entries (
  id          uuid PRIMARY KEY,
  mosque_id   uuid NOT NULL REFERENCES mosques(id),
  direction   varchar(10) NOT NULL,
  source      varchar(30) NOT NULL,
  amount      bigint NOT NULL,
  donation_id uuid REFERENCES donations(id),
  reverses_id uuid REFERENCES ledger_entries(id),
  created_by  uuid NOT NULL REFERENCES users(id),       -- worker memakai system user seed
  entry_date  date NOT NULL,
  note        text NOT NULL,
  CONSTRAINT ledger_direction_chk CHECK (direction IN ('in','out')),
  CONSTRAINT ledger_source_chk    CHECK (source IN ('tromol','donation','expense','reversal')),
  CONSTRAINT ledger_amount_chk    CHECK (amount > 0),
  CONSTRAINT ledger_donation_chk  CHECK ((source = 'donation') = (donation_id IS NOT NULL)),
  CONSTRAINT ledger_reversal_chk  CHECK ((source = 'reversal') = (reverses_id IS NOT NULL)),
  CONSTRAINT ledger_dir_source_chk CHECK (
    (source IN ('tromol','donation') AND direction = 'in')
    OR (source = 'expense' AND direction = 'out')
    OR source = 'reversal'
  )
);
CREATE INDEX ledger_mosque_date_idx ON ledger_entries (mosque_id, entry_date);
CREATE UNIQUE INDEX ledger_donation_uq ON ledger_entries (donation_id) WHERE donation_id IS NOT NULL;
CREATE UNIQUE INDEX ledger_reverses_uq ON ledger_entries (reverses_id) WHERE reverses_id IS NOT NULL;

CREATE FUNCTION ledger_block_mutation() RETURNS trigger AS $$
BEGIN
  RAISE EXCEPTION 'ledger_entries bersifat append-only: gunakan entri reversal';
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER ledger_entries_append_only
  BEFORE UPDATE OR DELETE ON ledger_entries
  FOR EACH ROW EXECUTE FUNCTION ledger_block_mutation();

CREATE TABLE ledger_attachments (
  id        uuid PRIMARY KEY,
  ledger_id uuid NOT NULL REFERENCES ledger_entries(id),
  file_url  text NOT NULL,                              -- path relatif di penyimpanan, bukan URL penuh
  kind      varchar(30) NOT NULL,
  CONSTRAINT ledger_attach_kind_chk CHECK (kind IN ('nota','foto')),
  CONSTRAINT ledger_attach_path_chk CHECK (file_url !~ '^([a-zA-Z][a-zA-Z0-9+.-]*:|/)' AND file_url !~ '\.\.')
);
CREATE INDEX ledger_attach_idx ON ledger_attachments (ledger_id);

-- ========== PENDUKUNG ==========
CREATE TABLE notifications (
  id           uuid PRIMARY KEY,
  user_id      uuid NOT NULL REFERENCES users(id),
  channel      varchar(20)  NOT NULL DEFAULT 'in_app',
  template     varchar(100) NOT NULL,
  status       varchar(20)  NOT NULL DEFAULT 'queued',
  scheduled_at timestamptz  NOT NULL DEFAULT now(),
  payload      jsonb        NOT NULL DEFAULT '{}'::jsonb,   -- data untuk menyusun teks dari template
  read_at      timestamptz,                                  -- NULL = belum dibaca
  CONSTRAINT notifications_channel_chk CHECK (channel IN ('in_app')),
  CONSTRAINT notifications_status_chk  CHECK (status IN ('queued','sent','failed'))
);
CREATE INDEX notifications_queue_idx ON notifications (status, scheduled_at);
CREATE INDEX notifications_user_idx ON notifications (user_id);
CREATE INDEX notifications_unread_idx ON notifications (user_id, scheduled_at DESC) WHERE read_at IS NULL AND status = 'sent';

CREATE TABLE audit_logs (
  id         uuid PRIMARY KEY,
  actor_id   uuid NOT NULL REFERENCES users(id),        -- aksi otomatis memakai system user seed
  action     varchar(100) NOT NULL,
  entity     varchar(50)  NOT NULL,
  entity_id  uuid NOT NULL,
  diff       jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_entity_idx ON audit_logs (entity, entity_id);
CREATE INDEX audit_logs_actor_idx ON audit_logs (actor_id, created_at);

-- ========== SEED: SYSTEM USER UNTUK WORKER DAN CRON ==========
-- ID tetap agar bisa dirujuk sebagai konstanta di kode Go.
-- Akun ini tanpa password dan system_role = 'system', sehingga /auth/* harus menolak login-nya.
INSERT INTO users (id, phone, name, system_role)
VALUES ('00000000-0000-7000-8000-000000000001', 'system', 'MasjidGo System', 'system')
ON CONFLICT (id) DO NOTHING;

-- ========== SEED: PLANS (FREE & PRO) ==========
INSERT INTO plans (id, code, price_monthly, limits)
VALUES
  ('00000000-0000-7000-8000-000000000010', 'free', 0, '{"committee_limit": 1, "voucher_quota_limit": 50, "psak_report": false}'::jsonb),
  ('00000000-0000-7000-8000-000000000011', 'pro', 99000, '{"committee_limit": 100, "voucher_quota_limit": 10000, "psak_report": true}'::jsonb)
ON CONFLICT (code) DO NOTHING;

COMMIT;
