package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type CampaignStatus string

const (
	CampaignStatusScheduled CampaignStatus = "scheduled"
	CampaignStatusOpen      CampaignStatus = "open"
	CampaignStatusClosed    CampaignStatus = "closed"
)

type ClaimStatus string

const (
	ClaimStatusClaimed  ClaimStatus = "claimed"
	ClaimStatusRedeemed ClaimStatus = "redeemed"
	ClaimStatusExpired  ClaimStatus = "expired"
)

type VoucherCampaign struct {
	ID           uuid.UUID      `json:"id"`
	MosqueID     uuid.UUID      `json:"mosque_id"`
	EventID      *uuid.UUID     `json:"event_id,omitempty"`
	Title        string         `json:"title"`
	SponsorName  *string        `json:"sponsor_name,omitempty"`
	QuotaTotal   int            `json:"quota_total"`
	QuotaClaimed int            `json:"quota_claimed"`
	ClaimOpensAt time.Time      `json:"claim_opens_at"`
	Status       CampaignStatus `json:"status"`
	Event        *Event         `json:"event,omitempty"`
	Mosque       *Mosque        `json:"mosque,omitempty"`
}

type VoucherClaim struct {
	ID            uuid.UUID        `json:"id"`
	CampaignID    uuid.UUID        `json:"campaign_id"`
	UserID        uuid.UUID        `json:"user_id"`
	VoucherSecret string           `json:"-"`
	Status        ClaimStatus      `json:"status"`
	RedeemedBy    *uuid.UUID       `json:"redeemed_by,omitempty"`
	RedeemedAt    *time.Time       `json:"redeemed_at,omitempty"`
	Campaign      *VoucherCampaign `json:"campaign,omitempty"`
	User          *User            `json:"user,omitempty"`
	QRToken       string           `json:"qr_token,omitempty"`
}

// DTOs
type CreateVoucherCampaignRequest struct {
	Title        string     `json:"title" validate:"omitempty,max=200"`
	EventID      *uuid.UUID `json:"event_id,omitempty"`
	SponsorName  *string    `json:"sponsor_name,omitempty" validate:"omitempty,max=150"`
	QuotaTotal   int        `json:"quota_total" validate:"min=0"`
	Quota        int        `json:"quota,omitempty"`
	ClaimOpensAt *time.Time `json:"claim_opens_at,omitempty"`
	ClaimOpenAt  *time.Time `json:"claim_open_at,omitempty"`
}

type UpdateVoucherCampaignRequest struct {
	Title        *string         `json:"title,omitempty" validate:"omitempty,min=3,max=200"`
	SponsorName  *string         `json:"sponsor_name,omitempty" validate:"omitempty,max=150"`
	QuotaTotal   *int            `json:"quota_total,omitempty" validate:"omitempty,min=1"`
	ClaimOpensAt *time.Time      `json:"claim_opens_at,omitempty"`
	Status       *CampaignStatus `json:"status,omitempty" validate:"omitempty,oneof=scheduled open closed"`
}

type ClaimResponse struct {
	ClaimID uuid.UUID `json:"claim_id"`
	Status  string    `json:"status"`
	Message string    `json:"message"`
}

type VoucherRepository interface {
	CreateCampaign(ctx context.Context, camp *VoucherCampaign) error
	GetCampaignByID(ctx context.Context, id uuid.UUID) (*VoucherCampaign, error)
	GetCampaignByEventID(ctx context.Context, eventID uuid.UUID) (*VoucherCampaign, error)
	ListCampaignsByMosqueID(ctx context.Context, mosqueID uuid.UUID) ([]VoucherCampaign, error)
	ListPublicCampaignsByMosqueID(ctx context.Context, mosqueID uuid.UUID) ([]VoucherCampaign, error)
	UpdateCampaign(ctx context.Context, camp *VoucherCampaign) error
	UpdateCampaignStatus(ctx context.Context, id uuid.UUID, status CampaignStatus) error
	IncrementQuotaClaimed(ctx context.Context, id uuid.UUID) error

	CreateClaim(ctx context.Context, claim *VoucherClaim) error
	GetClaimByID(ctx context.Context, id uuid.UUID) (*VoucherClaim, error)
	GetClaimByUserAndCampaign(ctx context.Context, userID, campaignID uuid.UUID) (*VoucherClaim, error)
	UpdateClaimRedeemed(ctx context.Context, id uuid.UUID, redeemedBy uuid.UUID, redeemedAt time.Time) error
	ListClaimsByUser(ctx context.Context, userID uuid.UUID) ([]VoucherClaim, error)
}
