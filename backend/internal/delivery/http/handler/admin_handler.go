package handler

import (
	"context"
	"mime"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/storage"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
)

type AdminHandler struct {
	adminUc *usecase.AdminUsecase
	store   storage.Storage
}

func NewAdminHandler(adminUc *usecase.AdminUsecase, store ...storage.Storage) *AdminHandler {
	var st storage.Storage
	if len(store) > 0 && store[0] != nil {
		st = store[0]
	} else {
		st = storage.NewLocalStorage("./uploads")
	}
	return &AdminHandler{
		adminUc: adminUc,
		store:   st,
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

	for i := range verifs {
		h.enrichVerificationDocument(c.Context(), &verifs[i])
	}

	return response.OK(c, verifs)
}

func (h *AdminHandler) GetVerification(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID verifikasi tidak valid")
	}

	verif, err := h.adminUc.GetVerificationByID(c.Context(), id)
	if err != nil {
		return err
	}

	h.enrichVerificationDocument(c.Context(), verif)
	return response.OK(c, verif)
}

func (h *AdminHandler) enrichVerificationDocument(ctx context.Context, v *domain.MosqueVerification) {
	if v == nil || strings.TrimSpace(v.SkDocumentURL) == "" {
		return
	}

	raw := strings.TrimSpace(v.SkDocumentURL)
	ext, contentType := detectDocumentType(raw)
	v.DocumentExt = ext
	v.DocumentContentType = contentType

	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		v.DocumentURL = raw
		return
	}

	if h.store != nil && h.store.IsS3() {
		if presigned, err := h.store.PresignGetURL(ctx, raw, 30*time.Minute); err == nil && presigned != "" {
			v.DocumentURL = presigned
		}
	}
}

func detectDocumentType(rawPath string) (string, string) {
	cleanPath := rawPath
	if parsed, err := url.Parse(rawPath); err == nil && parsed.Path != "" {
		cleanPath = parsed.Path
	}

	ext := strings.ToLower(path.Ext(cleanPath))
	switch ext {
	case ".pdf":
		return ext, "application/pdf"
	case ".jpg", ".jpeg":
		return ext, "image/jpeg"
	case ".png":
		return ext, "image/png"
	case ".webp":
		return ext, "image/webp"
	}

	if ext != "" {
		if ct := mime.TypeByExtension(ext); ct != "" {
			return ext, ct
		}
	}
	return ext, "application/octet-stream"
}

func (h *AdminHandler) DownloadVerificationDocument(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID verifikasi tidak valid")
	}

	verif, err := h.adminUc.GetVerificationByID(c.Context(), id)
	if err != nil {
		return err
	}

	return servePrivateDocument(c, h.store, verif.SkDocumentURL)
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

func (h *AdminHandler) ListMosques(c *fiber.Ctx) error {
	filter := domain.MosqueFilter{}
	if s := c.Query("status"); s != "" {
		st := domain.MosqueStatus(s)
		filter.Status = &st
	}
	if q := c.Query("q"); q != "" {
		filter.Search = &q
	}
	if lStr := c.Query("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			filter.Limit = l
		}
	}
	if oStr := c.Query("offset"); oStr != "" {
		if o, err := strconv.Atoi(oStr); err == nil && o >= 0 {
			filter.Offset = o
		}
	}

	mosques, err := h.adminUc.ListMosques(c.Context(), filter)
	if err != nil {
		return err
	}
	return response.OK(c, mosques)
}

func (h *AdminHandler) UnsuspendMosque(c *fiber.Ctx) error {
	adminID := c.Locals("userID").(uuid.UUID)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	if err := h.adminUc.UnsuspendMosque(c.Context(), id, adminID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Masjid berhasil diaktifkan kembali"})
}

func (h *AdminHandler) ListUsers(c *fiber.Ctx) error {
	filter := domain.UserFilter{}
	if q := c.Query("q"); q != "" {
		filter.Search = &q
	}
	if r := c.Query("role"); r != "" {
		role := domain.SystemRole(r)
		filter.Role = &role
	}
	if s := c.Query("status"); s != "" {
		st := domain.UserStatus(s)
		filter.Status = &st
	}
	if lStr := c.Query("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			filter.Limit = l
		}
	}
	if oStr := c.Query("offset"); oStr != "" {
		if o, err := strconv.Atoi(oStr); err == nil && o >= 0 {
			filter.Offset = o
		}
	}

	users, err := h.adminUc.ListUsers(c.Context(), filter)
	if err != nil {
		return err
	}
	return response.OK(c, users)
}

func (h *AdminHandler) UpdateUserStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID pengguna tidak valid")
	}

	var req domain.UpdateUserStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}
	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data status pengguna tidak valid", err.Error())
	}

	if err := h.adminUc.UpdateUserStatus(c.Context(), id, req.Status); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Status pengguna berhasil diperbarui"})
}

func (h *AdminHandler) GetStats(c *fiber.Ctx) error {
	stats, err := h.adminUc.GetPlatformStats(c.Context())
	if err != nil {
		return err
	}
	return response.OK(c, stats)
}
