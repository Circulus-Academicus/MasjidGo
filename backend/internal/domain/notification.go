package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type NotificationStatus string

const (
	NotificationStatusQueued NotificationStatus = "queued"
	NotificationStatusSent   NotificationStatus = "sent"
	NotificationStatusFailed NotificationStatus = "failed"
)

type Notification struct {
	ID          uuid.UUID          `json:"id"`
	UserID      uuid.UUID          `json:"user_id"`
	Channel     string             `json:"channel"` // 'in_app'
	Template    string             `json:"template"`
	Status      NotificationStatus `json:"status"`
	ScheduledAt time.Time          `json:"scheduled_at"`
	Payload     json.RawMessage    `json:"payload"`
	ReadAt      *time.Time         `json:"read_at,omitempty"`
}

type NotificationListResponse struct {
	Notifications []Notification `json:"notifications"`
	UnreadCount   int64          `json:"unread_count"`
}

type NotificationRepository interface {
	Create(ctx context.Context, notif *Notification) error
	GetByID(ctx context.Context, id uuid.UUID) (*Notification, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit int, cursor *string) ([]Notification, int64, *string, error)
	MarkAsRead(ctx context.Context, id, userID uuid.UUID, readAt time.Time) error
	MarkAllAsRead(ctx context.Context, userID uuid.UUID, readAt time.Time) error
	GetPendingQueued(ctx context.Context, now time.Time, limit int) ([]Notification, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status NotificationStatus) error
	ExistsDutyReminder(ctx context.Context, userID uuid.UUID, dutyDate string, duty, prayer string) (bool, error)
}
