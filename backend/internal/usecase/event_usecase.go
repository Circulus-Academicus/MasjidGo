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

type EventUsecase struct {
	eventRepo  domain.EventRepository
	mosqueRepo domain.MosqueRepository
	redis      *redisRepo.RedisClient
}

func NewEventUsecase(eventRepo domain.EventRepository, mosqueRepo domain.MosqueRepository, redis *redisRepo.RedisClient) *EventUsecase {
	return &EventUsecase{
		eventRepo:  eventRepo,
		mosqueRepo: mosqueRepo,
		redis:      redis,
	}
}

func (u *EventUsecase) IsMosqueMember(ctx context.Context, mosqueID, userID uuid.UUID) bool {
	if u.mosqueRepo == nil {
		return false
	}
	member, err := u.mosqueRepo.GetMember(ctx, mosqueID, userID)
	return err == nil && member != nil
}

func (u *EventUsecase) CreateEvent(ctx context.Context, mosqueID uuid.UUID, req *domain.CreateEventRequest) (*domain.Event, error) {
	if u.mosqueRepo != nil {
		mosque, err := u.mosqueRepo.GetByID(ctx, mosqueID)
		if err != nil {
			return nil, err
		}
		if mosque.Status != domain.MosqueStatusVerified {
			return nil, domain.ErrMosqueNotVerified
		}
	}

	eventID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	status := domain.EventStatusDraft
	if req.Status != "" {
		status = req.Status
	}

	event := &domain.Event{
		ID:               eventID,
		MosqueID:         mosqueID,
		Title:            req.Title,
		Speaker:          req.Speaker,
		StartsAt:         req.StartsAt,
		Quota:            req.Quota,
		Status:           status,
		ModerationStatus: domain.ModerationStatusOk,
	}

	if err := u.eventRepo.Create(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

func (u *EventUsecase) GetEvent(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	return u.eventRepo.GetByID(ctx, id)
}

func (u *EventUsecase) UpdateEvent(ctx context.Context, id uuid.UUID, req *domain.UpdateEventRequest) (*domain.Event, error) {
	event, err := u.eventRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		event.Title = *req.Title
	}
	if req.Speaker != nil {
		event.Speaker = *req.Speaker
	}
	if req.StartsAt != nil {
		event.StartsAt = *req.StartsAt
	}
	if req.Quota != nil {
		event.Quota = *req.Quota
	}
	if req.Status != nil {
		if *req.Status == domain.EventStatusPublished && u.mosqueRepo != nil {
			mosque, err := u.mosqueRepo.GetByID(ctx, event.MosqueID)
			if err != nil {
				return nil, err
			}
			if mosque.Status != domain.MosqueStatusVerified {
				return nil, domain.ErrMosqueNotVerified
			}
		}
		event.Status = *req.Status
	}

	if err := u.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

func (u *EventUsecase) ListEvents(ctx context.Context, filter domain.EventFilter) ([]domain.Event, *string, error) {
	return u.eventRepo.List(ctx, filter)
}

func (u *EventUsecase) DeleteEvent(ctx context.Context, mosqueID, eventID uuid.UUID) error {
	ev, err := u.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return err
	}
	if ev.MosqueID != mosqueID {
		return domain.ErrForbidden
	}
	return u.eventRepo.Delete(ctx, eventID)
}

func (u *EventUsecase) ListEventRegistrations(ctx context.Context, mosqueID, eventID uuid.UUID) ([]domain.EventRegistration, error) {
	ev, err := u.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if ev.MosqueID != mosqueID {
		return nil, domain.ErrForbidden
	}
	return u.eventRepo.ListRegistrationsByEvent(ctx, eventID)
}

// RSVP Registration
func (u *EventUsecase) RegisterEvent(ctx context.Context, eventID, userID uuid.UUID) (*domain.EventRegistration, error) {
	event, err := u.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	if event.Status != domain.EventStatusPublished {
		return nil, domain.NewAppError(400, "EVENT_NOT_PUBLISHED", "Pendaftaran untuk kajian ini belum dibuka")
	}

	// Check if already registered
	existing, _ := u.eventRepo.GetRegistrationByEventAndUser(ctx, eventID, userID)
	if existing != nil {
		if existing.Status != domain.RegistrationStatusCanceled {
			return existing, nil // Idempotent return existing
		}
	}

	// Check quota
	if event.RegisteredCount >= event.Quota {
		return nil, domain.NewAppError(409, "QUOTA_EXHAUSTED", "Kuota peserta kajian telah habis")
	}

	regID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	// Generate 64-char hex ticket_secret (32 random bytes)
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return nil, err
	}
	ticketSecret := hex.EncodeToString(secretBytes)

	reg := &domain.EventRegistration{
		ID:           regID,
		EventID:      eventID,
		UserID:       userID,
		TicketSecret: ticketSecret,
		Status:       domain.RegistrationStatusRegistered,
	}

	if err := u.eventRepo.CreateRegistration(ctx, reg); err != nil {
		return nil, err
	}

	// Cache ticket secret in Redis for fast HMAC lookups
	if u.redis != nil {
		_ = u.redis.SetTicketSecret(ctx, regID.String(), ticketSecret, 24*time.Hour)
	}

	return reg, nil
}

func (u *EventUsecase) CancelRegistration(ctx context.Context, eventID, userID uuid.UUID) error {
	reg, err := u.eventRepo.GetRegistrationByEventAndUser(ctx, eventID, userID)
	if err != nil {
		return err
	}

	if reg.Status == domain.RegistrationStatusCheckedIn {
		return domain.NewAppError(400, "CANNOT_CANCEL", "Tiket yang sudah check-in tidak dapat dibatalkan")
	}

	return u.eventRepo.UpdateRegistrationStatus(ctx, reg.ID, domain.RegistrationStatusCanceled, nil)
}

func (u *EventUsecase) GetDynamicTicketQR(ctx context.Context, regID, userID uuid.UUID) (*domain.DynamicQRResponse, error) {
	reg, err := u.eventRepo.GetRegistrationByID(ctx, regID)
	if err != nil {
		return nil, err
	}

	if reg.UserID != userID {
		return nil, domain.NewAppError(403, "FORBIDDEN", "Anda tidak memiliki akses ke tiket ini")
	}

	if reg.Status != domain.RegistrationStatusRegistered {
		return nil, domain.NewAppError(400, "INVALID_TICKET_STATUS", "Tiket tidak dalam status aktif")
	}

	token, window := hmac.GenerateDynamicToken(reg.ID.String(), reg.TicketSecret)

	// Ensure secret is cached in Redis
	if u.redis != nil {
		_ = u.redis.SetTicketSecret(ctx, reg.ID.String(), reg.TicketSecret, 24*time.Hour)
	}

	return &domain.DynamicQRResponse{
		Token:           token,
		Window:          window,
		ExpiresInSec:    30,
		RefreshInterval: 30,
	}, nil
}

func (u *EventUsecase) ListUserRegistrations(ctx context.Context, userID uuid.UUID) ([]domain.EventRegistration, error) {
	regs, err := u.eventRepo.ListUserRegistrations(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range regs {
		if regs[i].TicketSecret != "" {
			token, _ := hmac.GenerateDynamicToken(regs[i].ID.String(), regs[i].TicketSecret)
			regs[i].QRToken = token
		}
	}
	return regs, nil
}
