package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
)

type AdminHandler struct {
	adminUc *usecase.AdminUsecase
}

func NewAdminHandler(adminUc *usecase.AdminUsecase) *AdminHandler {
	return &AdminHandler{
		adminUc: adminUc,
	}
}

func (h *AdminHandler) ListVerifications(c *fiber.Ctx) error {
	var status *domain.VerificationStatus
	if s := c.Query("status"); s != "" {
		st := domain.VerificationStatus(s)
		status = &st
	}

	verifs, err := h.adminUc.ListVerifications(c.Context(), status)
	if err != nil {
		return err
	}

	return response.OK(c, verifs)
}

func (h *AdminHandler) ApproveVerification(c *fiber.Ctx) error {
	reviewerID := c.Locals("userID").(uuid.UUID)
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID verifikasi tidak valid")
	}

	if err := h.adminUc.ApproveVerification(c.Context(), id, reviewerID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Verifikasi masjid berhasil disetujui"})
}

func (h *AdminHandler) ApproveMosque(c *fiber.Ctx) error {
	reviewerID := c.Locals("userID").(uuid.UUID)
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	if err := h.adminUc.ApproveMosque(c.Context(), id, reviewerID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Verifikasi masjid berhasil disetujui"})
}

func (h *AdminHandler) RejectVerification(c *fiber.Ctx) error {
	reviewerID := c.Locals("userID").(uuid.UUID)
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID verifikasi tidak valid")
	}

	var req domain.VerificationReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	note := ""
	if req.ReviewNote != nil {
		note = *req.ReviewNote
	}

	if err := h.adminUc.RejectVerification(c.Context(), id, reviewerID, note); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Verifikasi masjid telah ditolak"})
}

func (h *AdminHandler) ListWebhooks(c *fiber.Ctx) error {
	var status *string
	if s := c.Query("status"); s != "" {
		status = &s
	}
	var provider *string
	if p := c.Query("provider"); p != "" {
		provider = &p
	}

	events, err := h.adminUc.ListWebhooks(c.Context(), status, provider)
	if err != nil {
		return err
	}

	return response.OK(c, events)
}

func (h *AdminHandler) ReplayWebhook(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID webhook tidak valid")
	}

	if err := h.adminUc.ReplayWebhook(c.Context(), id); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Webhook berhasil diproses ulang"})
}

func (h *AdminHandler) SuspendMosque(c *fiber.Ctx) error {
	adminID := c.Locals("userID").(uuid.UUID)
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	if err := h.adminUc.SuspendMosque(c.Context(), id, adminID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Masjid berhasil dibekukan (suspended)"})
}

// Moderation
func (h *AdminHandler) ListEventsForModeration(c *fiber.Ctx) error {
	events, err := h.adminUc.ListEventsForModeration(c.Context())
	if err != nil {
		return err
	}
	return response.OK(c, events)
}

func (h *AdminHandler) FlagEvent(c *fiber.Ctx) error {
	adminID := c.Locals("userID").(uuid.UUID)
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	if err := h.adminUc.ModerateEvent(c.Context(), id, adminID, domain.ModerationStatusFlagged); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Acara ditandai (flagged)"})
}

func (h *AdminHandler) RemoveEvent(c *fiber.Ctx) error {
	adminID := c.Locals("userID").(uuid.UUID)
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	if err := h.adminUc.ModerateEvent(c.Context(), id, adminID, domain.ModerationStatusRemoved); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Acara dihapus dari publik (removed)"})
}

func (h *AdminHandler) RestoreEvent(c *fiber.Ctx) error {
	adminID := c.Locals("userID").(uuid.UUID)
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	if err := h.adminUc.ModerateEvent(c.Context(), id, adminID, domain.ModerationStatusOk); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Acara dipulihkan (ok)"})
}
