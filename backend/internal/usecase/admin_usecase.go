package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

type AdminUsecase struct {
	mosqueRepo   domain.MosqueRepository
	userRepo     domain.UserRepository
	donationRepo domain.DonationRepository
	donationUc   *DonationUsecase
	notifRepo    domain.NotificationRepository
	eventRepo    domain.EventRepository
}

func NewAdminUsecase(
	mosqueRepo domain.MosqueRepository,
	donationRepo domain.DonationRepository,
	donationUc *DonationUsecase,
	notifRepo domain.NotificationRepository,
	eventRepo domain.EventRepository,
	userRepo ...domain.UserRepository,
) *AdminUsecase {
	var uRepo domain.UserRepository
	if len(userRepo) > 0 {
		uRepo = userRepo[0]
	}
	return &AdminUsecase{
		mosqueRepo:   mosqueRepo,
		userRepo:     uRepo,
		donationRepo: donationRepo,
		donationUc:   donationUc,
		notifRepo:    notifRepo,
		eventRepo:    eventRepo,
	}
}

func (u *AdminUsecase) ListVerifications(ctx context.Context, status *domain.VerificationStatus) ([]domain.MosqueVerification, error) {
	return u.mosqueRepo.ListVerifications(ctx, status)
}

func (u *AdminUsecase) GetVerificationByID(ctx context.Context, verifID uuid.UUID) (*domain.MosqueVerification, error) {
	return u.mosqueRepo.GetVerificationByID(ctx, verifID)
}

func (u *AdminUsecase) ApproveVerification(ctx context.Context, verifID, reviewerID uuid.UUID) error {
	verif, err := u.mosqueRepo.GetVerificationByID(ctx, verifID)
	if err != nil {
		return err
	}

	note := "Disetujui oleh admin pusat"
	if err := u.mosqueRepo.UpdateVerificationStatus(ctx, verifID, domain.VerificationStatusApproved, reviewerID, &note); err != nil {
		return err
	}

	// Update mosque status to verified
	_ = u.mosqueRepo.UpdateStatus(ctx, verif.MosqueID, domain.MosqueStatusVerified)

	// Send in-app notification to mosque owner
	members, _ := u.mosqueRepo.ListMembers(ctx, verif.MosqueID)
	for _, m := range members {
		if m.MemberRole == domain.MemberRoleOwner {
			notifID, _ := uuid.NewV7()
			payload, _ := json.Marshal(map[string]interface{}{
				"mosque_id": verif.MosqueID,
				"title":     "Pengajuan KYC Disetujui",
				"message":   "Selamat! Profil masjid Anda telah diverifikasi. Fitur donasi dan operasional kini aktif.",
			})
			_ = u.notifRepo.Create(ctx, &domain.Notification{
				ID:          notifID,
				UserID:      m.UserID,
				Channel:     "in_app",
				Template:    "kyc_approved",
				Status:      domain.NotificationStatusSent,
				ScheduledAt: time.Now().UTC(),
				Payload:     payload,
			})
		}
	}

	return nil
}

func (u *AdminUsecase) ApproveMosque(ctx context.Context, mosqueID, reviewerID uuid.UUID) error {
	verif, err := u.mosqueRepo.GetVerificationByMosqueID(ctx, mosqueID)
	if err == nil && verif != nil {
		return u.ApproveVerification(ctx, verif.ID, reviewerID)
	}
	note := "Disetujui langsung oleh admin pusat"
	verifID, _ := uuid.NewV7()
	dummyVerif := &domain.MosqueVerification{
		ID:            verifID,
		MosqueID:      mosqueID,
		SkDocumentURL: "private/kyc/sk-auto.pdf",
		Status:        domain.VerificationStatusApproved,
		ReviewedBy:    &reviewerID,
		ReviewNote:    &note,
	}
	_ = u.mosqueRepo.UpsertVerification(ctx, dummyVerif)
	return u.mosqueRepo.UpdateStatus(ctx, mosqueID, domain.MosqueStatusVerified)
}

func (u *AdminUsecase) RejectVerification(ctx context.Context, verifID, reviewerID uuid.UUID, reviewNote string) error {
	if strings.TrimSpace(reviewNote) == "" {
		return domain.NewAppError(400, "NOTE_REQUIRED", "Alasan penolakan (review_note) wajib diisi saat menolak verifikasi")
	}

	verif, err := u.mosqueRepo.GetVerificationByID(ctx, verifID)
	if err != nil {
		return err
	}

	if err := u.mosqueRepo.UpdateVerificationStatus(ctx, verifID, domain.VerificationStatusRejected, reviewerID, &reviewNote); err != nil {
		return err
	}

	// Send in-app notification with rejection reason
	members, _ := u.mosqueRepo.ListMembers(ctx, verif.MosqueID)
	for _, m := range members {
		if m.MemberRole == domain.MemberRoleOwner {
			notifID, _ := uuid.NewV7()
			payload, _ := json.Marshal(map[string]interface{}{
				"mosque_id": verif.MosqueID,
				"reason":    reviewNote,
				"title":     "Pengajuan KYC Ditolak",
				"message":   fmt.Sprintf("Pengajuan verifikasi masjid Anda ditolak: %s", reviewNote),
			})
			_ = u.notifRepo.Create(ctx, &domain.Notification{
				ID:          notifID,
				UserID:      m.UserID,
				Channel:     "in_app",
				Template:    "kyc_rejected",
				Status:      domain.NotificationStatusSent,
				ScheduledAt: time.Now().UTC(),
				Payload:     payload,
			})
		}
	}

	return nil
}

func (u *AdminUsecase) ListWebhooks(ctx context.Context, status, provider *string) ([]domain.WebhookEvent, error) {
	return u.donationRepo.ListWebhookEvents(ctx, status, provider)
}

func (u *AdminUsecase) ReplayWebhook(ctx context.Context, id uuid.UUID) error {
	event, err := u.donationRepo.GetWebhookEventByID(ctx, id)
	if err != nil {
		return err
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return err
	}

	return u.donationUc.ProcessWebhookSettlement(ctx, event, payload)
}

func (u *AdminUsecase) SuspendMosque(ctx context.Context, mosqueID, adminID uuid.UUID) error {
	return u.mosqueRepo.UpdateStatus(ctx, mosqueID, domain.MosqueStatusSuspended)
}

func (u *AdminUsecase) ListEventsForModeration(ctx context.Context) ([]domain.Event, error) {
	events, _, err := u.eventRepo.List(ctx, domain.EventFilter{Limit: 100, IncludeRemoved: true})
	return events, err
}

func (u *AdminUsecase) ModerateEvent(ctx context.Context, eventID, adminID uuid.UUID, status domain.ModerationStatus) error {
	return u.eventRepo.UpdateModerationStatus(ctx, eventID, status)
}

func (u *AdminUsecase) ListMosques(ctx context.Context, filter domain.MosqueFilter) ([]domain.Mosque, error) {
	return u.mosqueRepo.List(ctx, filter)
}

func (u *AdminUsecase) UnsuspendMosque(ctx context.Context, mosqueID, adminID uuid.UUID) error {
	mosque, err := u.mosqueRepo.GetByID(ctx, mosqueID)
	if err != nil {
		return err
	}
	if mosque.Status != domain.MosqueStatusSuspended {
		return domain.NewAppError(400, "INVALID_STATUS", "Masjid tidak dalam status suspended")
	}

	targetStatus := domain.MosqueStatusPending
	if verif, err := u.mosqueRepo.GetVerificationByMosqueID(ctx, mosqueID); err == nil && verif != nil && verif.Status == domain.VerificationStatusApproved {
		targetStatus = domain.MosqueStatusVerified
	}
	return u.mosqueRepo.UpdateStatus(ctx, mosqueID, targetStatus)
}

func (u *AdminUsecase) ListUsers(ctx context.Context, filter domain.UserFilter) ([]domain.User, error) {
	if u.userRepo == nil {
		return []domain.User{}, nil
	}
	return u.userRepo.List(ctx, filter)
}

func (u *AdminUsecase) UpdateUserStatus(ctx context.Context, userID uuid.UUID, status domain.UserStatus) error {
	if u.userRepo == nil {
		return domain.ErrInternal
	}
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.SystemRole == domain.SystemRoleSystem || user.SystemRole == domain.SystemRoleAdmin {
		return domain.NewAppError(403, "FORBIDDEN", "Status akun admin/sistem tidak dapat diubah melalui endpoint ini")
	}
	return u.userRepo.UpdateStatus(ctx, userID, status)
}

func (u *AdminUsecase) GetPlatformStats(ctx context.Context) (map[string]interface{}, error) {
	allMosques, _ := u.mosqueRepo.List(ctx, domain.MosqueFilter{Limit: 1000})
	var mosqueVerified, mosquePending, mosqueSuspended int
	for _, m := range allMosques {
		switch m.Status {
		case domain.MosqueStatusVerified:
			mosqueVerified++
		case domain.MosqueStatusPending:
			mosquePending++
		case domain.MosqueStatusSuspended:
			mosqueSuspended++
		}
	}

	pendingStatus := domain.VerificationStatusSubmitted
	pendingVerifs, _ := u.mosqueRepo.ListVerifications(ctx, &pendingStatus)

	var totalUsers, activeUsers, blockedUsers int
	if u.userRepo != nil {
		users, _ := u.userRepo.List(ctx, domain.UserFilter{Limit: 1000})
		totalUsers = len(users)
		for _, usr := range users {
			if usr.Status == domain.UserStatusBlocked {
				blockedUsers++
			} else {
				activeUsers++
			}
		}
	}

	events, _, _ := u.eventRepo.List(ctx, domain.EventFilter{Limit: 1000, IncludeRemoved: true})
	txs, _ := u.donationRepo.ListPaymentTransactions(ctx, 1000, 0)
	var totalDonationGross int64
	for _, tx := range txs {
		totalDonationGross += tx.GrossAmount
	}

	return map[string]interface{}{
		"mosques": map[string]int{
			"total":     len(allMosques),
			"verified":  mosqueVerified,
			"pending":   mosquePending,
			"suspended": mosqueSuspended,
		},
		"verifications_pending": len(pendingVerifs),
		"users": map[string]int{
			"total":   totalUsers,
			"active":  activeUsers,
			"blocked": blockedUsers,
		},
		"events_total":            len(events),
		"donations_tx_count":      len(txs),
		"donations_gross_total":   totalDonationGross,
	}, nil
}
