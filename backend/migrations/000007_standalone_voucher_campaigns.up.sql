BEGIN;

-- 1. Tambah mosque_id pada voucher_campaigns
ALTER TABLE voucher_campaigns
  ADD COLUMN IF NOT EXISTS mosque_id uuid REFERENCES mosques(id);

-- Backfill mosque_id dari events jika ada relasi
UPDATE voucher_campaigns vc
SET mosque_id = e.mosque_id
FROM events e
WHERE vc.event_id = e.id AND vc.mosque_id IS NULL;

-- 2. Tambah title program Jumat Berkah
ALTER TABLE voucher_campaigns
  ADD COLUMN IF NOT EXISTS title varchar(200) NOT NULL DEFAULT 'Kupon Konsumsi Jumat Berkah';

-- 3. Jadikan event_id nullable
ALTER TABLE voucher_campaigns
  ALTER COLUMN event_id DROP NOT NULL;

-- 4. Hapus unique constraint kaku pada event_id agar mendukung multiple / null
ALTER TABLE voucher_campaigns
  DROP CONSTRAINT IF EXISTS voucher_campaigns_event_id_key;

-- 5. Tambah index
CREATE INDEX IF NOT EXISTS voucher_campaigns_mosque_idx ON voucher_campaigns (mosque_id);

COMMIT;
