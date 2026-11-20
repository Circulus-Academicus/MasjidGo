package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

type NotificationUsecase struct {
	notifRepo domain.NotificationRepository
	dutyRepo  domain.DutyRepository
}

func NewNotificationUsecase(notifRepo domain.NotificationRepository, dutyRepo domain.DutyRepository) *NotificationUsecase {
	return &NotificationUsecase{
		notifRepo: notifRepo,
		dutyRepo:  dutyRepo,
	}
}

func (u *NotificationUsecase) ListUserNotifications(ctx context.Context, userID uuid.UUID, limit int, cursor *string) (*domain.NotificationListResponse, *string, error) {
	notifs, unreadCount, nextCursor, err := u.notifRepo.ListByUser(ctx, userID, limit, cursor)
	if err != nil {
		return nil, nil, err
	}

	return &domain.NotificationListResponse{
		Notifications: notifs,
		UnreadCount:   unreadCount,
	}, nextCursor, nil
}

func (u *NotificationUsecase) MarkAsRead(ctx context.Context, id, userID uuid.UUID) error {
	return u.notifRepo.MarkAsRead(ctx, id, userID, time.Now().UTC())
}

func (u *NotificationUsecase) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	return u.notifRepo.MarkAllAsRead(ctx, userID, time.Now().UTC())
}

// ProcessQueuedNotifications processes scheduled notifications
func (u *NotificationUsecase) ProcessQueuedNotifications(ctx context.Context) (int, error) {
	now := time.Now().UTC()
	pending, err := u.notifRepo.GetPendingQueued(ctx, now, 100)
	if err != nil {
		return 0, err
	}

	processedCount := 0
	for _, n := range pending {
		if err := u.notifRepo.UpdateStatus(ctx, n.ID, domain.NotificationStatusSent); err == nil {
			processedCount++
		}
	}

	return processedCount, nil
}

// GenerateDutyReminders generates H-1 in-app reminders for upcoming duty rosters
func (u *NotificationUsecase) GenerateDutyReminders(ctx context.Context) (int, error) {
	tomorrow := time.Now().UTC().Add(24 * time.Hour).Format("2006-01-02")
	rosters, err := u.dutyRepo.GetRostersByDate(ctx, tomorrow)
	if err != nil {
		return 0, err
	}

	createdCount := 0
	for _, r := range rosters {
		// Check if reminder already created
		exists, err := u.notifRepo.ExistsDutyReminder(ctx, r.UserID, r.DutyDate, string(r.Duty), string(r.Prayer))
		if err != nil || exists {
			continue
		}

		notifID, _ := uuid.NewV7()
		mosqueName := "Masjid"
		if r.Mosque != nil {
			mosqueName = r.Mosque.Name
		}

		payloadBytes, _ := json.Marshal(map[string]interface{}{
			"roster_id":   r.ID,
			"duty":        r.Duty,
			"prayer":      r.Prayer,
			"duty_date":   r.DutyDate,
			"mosque_name": mosqueName,
			"message":     fmt.Sprintf("Pengingat: Besok (%s) jadwal Anda sebagai %s sholat %s di %s.", r.DutyDate, r.Duty, r.Prayer, mosqueName),
		})

		notif := &domain.Notification{
			ID:          notifID,
			UserID:      r.UserID,
			Channel:     "in_app",
			Template:    "duty_reminder",
			Status:      domain.NotificationStatusQueued,
			ScheduledAt: time.Now().UTC(),
			Payload:     payloadBytes,
		}

		if err := u.notifRepo.Create(ctx, notif); err == nil {
			createdCount++
		}
	}

	return createdCount, nil
}
