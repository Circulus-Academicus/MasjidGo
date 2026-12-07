package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type EventStatus string

const (
	EventStatusDraft     EventStatus = "draft"
	EventStatusPublished EventStatus = "published"
	EventStatusClosed    EventStatus = "closed"
)

type ModerationStatus string

const (
	ModerationStatusOk      ModerationStatus = "ok"
	ModerationStatusFlagged ModerationStatus = "flagged"
	ModerationStatusRemoved ModerationStatus = "removed"
)

type RegistrationStatus string

const (
	RegistrationStatusRegistered RegistrationStatus = "registered"
	RegistrationStatusCheckedIn  RegistrationStatus = "checked_in"
	RegistrationStatusCanceled   RegistrationStatus = "canceled"
)

type Event struct {
	ID               uuid.UUID        `json:"id"`
	MosqueID         uuid.UUID        `json:"mosque_id"`
	Title            string           `json:"title"`
	Speaker          string           `json:"speaker"`
	StartsAt         time.Time        `json:"starts_at"`
	Quota            int              `json:"quota"`
	Status           EventStatus      `json:"status"`
	ModerationStatus ModerationStatus `json:"moderation_status"`
	Mosque           *Mosque          `json:"mosque,omitempty"`
	RegisteredCount  int              `json:"registered_count,omitempty"`
	VoucherCampaign  *VoucherCampaign `json:"voucher_campaign,omitempty"`
}

type EventRegistration struct {
	ID           uuid.UUID          `json:"id"`
	EventID      uuid.UUID          `json:"event_id"`
	UserID       uuid.UUID          `json:"user_id"`
	TicketSecret string             `json:"-"`
	Status       RegistrationStatus `json:"status"`
	CheckedInAt  *time.Time         `json:"checked_in_at,omitempty"`
	Event        *Event             `json:"event,omitempty"`
	User         *User              `json:"user,omitempty"`
	QRToken      string             `json:"qr_token,omitempty"`
}

// DTOs
type CreateEventRequest struct {
	Title    string      `json:"title" validate:"required,min=3,max=200"`
	Speaker  string      `json:"speaker" validate:"required,min=2,max=150"`
	StartsAt time.Time   `json:"starts_at" validate:"required"`
	Quota    int         `json:"quota" validate:"required,min=1"`
	Status   EventStatus `json:"status" validate:"omitempty,oneof=draft published closed"`
}

type UpdateEventRequest struct {
	Title    *string      `json:"title,omitempty" validate:"omitempty,min=3,max=200"`
	Speaker  *string      `json:"speaker,omitempty" validate:"omitempty,min=2,max=150"`
	StartsAt *time.Time   `json:"starts_at,omitempty"`
	Quota    *int         `json:"quota,omitempty" validate:"omitempty,min=1"`
	Status   *EventStatus `json:"status,omitempty" validate:"omitempty,oneof=draft published closed"`
}

type DynamicQRResponse struct {
	Token          string `json:"token"`
	Window         int64  `json:"window"`
	ExpiresInSec   int    `json:"expires_in_sec"`
	RefreshInterval int   `json:"refresh_interval"`
}

type EventFilter struct {
	MosqueID           *uuid.UUID
	Status             *EventStatus
	ModerationStatus   *ModerationStatus
	IncludeRemoved     bool
	VerifiedMosqueOnly bool
	Limit              int
	Cursor             *string
}

type EventRepository interface {
	Create(ctx context.Context, event *Event) error
	GetByID(ctx context.Context, id uuid.UUID) (*Event, error)
	Update(ctx context.Context, event *Event) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateModerationStatus(ctx context.Context, id uuid.UUID, status ModerationStatus) error
	List(ctx context.Context, filter EventFilter) ([]Event, *string, error)

	// Registrations
	CreateRegistration(ctx context.Context, reg *EventRegistration) error
	GetRegistrationByID(ctx context.Context, id uuid.UUID) (*EventRegistration, error)
	GetRegistrationByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*EventRegistration, error)
	UpdateRegistrationStatus(ctx context.Context, id uuid.UUID, status RegistrationStatus, checkedInAt *time.Time) error
	ListUserRegistrations(ctx context.Context, userID uuid.UUID) ([]EventRegistration, error)
	ListRegistrationsByEvent(ctx context.Context, eventID uuid.UUID) ([]EventRegistration, error)
}
