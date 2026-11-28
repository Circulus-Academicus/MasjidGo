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
) *AdminUsecase {
	return &AdminUsecase{
		mosqueRepo:   mosqueRepo,
		donationRepo: donationRepo,
		donationUc:   donationUc,
		notifRepo:    notifRepo,
		eventRepo:    eventRepo,
	}
}

func (u *AdminUsecase) ListVerifications(ctx context.Context, status *domain.VerificationStatus) ([]domain.MosqueVerification, error) {
	return u.mosqueRepo.ListVerifications(ctx, status)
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
