package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

type NotificationRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationRepository(pool *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{pool: pool}
}

func (r *NotificationRepository) Create(ctx context.Context, n *domain.Notification) error {
	query := `
		INSERT INTO notifications (id, user_id, channel, template, status, scheduled_at, payload, read_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.pool.Exec(ctx, query,
		n.ID, n.UserID, n.Channel, n.Template, n.Status, n.ScheduledAt, n.Payload, n.ReadAt)
	return err
}

func (r *NotificationRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error) {
	query := `
		SELECT id, user_id, channel, template, status, scheduled_at, payload, read_at
		FROM notifications
		WHERE id = $1
	`
	var n domain.Notification
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&n.ID, &n.UserID, &n.Channel, &n.Template, &n.Status, &n.ScheduledAt, &n.Payload, &n.ReadAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &n, nil
}

func (r *NotificationRepository) ListByUser(ctx context.Context, userID uuid.UUID, limit int, cursor *string) ([]domain.Notification, int64, *string, error) {
	// 1. Get unread count
	countQuery := `
		SELECT COUNT(*)
		FROM notifications
		WHERE user_id = $1 AND read_at IS NULL AND status = 'sent'
	`
	var unreadCount int64
	err := r.pool.QueryRow(ctx, countQuery, userID).Scan(&unreadCount)
	if err != nil {
		return nil, 0, nil, err
	}

	// 2. Fetch list
	listQuery := `
		SELECT id, user_id, channel, template, status, scheduled_at, payload, read_at
		FROM notifications
		WHERE user_id = $1 AND status = 'sent'
		  AND ($2::timestamptz IS NULL OR scheduled_at < $2)
		ORDER BY scheduled_at DESC
		LIMIT $3
	`
	if limit <= 0 {
		limit = 20
	}

	var cursorTime *time.Time
	if cursor != nil && *cursor != "" {
		t, err := time.Parse(time.RFC3339Nano, *cursor)
		if err == nil {
			cursorTime = &t
		}
	}

	rows, err := r.pool.Query(ctx, listQuery, userID, cursorTime, limit+1)
	if err != nil {
		return nil, 0, nil, err
	}
	defer rows.Close()

	var notifs []domain.Notification
	for rows.Next() {
		var n domain.Notification
		err := rows.Scan(
			&n.ID, &n.UserID, &n.Channel, &n.Template, &n.Status, &n.ScheduledAt, &n.Payload, &n.ReadAt)
		if err != nil {
			return nil, 0, nil, err
		}
		notifs = append(notifs, n)
	}

	var nextCursor *string
	if len(notifs) > limit {
		last := notifs[limit-1]
		cStr := last.ScheduledAt.Format(time.RFC3339Nano)
		nextCursor = &cStr
		notifs = notifs[:limit]
	}

	return notifs, unreadCount, nextCursor, nil
}

func (r *NotificationRepository) MarkAsRead(ctx context.Context, id, userID uuid.UUID, readAt time.Time) error {
	query := `
		UPDATE notifications
		SET read_at = $1
		WHERE id = $2 AND user_id = $3 AND read_at IS NULL
	`
	res, err := r.pool.Exec(ctx, query, readAt, id, userID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *NotificationRepository) MarkAllAsRead(ctx context.Context, userID uuid.UUID, readAt time.Time) error {
	query := `
		UPDATE notifications
		SET read_at = $1
		WHERE user_id = $2 AND read_at IS NULL AND status = 'sent'
	`
	_, err := r.pool.Exec(ctx, query, readAt, userID)
	return err
}

func (r *NotificationRepository) GetPendingQueued(ctx context.Context, now time.Time, limit int) ([]domain.Notification, error) {
	query := `
		SELECT id, user_id, channel, template, status, scheduled_at, payload, read_at
		FROM notifications
		WHERE status = 'queued' AND scheduled_at <= $1
		ORDER BY scheduled_at ASC
		LIMIT $2
	`
	rows, err := r.pool.Query(ctx, query, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifs []domain.Notification
	for rows.Next() {
		var n domain.Notification
		err := rows.Scan(
			&n.ID, &n.UserID, &n.Channel, &n.Template, &n.Status, &n.ScheduledAt, &n.Payload, &n.ReadAt)
		if err != nil {
			return nil, err
		}
		notifs = append(notifs, n)
	}
	return notifs, nil
}

func (r *NotificationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.NotificationStatus) error {
	query := `UPDATE notifications SET status = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status, id)
	return err
}

func (r *NotificationRepository) ExistsDutyReminder(ctx context.Context, userID uuid.UUID, dutyDate string, duty, prayer string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM notifications
			WHERE user_id = $1
			  AND template = 'duty_reminder'
			  AND payload->>'duty_date' = $2
			  AND payload->>'duty' = $3
			  AND payload->>'prayer' = $4
		)
	`
	var exists bool
	err := r.pool.QueryRow(ctx, query, userID, dutyDate, duty, prayer).Scan(&exists)
	return exists, err
}
