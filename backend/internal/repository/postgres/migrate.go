package postgres

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kelompok-k04/masjidgo-backend/migrations"
)

// AutoMigrate runs all pending migrations and guarantees schema compatibility on startup
func AutoMigrate(ctx context.Context, pool *pgxpool.Pool) error {
	// 1. Create schema_migrations table if not exists
	createTableQuery := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
	`
	if _, err := pool.Exec(ctx, createTableQuery); err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	// 2. Check if baseline tables already existed prior to migration tracking
	var tableExists bool
	_ = pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' AND table_name = 'users'
		);
	`).Scan(&tableExists)

	var migrationCount int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM schema_migrations;`).Scan(&migrationCount)

	// If baseline existed but migration tracker is empty, record legacy migrations
	if tableExists && migrationCount == 0 {
		legacyMigrations := []string{
			"000001_init_schema.up.sql",
			"000002_auth_email_captcha.up.sql",
			"000003_drop_subscriptions.up.sql",
			"000004_simplify_admin_and_donations.up.sql",
			"000005_drop_infaq_and_private_ledger.up.sql",
			"000006_excel_ledger_drop_attachments.up.sql",
		}
		for _, m := range legacyMigrations {
			_, _ = pool.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING;`, m)
		}
	}

	// 3. Scan and sort migration files
	entries, err := fs.ReadDir(migrations.MigrationFS, ".")
	if err != nil {
		return fmt.Errorf("failed to read migration directory: %w", err)
	}

	var upFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".up.sql") {
			upFiles = append(upFiles, entry.Name())
		}
	}
	sort.Strings(upFiles)

	// 4. Run unapplied migrations
	for _, file := range upFiles {
		var applied bool
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1);`, file).Scan(&applied)
		if err != nil {
			return fmt.Errorf("failed to check migration status for %s: %w", file, err)
		}

		if applied {
			continue
		}

		content, err := fs.ReadFile(migrations.MigrationFS, file)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file, err)
		}

		log.Printf("Executing database migration: %s", file)
		if _, err := pool.Exec(ctx, string(content)); err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", file, err)
		}

		if _, err := pool.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1);`, file); err != nil {
			return fmt.Errorf("failed to record migration %s: %w", file, err)
		}
		log.Printf("Successfully applied migration: %s", file)
	}

	// 5. Guaranteed idempotent schema guard for standalone voucher campaigns and mosque cover image
	guardQuery := `
		DO $$
		BEGIN
			IF EXISTS (
				SELECT FROM information_schema.tables 
				WHERE table_schema = 'public' AND table_name = 'voucher_campaigns'
			) THEN
				ALTER TABLE voucher_campaigns ALTER COLUMN event_id DROP NOT NULL;
				ALTER TABLE voucher_campaigns ADD COLUMN IF NOT EXISTS mosque_id uuid REFERENCES mosques(id);
				ALTER TABLE voucher_campaigns ADD COLUMN IF NOT EXISTS title varchar(200) NOT NULL DEFAULT 'Kupon Konsumsi Jumat Berkah';
				ALTER TABLE voucher_campaigns DROP CONSTRAINT IF EXISTS voucher_campaigns_event_id_key;
			END IF;

			IF EXISTS (
				SELECT FROM information_schema.tables 
				WHERE table_schema = 'public' AND table_name = 'mosques'
			) THEN
				ALTER TABLE mosques ADD COLUMN IF NOT EXISTS cover_image_url text;
			END IF;

			IF EXISTS (
				SELECT FROM information_schema.tables 
				WHERE table_schema = 'public' AND table_name = 'donation_campaigns'
			) THEN
				ALTER TABLE donation_campaigns ADD COLUMN IF NOT EXISTS cover_image_url text;
			END IF;
		END $$;
	`
	if _, err := pool.Exec(ctx, guardQuery); err != nil {
		return fmt.Errorf("failed to execute voucher_campaigns schema guard: %w", err)
	}

	return nil
}
