package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) Create(ctx context.Context, e *domain.Event) error {
	query := `
		INSERT INTO events (id, mosque_id, title, speaker, starts_at, quota, status, moderation_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.pool.Exec(ctx, query,
		e.ID, e.MosqueID, e.Title, e.Speaker, e.StartsAt, e.Quota, e.Status, e.ModerationStatus)
	return err
}

func (r *EventRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	query := `
		SELECT e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status,
		       m.id, m.name, m.slug, m.address, m.lat, m.lng, m.status, m.qris_ref, m.created_at,
		       (SELECT COUNT(*) FROM event_registrations er WHERE er.event_id = e.id AND er.status != 'canceled') as reg_count,
		       vc.id, vc.title, vc.sponsor_name, vc.quota_total, vc.quota_claimed, vc.claim_opens_at, vc.status
		FROM events e
		JOIN mosques m ON m.id = e.mosque_id
		LEFT JOIN voucher_campaigns vc ON vc.event_id = e.id
		WHERE e.id = $1
	`
	var e domain.Event
	var m domain.Mosque
	var regCount int64
	var vcID *uuid.UUID
	var vcTitle *string
	var vcSponsor *string
	var vcQuotaTotal *int
	var vcQuotaClaimed *int
	var vcClaimOpensAt *time.Time
	var vcStatus *string

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&e.ID, &e.MosqueID, &e.Title, &e.Speaker, &e.StartsAt, &e.Quota, &e.Status, &e.ModerationStatus,
		&m.ID, &m.Name, &m.Slug, &m.Address, &m.Lat, &m.Lng, &m.Status, &m.QrisRef, &m.CreatedAt,
		&regCount,
		&vcID, &vcTitle, &vcSponsor, &vcQuotaTotal, &vcQuotaClaimed, &vcClaimOpensAt, &vcStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	e.Mosque = &m
	e.RegisteredCount = int(regCount)
	if vcID != nil {
		title := "Kupon Konsumsi Jumat Berkah"
		if vcTitle != nil && *vcTitle != "" {
			title = *vcTitle
		}
		e.VoucherCampaign = &domain.VoucherCampaign{
			ID:           *vcID,
			MosqueID:     e.MosqueID,
			EventID:      &e.ID,
			Title:        title,
			SponsorName:  vcSponsor,
			QuotaTotal:   *vcQuotaTotal,
			QuotaClaimed: *vcQuotaClaimed,
			ClaimOpensAt: *vcClaimOpensAt,
			Status:       domain.CampaignStatus(*vcStatus),
		}
	}
	return &e, nil
}

func (r *EventRepository) Update(ctx context.Context, e *domain.Event) error {
	query := `
		UPDATE events
		SET title = COALESCE($1, title),
		    speaker = COALESCE($2, speaker),
		    starts_at = COALESCE($3, starts_at),
		    quota = COALESCE($4, quota),
		    status = COALESCE($5, status),
		    moderation_status = COALESCE($6, moderation_status)
		WHERE id = $7
	`
	_, err := r.pool.Exec(ctx, query,
		e.Title, e.Speaker, e.StartsAt, e.Quota, e.Status, e.ModerationStatus, e.ID)
	return err
}

func (r *EventRepository) UpdateModerationStatus(ctx context.Context, id uuid.UUID, status domain.ModerationStatus) error {
	query := `UPDATE events SET moderation_status = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status, id)
	return err
}

func (r *EventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `UPDATE voucher_campaigns SET event_id = NULL WHERE event_id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM event_registrations WHERE event_id = $1`, id); err != nil {
		return err
	}
	res, err := tx.Exec(ctx, `DELETE FROM events WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return tx.Commit(ctx)
}

func (r *EventRepository) List(ctx context.Context, filter domain.EventFilter) ([]domain.Event, *string, error) {
	var sb strings.Builder
	var args []interface{}
	idx := 1

	sb.WriteString(`
		SELECT e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status,
		       m.id, m.name, m.slug, m.address, m.lat, m.lng, m.status, m.qris_ref, m.created_at,
		       (SELECT COUNT(*) FROM event_registrations er WHERE er.event_id = e.id AND er.status != 'canceled') as reg_count,
		       vc.id, vc.title, vc.sponsor_name, vc.quota_total, vc.quota_claimed, vc.claim_opens_at, vc.status
		FROM events e
		JOIN mosques m ON m.id = e.mosque_id
		LEFT JOIN voucher_campaigns vc ON vc.event_id = e.id
		WHERE 1=1
	`)

	if filter.MosqueID != nil {
		sb.WriteString(fmt.Sprintf(" AND e.mosque_id = $%d", idx))
		args = append(args, *filter.MosqueID)
		idx++
	}

	if filter.Status != nil {
		sb.WriteString(fmt.Sprintf(" AND e.status = $%d", idx))
		args = append(args, *filter.Status)
		idx++
	}

	if filter.ModerationStatus != nil {
		sb.WriteString(fmt.Sprintf(" AND e.moderation_status = $%d", idx))
		args = append(args, *filter.ModerationStatus)
		idx++
	} else if !filter.IncludeRemoved {
		sb.WriteString(" AND e.moderation_status != 'removed'")
	}

	if filter.VerifiedMosqueOnly {
		sb.WriteString(" AND m.status = 'verified'")
	}

	if filter.Cursor != nil && *filter.Cursor != "" {
		curTime, err := time.Parse(time.RFC3339Nano, *filter.Cursor)
		if err == nil {
			sb.WriteString(fmt.Sprintf(" AND e.starts_at > $%d", idx))
			args = append(args, curTime)
			idx++
		}
	}

	sb.WriteString(" ORDER BY e.starts_at ASC")

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	sb.WriteString(fmt.Sprintf(" LIMIT $%d", idx))
	args = append(args, limit+1)

	rows, err := r.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event
		var m domain.Mosque
		var regCount int64
		var vcID *uuid.UUID
		var vcTitle *string
		var vcSponsor *string
		var vcQuotaTotal *int
		var vcQuotaClaimed *int
		var vcClaimOpensAt *time.Time
		var vcStatus *string

		err := rows.Scan(
			&e.ID, &e.MosqueID, &e.Title, &e.Speaker, &e.StartsAt, &e.Quota, &e.Status, &e.ModerationStatus,
			&m.ID, &m.Name, &m.Slug, &m.Address, &m.Lat, &m.Lng, &m.Status, &m.QrisRef, &m.CreatedAt,
			&regCount,
			&vcID, &vcTitle, &vcSponsor, &vcQuotaTotal, &vcQuotaClaimed, &vcClaimOpensAt, &vcStatus)
		if err != nil {
			return nil, nil, err
		}
		e.Mosque = &m
		e.RegisteredCount = int(regCount)
		if vcID != nil {
			title := "Kupon Konsumsi Jumat Berkah"
			if vcTitle != nil && *vcTitle != "" {
				title = *vcTitle
			}
			e.VoucherCampaign = &domain.VoucherCampaign{
				ID:           *vcID,
				MosqueID:     e.MosqueID,
				EventID:      &e.ID,
				Title:        title,
				SponsorName:  vcSponsor,
				QuotaTotal:   *vcQuotaTotal,
				QuotaClaimed: *vcQuotaClaimed,
				ClaimOpensAt: *vcClaimOpensAt,
				Status:       domain.CampaignStatus(*vcStatus),
			}
		}
		events = append(events, e)
	}

	var nextCursor *string
	if len(events) > limit {
		last := events[limit-1]
		cursorStr := last.StartsAt.Format(time.RFC3339Nano)
		nextCursor = &cursorStr
		events = events[:limit]
	}

	return events, nextCursor, nil
}

// Registrations
func (r *EventRepository) CreateRegistration(ctx context.Context, reg *domain.EventRegistration) error {
	query := `
		INSERT INTO event_registrations (id, event_id, user_id, ticket_secret, status)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.pool.Exec(ctx, query, reg.ID, reg.EventID, reg.UserID, reg.TicketSecret, reg.Status)
	return err
}

func (r *EventRepository) GetRegistrationByID(ctx context.Context, id uuid.UUID) (*domain.EventRegistration, error) {
	query := `
		SELECT er.id, er.event_id, er.user_id, er.ticket_secret, er.status, er.checked_in_at,
		       e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status,
		       u.id, u.name, u.phone
		FROM event_registrations er
		JOIN events e ON e.id = er.event_id
		JOIN users u ON u.id = er.user_id
		WHERE er.id = $1
	`
	var reg domain.EventRegistration
	var e domain.Event
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&reg.ID, &reg.EventID, &reg.UserID, &reg.TicketSecret, &reg.Status, &reg.CheckedInAt,
		&e.ID, &e.MosqueID, &e.Title, &e.Speaker, &e.StartsAt, &e.Quota, &e.Status, &e.ModerationStatus,
		&u.ID, &u.Name, &u.Phone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	reg.Event = &e
	reg.User = &u
	return &reg, nil
}

func (r *EventRepository) GetRegistrationByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*domain.EventRegistration, error) {
	query := `
		SELECT er.id, er.event_id, er.user_id, er.ticket_secret, er.status, er.checked_in_at,
		       e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status
		FROM event_registrations er
		JOIN events e ON e.id = er.event_id
		WHERE er.event_id = $1 AND er.user_id = $2
	`
	var reg domain.EventRegistration
	var e domain.Event
	err := r.pool.QueryRow(ctx, query, eventID, userID).Scan(
		&reg.ID, &reg.EventID, &reg.UserID, &reg.TicketSecret, &reg.Status, &reg.CheckedInAt,
		&e.ID, &e.MosqueID, &e.Title, &e.Speaker, &e.StartsAt, &e.Quota, &e.Status, &e.ModerationStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	reg.Event = &e
	return &reg, nil
}

func (r *EventRepository) UpdateRegistrationStatus(ctx context.Context, id uuid.UUID, status domain.RegistrationStatus, checkedInAt *time.Time) error {
	query := `
		UPDATE event_registrations
		SET status = $1, checked_in_at = $2
		WHERE id = $3
	`
	_, err := r.pool.Exec(ctx, query, status, checkedInAt, id)
	return err
}

func (r *EventRepository) ListUserRegistrations(ctx context.Context, userID uuid.UUID) ([]domain.EventRegistration, error) {
	query := `
		SELECT er.id, er.event_id, er.user_id, er.ticket_secret, er.status, er.checked_in_at,
		       e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status,
		       m.id, m.name, m.slug, m.address
		FROM event_registrations er
		JOIN events e ON e.id = er.event_id
		JOIN mosques m ON m.id = e.mosque_id
		WHERE er.user_id = $1
		ORDER BY e.starts_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.EventRegistration
	for rows.Next() {
		var reg domain.EventRegistration
		var e domain.Event
		var m domain.Mosque
		err := rows.Scan(
			&reg.ID, &reg.EventID, &reg.UserID, &reg.TicketSecret, &reg.Status, &reg.CheckedInAt,
			&e.ID, &e.MosqueID, &e.Title, &e.Speaker, &e.StartsAt, &e.Quota, &e.Status, &e.ModerationStatus,
			&m.ID, &m.Name, &m.Slug, &m.Address)
		if err != nil {
			return nil, err
		}
		e.Mosque = &m
		reg.Event = &e
		list = append(list, reg)
	}
	return list, nil
}

func (r *EventRepository) ListRegistrationsByEvent(ctx context.Context, eventID uuid.UUID) ([]domain.EventRegistration, error) {
	query := `
		SELECT er.id, er.event_id, er.user_id, er.status, er.checked_in_at,
		       u.id, u.name, u.phone, u.email
		FROM event_registrations er
		JOIN users u ON u.id = er.user_id
		WHERE er.event_id = $1
		ORDER BY er.checked_in_at DESC NULLS LAST, er.id DESC
	`
	rows, err := r.pool.Query(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.EventRegistration, 0)
	for rows.Next() {
		var reg domain.EventRegistration
		var u domain.User
		if err := rows.Scan(
			&reg.ID, &reg.EventID, &reg.UserID, &reg.Status, &reg.CheckedInAt,
			&u.ID, &u.Name, &u.Phone, &u.Email); err != nil {
			return nil, err
		}
		reg.User = &u
		list = append(list, reg)
	}
	return list, nil
}
