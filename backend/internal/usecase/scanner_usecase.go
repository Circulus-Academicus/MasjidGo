package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	redisRepo "github.com/kelompok-k04/masjidgo-backend/internal/repository/redis"
	"github.com/kelompok-k04/masjidgo-backend/pkg/hmac"
)

type CheckinRequest struct {
	Token string `json:"token" validate:"required"`
}

type CheckinResponse struct {
	RegistrationID uuid.UUID `json:"registration_id"`
	EventID        uuid.UUID `json:"event_id"`
	UserName       string    `json:"user_name"`
	Status         string    `json:"status"`
	Message        string    `json:"message"`
}

type RedeemRequest struct {
	Token string `json:"token" validate:"required"`
}

type RedeemResponse struct {
	ClaimID    uuid.UUID `json:"claim_id"`
	CampaignID uuid.UUID `json:"campaign_id"`
	UserName   string    `json:"user_name"`
	Status     string    `json:"status"`
	Message    string    `json:"message"`
}

type ScannerUsecase struct {
	eventRepo   domain.EventRepository
	voucherRepo domain.VoucherRepository
	userRepo    domain.UserRepository
	mosqueRepo  domain.MosqueRepository
	redis       *redisRepo.RedisClient
}

func NewScannerUsecase(
	eventRepo domain.EventRepository,
	voucherRepo domain.VoucherRepository,
	userRepo domain.UserRepository,
	redis *redisRepo.RedisClient,
	mosqueRepo ...domain.MosqueRepository,
) *ScannerUsecase {
	var mRepo domain.MosqueRepository
	if len(mosqueRepo) > 0 {
		mRepo = mosqueRepo[0]
	}
	return &ScannerUsecase{
		eventRepo:   eventRepo,
		voucherRepo: voucherRepo,
		userRepo:    userRepo,
		mosqueRepo:  mRepo,
		redis:       redis,
	}
}

func (u *ScannerUsecase) ensureMosqueStaff(ctx context.Context, mosqueID, scannerUserID uuid.UUID, scannerRole domain.SystemRole) error {
	if scannerRole == domain.SystemRoleAdmin {
		return nil
	}
	if u.mosqueRepo == nil {
		return domain.ErrForbidden
	}
	if _, err := u.mosqueRepo.GetMember(ctx, mosqueID, scannerUserID); err != nil {
		return domain.NewAppError(403, "FORBIDDEN", "Hanya pengurus takmir aktif masjid terkait yang dapat melakukan pemindaian")
	}
	return nil
}

// Checkin: Standalone Tiket Kajian Scanner (POST /api/v1/scan/checkin)
func (u *ScannerUsecase) Checkin(ctx context.Context, scannerUserID uuid.UUID, scannerRole domain.SystemRole, req *CheckinRequest) (*CheckinResponse, error) {
	tokenStr := strings.TrimSpace(req.Token)
	var regIDStr string
	for i, c := range tokenStr {
		if c == '.' {
			regIDStr = tokenStr[:i]
			break
		}
	}

	regID, err := uuid.Parse(regIDStr)
	if err != nil {
		return nil, domain.ErrQRInvalid
	}

	// 1. Fetch secret from Redis cache or DB
	var secret string
	if u.redis != nil {
		secret, _ = u.redis.GetTicketSecret(ctx, regID.String())
	}

	registration, err := u.eventRepo.GetRegistrationByID(ctx, regID)
	if err != nil {
		return nil, domain.ErrQRInvalid
	}

	if registration.Event == nil {
		return nil, domain.ErrQRInvalid
	}
	if err := u.ensureMosqueStaff(ctx, registration.Event.MosqueID, scannerUserID, scannerRole); err != nil {
		return nil, err
	}

	if secret == "" {
		secret = registration.TicketSecret
		if u.redis != nil {
			_ = u.redis.SetTicketSecret(ctx, regID.String(), secret, 24*time.Hour)
		}
	}

	// 2. Validate dynamic token signature and window
	_, err = hmac.ValidateDynamicToken(tokenStr, secret)
	if err != nil {
		if errors.Is(err, hmac.ErrTokenExpired) {
			return nil, domain.ErrQRExpired
		}
		return nil, domain.ErrQRInvalid
	}

	// 3. Check current status
	if registration.Status == domain.RegistrationStatusCheckedIn {
		return nil, domain.ErrAlreadyCheckedIn
	}

	// 4. Redis idempotency lock (48h TTL)
	if u.redis != nil {
		isNew, _ := u.redis.SetNXCheckin(ctx, regID.String(), 48*time.Hour)
		if !isNew {
			return nil, domain.ErrAlreadyCheckedIn
		}
	}

	// 5. Update registration status in DB
	now := time.Now().UTC()
	if err := u.eventRepo.UpdateRegistrationStatus(ctx, regID, domain.RegistrationStatusCheckedIn, &now); err != nil {
		return nil, err
	}

	userName := "Jamaah"
	if registration.User != nil && registration.User.Name != "" {
		userName = registration.User.Name
	}

	return &CheckinResponse{
		RegistrationID: registration.ID,
		EventID:        registration.EventID,
		UserName:       userName,
		Status:         string(domain.RegistrationStatusCheckedIn),
		Message:        "Check-in berhasil",
	}, nil
}

// Redeem: Standalone Tiket Jumat Berkah Scanner (POST /api/v1/scan/redeem)
func (u *ScannerUsecase) Redeem(ctx context.Context, scannerUserID uuid.UUID, scannerRole domain.SystemRole, req *RedeemRequest) (*RedeemResponse, error) {
	tokenStr := strings.TrimSpace(req.Token)
	var claimIDStr string
	for i, c := range tokenStr {
		if c == '.' {
			claimIDStr = tokenStr[:i]
			break
		}
	}

	claimID, err := uuid.Parse(claimIDStr)
	if err != nil {
		return nil, domain.ErrQRInvalid
	}

	// 1. Fetch secret from Redis cache or DB
	var secret string
	if u.redis != nil {
		secret, _ = u.redis.GetVoucherSecret(ctx, claimID.String())
	}

	claim, err := u.voucherRepo.GetClaimByID(ctx, claimID)
	if err != nil {
		return nil, domain.ErrQRInvalid
	}

	if claim.Campaign == nil {
		return nil, domain.ErrQRInvalid
	}
	if err := u.ensureMosqueStaff(ctx, claim.Campaign.MosqueID, scannerUserID, scannerRole); err != nil {
		return nil, err
	}

	if secret == "" {
		secret = claim.VoucherSecret
		if u.redis != nil {
			_ = u.redis.SetVoucherSecret(ctx, claimID.String(), secret, 24*time.Hour)
		}
	}

	// 2. Validate dynamic token signature and window
	_, err = hmac.ValidateDynamicToken(tokenStr, secret)
	if err != nil {
		if errors.Is(err, hmac.ErrTokenExpired) {
			return nil, domain.ErrQRExpired
		}
		return nil, domain.ErrQRInvalid
	}

	// 3. Check current status
	if claim.Status == domain.ClaimStatusRedeemed {
		return nil, domain.ErrAlreadyRedeemed
	}

	// 4. Redis idempotency lock (48h TTL)
	if u.redis != nil {
		isNew, _ := u.redis.SetNXRedeem(ctx, claimID.String(), 48*time.Hour)
		if !isNew {
			return nil, domain.ErrAlreadyRedeemed
		}
	}

	// 5. Update claim status in DB
	now := time.Now().UTC()
	if err := u.voucherRepo.UpdateClaimRedeemed(ctx, claimID, scannerUserID, now); err != nil {
		return nil, err
	}

	userName := "Jamaah"
	if claim.User != nil && claim.User.Name != "" {
		userName = claim.User.Name
	}

	return &RedeemResponse{
		ClaimID:    claim.ID,
		CampaignID: claim.CampaignID,
		UserName:   userName,
		Status:     string(domain.ClaimStatusRedeemed),
		Message:    "Voucher berhasil diredeem",
	}, nil
}
