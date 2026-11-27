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
	EventID      uuid.UUID      `json:"event_id"`
	SponsorName  *string        `json:"sponsor_name,omitempty"`
	QuotaTotal   int            `json:"quota_total"`
	QuotaClaimed int            `json:"quota_claimed"`
	ClaimOpensAt time.Time      `json:"claim_opens_at"`
	Status       CampaignStatus `json:"status"`
	Event        *Event         `json:"event,omitempty"`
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
	SponsorName  *string    `json:"sponsor_name,omitempty" validate:"omitempty,max=150"`
	QuotaTotal   int        `json:"quota_total" validate:"min=0"`
	Quota        int        `json:"quota,omitempty"`
	ClaimOpensAt *time.Time `json:"claim_opens_at,omitempty"`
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
	UpdateCampaignStatus(ctx context.Context, id uuid.UUID, status CampaignStatus) error
	IncrementQuotaClaimed(ctx context.Context, id uuid.UUID) error

	CreateClaim(ctx context.Context, claim *VoucherClaim) error
	GetClaimByID(ctx context.Context, id uuid.UUID) (*VoucherClaim, error)
	GetClaimByUserAndCampaign(ctx context.Context, userID, campaignID uuid.UUID) (*VoucherClaim, error)
	UpdateClaimRedeemed(ctx context.Context, id uuid.UUID, redeemedBy uuid.UUID, redeemedAt time.Time) error
	ListClaimsByUser(ctx context.Context, userID uuid.UUID) ([]VoucherClaim, error)
}
