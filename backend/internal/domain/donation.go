package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type DonationCampaignStatus string

const (
	DonationCampaignStatusActive    DonationCampaignStatus = "active"
	DonationCampaignStatusCompleted DonationCampaignStatus = "completed"
	DonationCampaignStatusClosed    DonationCampaignStatus = "closed"
)

type DonationChannel string

const (
	DonationChannelQRIS    DonationChannel = "qris"
	DonationChannelEWallet DonationChannel = "ewallet"
)

type DonationStatus string

const (
	DonationStatusPending DonationStatus = "pending"
	DonationStatusPaid    DonationStatus = "paid"
	DonationStatusFailed  DonationStatus = "failed"
	DonationStatusExpired DonationStatus = "expired"
)

type DonationCampaign struct {
	ID              uuid.UUID              `json:"id"`
	MosqueID        uuid.UUID              `json:"mosque_id"`
	Title           string                 `json:"title"`
	TargetAmount    int64                  `json:"target_amount"`
	CollectedAmount int64                  `json:"collected_amount"`
	Status          DonationCampaignStatus `json:"status"`
	CoverImageURL   *string                `json:"cover_image_url,omitempty"`
	Mosque          *Mosque                `json:"mosque,omitempty"`
}

type Donation struct {
	ID             uuid.UUID           `json:"id"`
	CampaignID     uuid.UUID           `json:"campaign_id"`
	UserID         *uuid.UUID          `json:"user_id,omitempty"`
	Amount         int64               `json:"amount"`
	Channel        DonationChannel     `json:"channel"`
	Status         DonationStatus      `json:"status"`
	IdempotencyKey string              `json:"idempotency_key"`
	CreatedAt      time.Time           `json:"created_at"`
	PaidAt         *time.Time          `json:"paid_at,omitempty"`
	Campaign       *DonationCampaign   `json:"campaign,omitempty"`
	User           *User               `json:"user,omitempty"`
	Transaction    *PaymentTransaction `json:"transaction,omitempty"`
}

type PaymentTransaction struct {
	ID              uuid.UUID `json:"id"`
	DonationID      uuid.UUID `json:"donation_id"`
	GatewayProvider string    `json:"gateway_provider"`
	GatewayRef      string    `json:"gateway_ref"`
	GrossAmount     int64     `json:"gross_amount"`
	FeeAmount       int64     `json:"fee_amount"`
	NetAmount       int64     `json:"net_amount"`
}

type WebhookEvent struct {
	ID            uuid.UUID       `json:"id"`
	Provider      string          `json:"provider"`
	EventID       string          `json:"event_id"`
	PayloadHash   string          `json:"payload_hash"`
	Payload       json.RawMessage `json:"payload"`
	ProcessStatus string          `json:"process_status"`
	ReceivedAt    time.Time       `json:"received_at"`
}

// DTOs
type CreateDonationCampaignRequest struct {
	Title        string `json:"title" validate:"required,min=3,max=200"`
	TargetAmount int64  `json:"target_amount" validate:"required,min=1000"`
}

type UpdateDonationCampaignRequest struct {
	Title        *string                 `json:"title,omitempty" validate:"omitempty,min=3,max=200"`
	TargetAmount *int64                  `json:"target_amount,omitempty" validate:"omitempty,min=1000"`
	Status       *DonationCampaignStatus `json:"status,omitempty" validate:"omitempty,oneof=active completed closed"`
}

type CreateDonationRequest struct {
	CampaignID   uuid.UUID       `json:"campaign_id" validate:"required"`
	Amount       int64           `json:"amount" validate:"required,min=1000"`
	Channel      DonationChannel `json:"channel" validate:"required,oneof=qris ewallet"`
	CaptchaToken string          `json:"captcha_token,omitempty"`
}

type CreateDonationResponse struct {
	DonationID uuid.UUID       `json:"donation_id"`
	Amount     int64           `json:"amount"`
	Channel    DonationChannel `json:"channel"`
	Status     DonationStatus  `json:"status"`
	QRString   *string         `json:"qr_string,omitempty"`
	GatewayRef string          `json:"gateway_ref"`
}

type WebhookPaymentPayload struct {
	Provider   string `json:"provider"`
	EventID    string `json:"event_id"`
	GatewayRef string `json:"gateway_ref"`
	Status     string `json:"status"` // paid
	Gross      int64  `json:"gross_amount"`
	Fee        int64  `json:"fee_amount"`
}

type DonationRepository interface {
	CreateCampaign(ctx context.Context, camp *DonationCampaign) error
	GetCampaignByID(ctx context.Context, id uuid.UUID) (*DonationCampaign, error)
	ListCampaigns(ctx context.Context, mosqueID uuid.UUID) ([]DonationCampaign, error)
	ListPublicCampaigns(ctx context.Context, limit, offset int) ([]DonationCampaign, error)
	UpdateCampaign(ctx context.Context, camp *DonationCampaign) error
	IncrementCollectedAmount(ctx context.Context, id uuid.UUID, amount int64) error

	CreateDonation(ctx context.Context, donation *Donation) error
	GetDonationByID(ctx context.Context, id uuid.UUID) (*Donation, error)
	GetDonationByIdempotencyKey(ctx context.Context, key string) (*Donation, error)
	UpdateDonationPaid(ctx context.Context, id uuid.UUID, paidAt time.Time) error
	ListUserDonations(ctx context.Context, userID uuid.UUID) ([]Donation, error)
	ListMosqueDonations(ctx context.Context, mosqueID uuid.UUID, limit, offset int) ([]Donation, error)

	CreatePaymentTransaction(ctx context.Context, tx *PaymentTransaction) error
	GetPaymentTransactionByID(ctx context.Context, id uuid.UUID) (*PaymentTransaction, error)
	GetPaymentTransactionByDonationID(ctx context.Context, donationID uuid.UUID) (*PaymentTransaction, error)
	GetPaymentTransactionByRef(ctx context.Context, provider, gatewayRef string) (*PaymentTransaction, error)
	UpdatePaymentTransaction(ctx context.Context, id uuid.UUID, fee, net int64) error
	ListPaymentTransactions(ctx context.Context, limit int, offset int) ([]PaymentTransaction, error)

	// Webhook
	InsertWebhookEvent(ctx context.Context, event *WebhookEvent) (bool, error) // bool true if inserted, false if conflict
	UpdateWebhookEventStatus(ctx context.Context, id uuid.UUID, status string) error
	ListWebhookEvents(ctx context.Context, status, provider *string) ([]WebhookEvent, error)
	GetWebhookEventByID(ctx context.Context, id uuid.UUID) (*WebhookEvent, error)
}
