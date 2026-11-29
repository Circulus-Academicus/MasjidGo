package domain

import (
	"context"

	"github.com/google/uuid"
)

type DutyType string

const (
	DutyTypeImam   DutyType = "imam"
	DutyTypeKhotib DutyType = "khotib"
	DutyTypeMuazin DutyType = "muazin"
)

type PrayerType string

const (
	PrayerTypeSubuh   PrayerType = "subuh"
	PrayerTypeDzuhur  PrayerType = "dzuhur"
	PrayerTypeAshar   PrayerType = "ashar"
	PrayerTypeMaghrib PrayerType = "maghrib"
	PrayerTypeIsya    PrayerType = "isya"
	PrayerTypeJumat   PrayerType = "jumat"
)

type DutyStatus string

const (
	DutyStatusScheduled DutyStatus = "scheduled"
	DutyStatusConfirmed DutyStatus = "confirmed"
	DutyStatusSwapped   DutyStatus = "swapped"
)

type SwapStatus string

const (
	SwapStatusPending  SwapStatus = "pending"
	SwapStatusApproved SwapStatus = "approved"
	SwapStatusRejected SwapStatus = "rejected"
)

type DutyRoster struct {
	ID        uuid.UUID  `json:"id"`
	MosqueID  uuid.UUID  `json:"mosque_id"`
	UserID    uuid.UUID  `json:"user_id"`
	Duty      DutyType   `json:"duty"`
	Prayer    PrayerType `json:"prayer"`
	DutyDate  string     `json:"duty_date"` // YYYY-MM-DD
	Status    DutyStatus `json:"status"`
	User      *User      `json:"user,omitempty"`
	Mosque    *Mosque    `json:"mosque,omitempty"`
}

type DutySwap struct {
	ID        uuid.UUID   `json:"id"`
	RosterID  uuid.UUID   `json:"roster_id"`
	ToUserID  uuid.UUID   `json:"to_user_id"`
	Status    SwapStatus  `json:"status"`
	Roster    *DutyRoster `json:"roster,omitempty"`
	ToUser    *User       `json:"to_user,omitempty"`
}

// DTOs
type SetDutyRostersRequest struct {
	Rosters []DutyRosterItem `json:"rosters" validate:"required,dive"`
}

type DutyRosterItem struct {
	UserID   uuid.UUID  `json:"user_id" validate:"required"`
	Duty     DutyType   `json:"duty" validate:"required,oneof=imam khotib muazin"`
	Prayer   PrayerType `json:"prayer" validate:"required,oneof=subuh dzuhur ashar maghrib isya jumat"`
	DutyDate string     `json:"duty_date" validate:"required"` // YYYY-MM-DD
}

type CreateDutySwapRequest struct {
	ToUserID uuid.UUID `json:"to_user_id" validate:"required"`
}

type UpdateDutySwapRequest struct {
	Status SwapStatus `json:"status" validate:"required,oneof=approved rejected"`
}

type DutyRepository interface {
	UpsertRoster(ctx context.Context, roster *DutyRoster) error
	GetRosterByID(ctx context.Context, id uuid.UUID) (*DutyRoster, error)
	ListRosters(ctx context.Context, mosqueID uuid.UUID, startDate, endDate string) ([]DutyRoster, error)
	GetRostersByDate(ctx context.Context, date string) ([]DutyRoster, error)
	UpdateRosterUser(ctx context.Context, id uuid.UUID, newUserID uuid.UUID, newStatus DutyStatus) error

	CreateSwap(ctx context.Context, swap *DutySwap) error
	GetSwapByID(ctx context.Context, id uuid.UUID) (*DutySwap, error)
	GetPendingSwapByRosterID(ctx context.Context, rosterID uuid.UUID) (*DutySwap, error)
	ListSwapsByMosque(ctx context.Context, mosqueID uuid.UUID) ([]DutySwap, error)
	UpdateSwapStatus(ctx context.Context, id uuid.UUID, status SwapStatus) error
}
