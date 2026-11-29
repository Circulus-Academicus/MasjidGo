package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

type LedgerRepository struct {
	pool *pgxpool.Pool
}

func NewLedgerRepository(pool *pgxpool.Pool) *LedgerRepository {
	return &LedgerRepository{pool: pool}
}

func (r *LedgerRepository) CreateEntry(ctx context.Context, entry *domain.LedgerEntry) error {
	query := `
		INSERT INTO ledger_entries (id, mosque_id, direction, source, amount, donation_id, reverses_id, created_by, entry_date, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.pool.Exec(ctx, query,
		entry.ID, entry.MosqueID, entry.Direction, entry.Source, entry.Amount,
		entry.DonationID, entry.ReversesID, entry.CreatedBy, entry.EntryDate, entry.Note)
	return err
}

func (r *LedgerRepository) CreateEntriesBatch(ctx context.Context, entries []domain.LedgerEntry) error {
	if len(entries) == 0 {
		return nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO ledger_entries (id, mosque_id, direction, source, amount, donation_id, reverses_id, created_by, entry_date, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	for _, entry := range entries {
		_, err := tx.Exec(ctx, query,
			entry.ID, entry.MosqueID, entry.Direction, entry.Source, entry.Amount,
			entry.DonationID, entry.ReversesID, entry.CreatedBy, entry.EntryDate, entry.Note)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *LedgerRepository) GetEntryByID(ctx context.Context, id uuid.UUID) (*domain.LedgerEntry, error) {
	query := `
		SELECT le.id, le.mosque_id, le.direction, le.source, le.amount, le.donation_id, le.reverses_id, le.created_by, le.entry_date::text, le.note,
		       u.id, u.name, u.phone
		FROM ledger_entries le
		JOIN users u ON u.id = le.created_by
		WHERE le.id = $1
	`
	var entry domain.LedgerEntry
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&entry.ID, &entry.MosqueID, &entry.Direction, &entry.Source, &entry.Amount,
		&entry.DonationID, &entry.ReversesID, &entry.CreatedBy, &entry.EntryDate, &entry.Note,
		&u.ID, &u.Name, &u.Phone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	entry.CreatedUser = &u

	return &entry, nil
}

func (r *LedgerRepository) ListEntries(ctx context.Context, filter domain.LedgerFilter) ([]domain.LedgerEntry, error) {
	var sb strings.Builder
	var args []interface{}
	idx := 1

	sb.WriteString(`
		SELECT le.id, le.mosque_id, le.direction, le.source, le.amount, le.donation_id, le.reverses_id, le.created_by, le.entry_date::text, le.note,
		       u.id, u.name, u.phone
		FROM ledger_entries le
		JOIN users u ON u.id = le.created_by
		WHERE le.mosque_id = $1
	`)
	args = append(args, filter.MosqueID)
	idx++

	if filter.StartDate != nil && *filter.StartDate != "" {
		sb.WriteString(fmt.Sprintf(" AND le.entry_date >= $%d::date", idx))
		args = append(args, *filter.StartDate)
		idx++
	}

	if filter.EndDate != nil && *filter.EndDate != "" {
		sb.WriteString(fmt.Sprintf(" AND le.entry_date <= $%d::date", idx))
		args = append(args, *filter.EndDate)
		idx++
	}

	sb.WriteString(" ORDER BY le.entry_date DESC, le.id DESC")

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	sb.WriteString(fmt.Sprintf(" LIMIT $%d OFFSET $%d", idx, idx+1))
	args = append(args, limit, filter.Offset)

	rows, err := r.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []domain.LedgerEntry
	for rows.Next() {
		var entry domain.LedgerEntry
		var u domain.User
		err := rows.Scan(
			&entry.ID, &entry.MosqueID, &entry.Direction, &entry.Source, &entry.Amount,
			&entry.DonationID, &entry.ReversesID, &entry.CreatedBy, &entry.EntryDate, &entry.Note,
			&u.ID, &u.Name, &u.Phone)
		if err != nil {
			return nil, err
		}
		entry.CreatedUser = &u
		entries = append(entries, entry)
	}

	return entries, nil
}

func (r *LedgerRepository) GetSummary(ctx context.Context, mosqueID uuid.UUID) (*domain.LedgerSummary, error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN direction = 'in' THEN amount ELSE 0 END), 0) as total_in,
			COALESCE(SUM(CASE WHEN direction = 'out' THEN amount ELSE 0 END), 0) as total_out
		FROM ledger_entries
		WHERE mosque_id = $1
	`
	var sum domain.LedgerSummary
	err := r.pool.QueryRow(ctx, query, mosqueID).Scan(&sum.TotalIn, &sum.TotalOut)
	if err != nil {
		return nil, err
	}
	sum.Balance = sum.TotalIn - sum.TotalOut
	return &sum, nil
}
