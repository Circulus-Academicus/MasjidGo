package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	redisRepo "github.com/kelompok-k04/masjidgo-backend/internal/repository/redis"
	"github.com/kelompok-k04/masjidgo-backend/pkg/hmac"
)

type VoucherUsecase struct {
	voucherRepo domain.VoucherRepository
	eventRepo   domain.EventRepository
	mosqueRepo  domain.MosqueRepository
	redis       *redisRepo.RedisClient
}

func NewVoucherUsecase(
	voucherRepo domain.VoucherRepository,
	eventRepo domain.EventRepository,
	mosqueRepo domain.MosqueRepository,
	redis *redisRepo.RedisClient,
) *VoucherUsecase {
	return &VoucherUsecase{
		voucherRepo: voucherRepo,
		eventRepo:   eventRepo,
		mosqueRepo:  mosqueRepo,
		redis:       redis,
	}
}

func (u *VoucherUsecase) IsMosqueMember(ctx context.Context, mosqueID, userID uuid.UUID) bool {
	if u.mosqueRepo == nil {
		return false
	}
	member, err := u.mosqueRepo.GetMember(ctx, mosqueID, userID)
	return err == nil && member != nil
}

func (u *VoucherUsecase) CreateCampaign(ctx context.Context, mosqueID uuid.UUID, eventID *uuid.UUID, req *domain.CreateVoucherCampaignRequest) (*domain.VoucherCampaign, error) {
	if u.mosqueRepo != nil {
		mosque, err := u.mosqueRepo.GetByID(ctx, mosqueID)
		if err != nil {
			return nil, err
		}
		if mosque.Status != domain.MosqueStatusVerified {
			return nil, domain.ErrMosqueNotVerified
		}
	}

	if eventID == nil && req.EventID != nil {
		eventID = req.EventID
	}
	if eventID != nil && *eventID == uuid.Nil {
		eventID = nil
	}

	if eventID != nil {
		ev, err := u.eventRepo.GetByID(ctx, *eventID)
		if err != nil {
			return nil, domain.NewAppError(404, "EVENT_NOT_FOUND", "Sesi kajian tidak ditemukan")
		}
		if ev.MosqueID != mosqueID {
			return nil, domain.NewAppError(400, "INVALID_EVENT", "Sesi kajian tidak sesuai dengan masjid ini")
		}
	}

	campaignID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	quota := req.QuotaTotal
	if quota == 0 && req.Quota > 0 {
		quota = req.Quota
	}
	if quota <= 0 {
		return nil, domain.NewAppError(400, "INVALID_QUOTA", "Quota harus lebih dari 0")
	}

	opensAt := time.Now().Add(-1 * time.Minute)
	if req.ClaimOpensAt != nil {
		opensAt = *req.ClaimOpensAt
	} else if req.ClaimOpenAt != nil {
		opensAt = *req.ClaimOpenAt
	}

	status := domain.CampaignStatusOpen
	if opensAt.After(time.Now()) {
		status = domain.CampaignStatusScheduled
	}

	title := req.Title
	if title == "" {
		title = "Kupon Konsumsi Jumat Berkah"
	}

	campaign := &domain.VoucherCampaign{
		ID:           campaignID,
		MosqueID:     mosqueID,
		EventID:      eventID,
		Title:        title,
		SponsorName:  req.SponsorName,
		QuotaTotal:   quota,
		QuotaClaimed: 0,
		ClaimOpensAt: opensAt,
		Status:       status,
	}

	if err := u.voucherRepo.CreateCampaign(ctx, campaign); err != nil {
		return nil, err
	}

	// Initialize quota in Redis with 7-day TTL
	if u.redis != nil {
		_ = u.redis.SetCampaignQuota(ctx, campaignID.String(), quota, 7*24*time.Hour)
	}

	return campaign, nil
}

func (u *VoucherUsecase) ListCampaignsByMosque(ctx context.Context, mosqueID uuid.UUID) ([]domain.VoucherCampaign, error) {
	return u.voucherRepo.ListCampaignsByMosqueID(ctx, mosqueID)
}

func (u *VoucherUsecase) ListPublicCampaignsByMosque(ctx context.Context, mosqueID uuid.UUID) ([]domain.VoucherCampaign, error) {
	return u.voucherRepo.ListPublicCampaignsByMosqueID(ctx, mosqueID)
}

func (u *VoucherUsecase) GetCampaign(ctx context.Context, id uuid.UUID) (*domain.VoucherCampaign, error) {
	return u.voucherRepo.GetCampaignByID(ctx, id)
}

func (u *VoucherUsecase) UpdateCampaign(ctx context.Context, mosqueID, campaignID uuid.UUID, req *domain.UpdateVoucherCampaignRequest) (*domain.VoucherCampaign, error) {
	camp, err := u.voucherRepo.GetCampaignByID(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	if camp.MosqueID != mosqueID {
		return nil, domain.ErrForbidden
	}

	if req.Title != nil && *req.Title != "" {
		camp.Title = *req.Title
	}
	if req.SponsorName != nil {
		camp.SponsorName = req.SponsorName
	}
	if req.QuotaTotal != nil {
		if *req.QuotaTotal < camp.QuotaClaimed {
			return nil, domain.NewAppError(400, "INVALID_QUOTA", "Kuota total tidak boleh lebih kecil dari jumlah yang sudah diklaim")
		}
		camp.QuotaTotal = *req.QuotaTotal
		if u.redis != nil {
			remaining := camp.QuotaTotal - camp.QuotaClaimed
			_ = u.redis.SetCampaignQuota(ctx, camp.ID.String(), remaining, 7*24*time.Hour)
		}
	}
	if req.ClaimOpensAt != nil {
		camp.ClaimOpensAt = *req.ClaimOpensAt
	}
	if req.Status != nil {
		if (*req.Status == domain.CampaignStatusOpen || *req.Status == domain.CampaignStatusScheduled) && u.mosqueRepo != nil {
			mosque, err := u.mosqueRepo.GetByID(ctx, mosqueID)
			if err != nil {
				return nil, err
			}
			if mosque.Status != domain.MosqueStatusVerified {
				return nil, domain.ErrMosqueNotVerified
			}
		}
		camp.Status = *req.Status
	}

	if err := u.voucherRepo.UpdateCampaign(ctx, camp); err != nil {
		return nil, err
	}
	return camp, nil
}

// FlashClaim: Go + Redis Lua Script
func (u *VoucherUsecase) FlashClaim(ctx context.Context, campaignID, userID uuid.UUID) (*domain.ClaimResponse, error) {
	campIDStr := campaignID.String()
	userIDStr := userID.String()

	// 1. Check campaign status and claim open time in DB or cache
	campaign, err := u.voucherRepo.GetCampaignByID(ctx, campaignID)
	if err != nil {
		return nil, domain.NewAppError(404, "CAMPAIGN_NOT_FOUND", "Kampanye voucher tidak ditemukan")
	}

	if campaign.Status == domain.CampaignStatusClosed {
		return nil, domain.NewAppError(400, "CAMPAIGN_CLOSED", "Kampanye voucher telah ditutup")
	}

	if time.Now().Before(campaign.ClaimOpensAt) {
		return nil, domain.NewAppError(400, "CLAIM_NOT_OPEN", "Klaim voucher belum dibuka")
	}

	// Ensure Redis quota key is populated
	if u.redis != nil {
		remainingQuota := campaign.QuotaTotal - campaign.QuotaClaimed
		_ = u.redis.InitCampaignQuota(ctx, campIDStr, remainingQuota, 7*24*time.Hour)

		// 2. Execute Lua script
		luaResult, err := u.redis.FlashClaim(ctx, campIDStr, userIDStr)
		if err != nil {
			return nil, domain.NewAppError(500, "REDIS_ERROR", "Gagal memproses klaim voucher di Redis")
		}

		if luaResult == -1 {
			return nil, domain.ErrAlreadyClaimed
		}
		if luaResult == 0 {
			return nil, domain.ErrQuotaExhausted
		}
	}

	// 3. Generate claim ID and voucher secret
	claimID, err := uuid.NewV7()
	if err != nil {
		if u.redis != nil {
			_ = u.redis.RollbackFlashClaim(ctx, campIDStr, userIDStr)
		}
		return nil, err
	}

	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		if u.redis != nil {
			_ = u.redis.RollbackFlashClaim(ctx, campIDStr, userIDStr)
		}
		return nil, err
	}
	voucherSecret := hex.EncodeToString(secretBytes)

	claim := &domain.VoucherClaim{
		ID:            claimID,
		CampaignID:    campaignID,
		UserID:        userID,
		VoucherSecret: voucherSecret,
		Status:        domain.ClaimStatusClaimed,
	}

	// 4. Insert into PostgreSQL; if failed, rollback Redis
	if err := u.voucherRepo.CreateClaim(ctx, claim); err != nil {
		if u.redis != nil {
			_ = u.redis.RollbackFlashClaim(ctx, campIDStr, userIDStr)
		}
		return nil, err
	}

	// 5. Cache voucher_secret in Redis
	if u.redis != nil {
		_ = u.redis.SetVoucherSecret(ctx, claimID.String(), voucherSecret, 24*time.Hour)
	}

	return &domain.ClaimResponse{
		ClaimID: claimID,
		Status:  string(domain.ClaimStatusClaimed),
		Message: "Voucher berhasil diklaim",
	}, nil
}

func (u *VoucherUsecase) GetDynamicVoucherQR(ctx context.Context, claimID, userID uuid.UUID) (*domain.DynamicQRResponse, error) {
	claim, err := u.voucherRepo.GetClaimByID(ctx, claimID)
	if err != nil {
		return nil, err
	}

	if claim.UserID != userID {
		return nil, domain.NewAppError(403, "FORBIDDEN", "Anda tidak memiliki akses ke voucher ini")
	}

	if claim.Status != domain.ClaimStatusClaimed {
		return nil, domain.NewAppError(400, "INVALID_VOUCHER_STATUS", "Voucher sudah digunakan atau kedaluwarsa")
	}

	token, window := hmac.GenerateDynamicToken(claim.ID.String(), claim.VoucherSecret)

	if u.redis != nil {
		_ = u.redis.SetVoucherSecret(ctx, claim.ID.String(), claim.VoucherSecret, 24*time.Hour)
	}

	return &domain.DynamicQRResponse{
		Token:           token,
		Window:          window,
		ExpiresInSec:    30,
		RefreshInterval: 30,
	}, nil
}

func (u *VoucherUsecase) ListUserClaims(ctx context.Context, userID uuid.UUID) ([]domain.VoucherClaim, error) {
	claims, err := u.voucherRepo.ListClaimsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range claims {
		if claims[i].VoucherSecret != "" {
			token, _ := hmac.GenerateDynamicToken(claims[i].ID.String(), claims[i].VoucherSecret)
			claims[i].QRToken = token
		}
	}
	return claims, nil
}
