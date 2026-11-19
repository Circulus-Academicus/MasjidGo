BEGIN;

CREATE TABLE IF NOT EXISTS ledger_attachments (
  id         uuid PRIMARY KEY,
  ledger_id  uuid        NOT NULL REFERENCES ledger_entries(id) ON DELETE CASCADE,
  file_url   text        NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ledger_att_ledger_idx ON ledger_attachments (ledger_id);

COMMIT;
