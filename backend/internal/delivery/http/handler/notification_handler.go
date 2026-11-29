package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
)

type NotificationHandler struct {
	notifUc *usecase.NotificationUsecase
}

func NewNotificationHandler(notifUc *usecase.NotificationUsecase) *NotificationHandler {
	return &NotificationHandler{notifUc: notifUc}
}

func (h *NotificationHandler) GetNotifications(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	limit := 20
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	var cursor *string
	if cStr := c.Query("cursor"); cStr != "" {
		cursor = &cStr
	}

	res, nextCursor, err := h.notifUc.ListUserNotifications(c.Context(), userID, limit, cursor)
	if err != nil {
		return err
	}

	var meta *response.Meta
	if nextCursor != nil {
		meta = &response.Meta{NextCursor: nextCursor}
	}

	return response.OK(c, res, meta)
}

func (h *NotificationHandler) MarkAsRead(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	notifIDStr := c.Params("id")
	notifID, err := uuid.Parse(notifIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID notifikasi tidak valid")
	}

	if err := h.notifUc.MarkAsRead(c.Context(), notifID, userID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Notifikasi ditandai telah dibaca"})
}

func (h *NotificationHandler) MarkAllAsRead(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	if err := h.notifUc.MarkAllAsRead(c.Context(), userID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Semua notifikasi ditandai telah dibaca"})
}
