package handler

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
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

type DonationHandler struct {
	donationUc   *usecase.DonationUsecase
	donationRepo domain.DonationRepository
	mosqueRepo   domain.MosqueRepository
	store        storage.Storage
}

func NewDonationHandler(
	donationUc *usecase.DonationUsecase,
	donationRepo domain.DonationRepository,
	mosqueRepo domain.MosqueRepository,
) *DonationHandler {
	return NewDonationHandlerWithStorage(donationUc, donationRepo, mosqueRepo, storage.NewLocalStorage("./uploads"))
}

func NewDonationHandlerWithStorage(
	donationUc *usecase.DonationUsecase,
	donationRepo domain.DonationRepository,
	mosqueRepo domain.MosqueRepository,
	store storage.Storage,
) *DonationHandler {
	if store == nil {
		store = storage.NewLocalStorage("./uploads")
	}
	return &DonationHandler{
		donationUc:   donationUc,
		donationRepo: donationRepo,
		mosqueRepo:   mosqueRepo,
		store:        store,
	}
}

func (h *DonationHandler) CreateDonation(c *fiber.Ctx) error {
	idempotencyKey := strings.TrimSpace(c.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		return response.Error(c, fiber.StatusBadRequest, "IDEMPOTENCY_KEY_REQUIRED", "Header Idempotency-Key wajib disertakan pada permintaan donasi")
	}

	var userID *uuid.UUID
	if val := c.Locals("userID"); val != nil {
		u := val.(uuid.UUID)
		userID = &u
	}

	var req domain.CreateDonationRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if req.CaptchaToken == "" {
		req.CaptchaToken = strings.TrimSpace(c.Get("X-Captcha-Token"))
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data donasi tidak valid", err.Error())
	}

	res, err := h.donationUc.CreateDonation(c.Context(), userID, idempotencyKey, &req)
	if err != nil {
		return err
	}

	return response.Created(c, res)
}

func (h *DonationHandler) GetDonation(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID donasi tidak valid")
	}

	donation, err := h.donationUc.GetDonation(c.Context(), id)
	if err != nil {
		return err
	}

	return response.OK(c, donation)
}

func (h *DonationHandler) SimulateDonation(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID donasi tidak valid")
	}

	donation, err := h.donationUc.SimulateDonation(c.Context(), id)
	if err != nil {
		return err
	}

	return response.OK(c, donation)
}

func (h *DonationHandler) GetDonationByIdempotencyKey(c *fiber.Ctx) error {
	key := c.Params("idempotency_key")
	if key == "" {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Parameter idempotency_key diperlukan")
	}

	donation, err := h.donationUc.GetDonationByIdempotencyKey(c.Context(), key)
	if err != nil {
		return err
	}

	return response.OK(c, donation)
}

// Payment Webhook
func (h *DonationHandler) HandlePaymentWebhook(c *fiber.Ctx) error {
	rawBody := c.Body()
	if len(rawBody) == 0 {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Body webhook kosong")
	}

	signature := c.Get("X-Callback-Signature")
	callbackToken := c.Get("x-callback-token")
	provider := c.Get("X-Gateway-Provider")
	eventID := c.Get("X-Event-Id")

	isNew, err := h.donationUc.HandlePaymentWebhook(c.Context(), rawBody, signature, callbackToken, provider, eventID)
	if err != nil {
		return err
	}

	statusMsg := "Webhook duplicate ignored"
	if isNew {
		statusMsg = "Webhook received and processing"
	}

	return response.OK(c, fiber.Map{
		"status":  "ok",
		"message": statusMsg,
	})
}

func (h *DonationHandler) resolveCampaignCoverURL(ctx context.Context, camp *domain.DonationCampaign) {
	if camp == nil || camp.CoverImageURL == nil || *camp.CoverImageURL == "" {
		return
	}
	raw := *camp.CoverImageURL
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return
	}
	if h.store != nil && h.store.IsS3() {
		if presigned, err := h.store.PresignGetURL(ctx, raw, 1*time.Hour); err == nil && presigned != "" {
			camp.CoverImageURL = &presigned
		}
		return
	}
	if !strings.HasPrefix(raw, "/uploads/") {
		localURL := "/uploads/" + strings.TrimPrefix(raw, "/")
		camp.CoverImageURL = &localURL
	}
}

func (h *DonationHandler) pickCampaignCoverFile(c *fiber.Ctx) *multipart.FileHeader {
	for _, field := range []string{"file", "cover", "image"} {
		if fh, err := c.FormFile(field); err == nil && fh != nil {
			return fh
		}
	}
	return nil
}

func (h *DonationHandler) uploadCampaignCoverFile(
	ctx context.Context,
	campID uuid.UUID,
	fileHeader *multipart.FileHeader,
) (string, int, string, string, error) {
	if fileHeader.Size > 5*1024*1024 {
		return "", fiber.StatusBadRequest, "FILE_TOO_LARGE", "Ukuran foto maksimal 5 MB", fmt.Errorf("file too large")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	var contentType string
	switch ext {
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".png":
		contentType = "image/png"
	case ".webp":
		contentType = "image/webp"
	default:
		return "", fiber.StatusBadRequest, "INVALID_FILE_TYPE", "Format foto harus JPG, PNG, atau WebP", fmt.Errorf("invalid file type")
	}

	f, err := fileHeader.Open()
	if err != nil {
		return "", fiber.StatusInternalServerError, "UPLOAD_ERROR", "Gagal membaca berkas unggahan: "+err.Error(), err
	}
	defer f.Close()

	fileName := fmt.Sprintf("cover_%d%s", time.Now().UnixNano(), ext)
	relPath := filepath.ToSlash(filepath.Join("public", "donation-campaigns", campID.String(), fileName))

	storedPath, err := h.store.Upload(ctx, relPath, f, fileHeader.Size, contentType)
	if err != nil {
		return "", fiber.StatusInternalServerError, "UPLOAD_ERROR", "Gagal mengunggah foto sampul kampanye: "+err.Error(), err
	}
	return storedPath, 0, "", "", nil
}

// Donation Campaigns (Takmir)
func (h *DonationHandler) CreateCampaign(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	// Verify mosque status is verified (Blueprint: butuh status verified)
	mosque, err := h.mosqueRepo.GetByID(c.Context(), mosqueID)
	if err != nil {
		return domain.ErrNotFound
	}
	if mosque.Status != domain.MosqueStatusVerified {
		return domain.ErrMosqueNotVerified
	}

	var req domain.CreateDonationCampaignRequest
	var fileHeader *multipart.FileHeader
	isMultipart := strings.Contains(strings.ToLower(c.Get("Content-Type")), "multipart/form-data")
	if isMultipart {
		req.Title = strings.TrimSpace(c.FormValue("title"))
		targetStr := strings.TrimSpace(c.FormValue("target_amount"))
		if targetStr != "" {
			parsedTarget, parseErr := strconv.ParseInt(targetStr, 10, 64)
			if parseErr != nil {
				return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format target_amount tidak valid")
			}
			req.TargetAmount = parsedTarget
		}
		fileHeader = h.pickCampaignCoverFile(c)
	} else {
		if err := c.BodyParser(&req); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
		}
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data kampanye donasi tidak valid", err.Error())
	}

	campID, err := uuid.NewV7()
	if err != nil {
		return err
	}

	var coverImageURL *string
	if fileHeader != nil {
		storedPath, statusCode, errCode, errMsg, uploadErr := h.uploadCampaignCoverFile(c.Context(), campID, fileHeader)
		if uploadErr != nil {
			return response.Error(c, statusCode, errCode, errMsg)
		}
		coverImageURL = &storedPath
	}

	campaign := &domain.DonationCampaign{
		ID:              campID,
		MosqueID:        mosqueID,
		Title:           req.Title,
		TargetAmount:    req.TargetAmount,
		CollectedAmount: 0,
		Status:          domain.DonationCampaignStatusActive,
		CoverImageURL:   coverImageURL,
	}

	if err := h.donationRepo.CreateCampaign(c.Context(), campaign); err != nil {
		return err
	}

	h.resolveCampaignCoverURL(c.Context(), campaign)
	return response.Created(c, campaign)
}

func (h *DonationHandler) ListCampaigns(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	campaigns, err := h.donationRepo.ListCampaigns(c.Context(), mosqueID)
	if err != nil {
		return err
	}

	for i := range campaigns {
		h.resolveCampaignCoverURL(c.Context(), &campaigns[i])
	}

	return response.OK(c, campaigns)
}

func (h *DonationHandler) ListUserDonations(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	donations, err := h.donationUc.ListUserDonations(c.Context(), userID)
	if err != nil {
		return err
	}

	return response.OK(c, donations)
}

func (h *DonationHandler) ListPublicCampaigns(c *fiber.Ctx) error {
	limit := 20
	if lStr := c.Query("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			limit = l
		}
	}
	offset := 0
	if oStr := c.Query("offset"); oStr != "" {
		if o, err := strconv.Atoi(oStr); err == nil && o >= 0 {
			offset = o
		}
	}

	campaigns, err := h.donationRepo.ListPublicCampaigns(c.Context(), limit, offset)
	if err != nil {
		return err
	}

	for i := range campaigns {
		h.resolveCampaignCoverURL(c.Context(), &campaigns[i])
	}

	return response.OK(c, campaigns)
}

func (h *DonationHandler) UpdateCampaign(c *fiber.Ctx) error {
	mosqueID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}
	campID, err := uuid.Parse(c.Params("cid"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID kampanye donasi tidak valid")
	}

	camp, err := h.donationRepo.GetCampaignByID(c.Context(), campID)
	if err != nil {
		return err
	}
	if camp.MosqueID != mosqueID {
		return domain.ErrForbidden
	}

	var req domain.UpdateDonationCampaignRequest
	var fileHeader *multipart.FileHeader
	isMultipart := strings.Contains(strings.ToLower(c.Get("Content-Type")), "multipart/form-data")
	if isMultipart {
		if title := strings.TrimSpace(c.FormValue("title")); title != "" {
			req.Title = &title
		}
		if targetStr := strings.TrimSpace(c.FormValue("target_amount")); targetStr != "" {
			parsedTarget, parseErr := strconv.ParseInt(targetStr, 10, 64)
			if parseErr != nil {
				return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format target_amount tidak valid")
			}
			req.TargetAmount = &parsedTarget
		}
		if statusStr := strings.TrimSpace(c.FormValue("status")); statusStr != "" {
			s := domain.DonationCampaignStatus(statusStr)
			req.Status = &s
		}
		fileHeader = h.pickCampaignCoverFile(c)
	} else {
		if err := c.BodyParser(&req); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
		}
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data pembaruan kampanye tidak valid", err.Error())
	}

	if req.Title != nil && *req.Title != "" {
		camp.Title = *req.Title
	}
	if req.TargetAmount != nil {
		camp.TargetAmount = *req.TargetAmount
	}
	if req.Status != nil {
		if *req.Status == domain.DonationCampaignStatusActive {
			mosque, err := h.mosqueRepo.GetByID(c.Context(), mosqueID)
			if err != nil {
				return domain.ErrNotFound
			}
			if mosque.Status != domain.MosqueStatusVerified {
				return domain.ErrMosqueNotVerified
			}
		}
		camp.Status = *req.Status
	}
	if fileHeader != nil {
		storedPath, statusCode, errCode, errMsg, uploadErr := h.uploadCampaignCoverFile(c.Context(), camp.ID, fileHeader)
		if uploadErr != nil {
			return response.Error(c, statusCode, errCode, errMsg)
		}
		camp.CoverImageURL = &storedPath
	}

	if err := h.donationRepo.UpdateCampaign(c.Context(), camp); err != nil {
		return err
	}

	h.resolveCampaignCoverURL(c.Context(), camp)
	return response.OK(c, camp)
}

// UploadCampaignCover handles multipart/form-data cover image upload for a donation campaign.
func (h *DonationHandler) UploadCampaignCover(c *fiber.Ctx) error {
	mosqueID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}
	campID, err := uuid.Parse(c.Params("cid"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID kampanye donasi tidak valid")
	}

	camp, err := h.donationRepo.GetCampaignByID(c.Context(), campID)
	if err != nil {
		return err
	}
	if camp.MosqueID != mosqueID {
		return domain.ErrForbidden
	}

	fileHeader := h.pickCampaignCoverFile(c)
	if fileHeader == nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Berkas foto wajib diunggah pada field 'file'")
	}

	storedPath, statusCode, errCode, errMsg, uploadErr := h.uploadCampaignCoverFile(c.Context(), camp.ID, fileHeader)
	if uploadErr != nil {
		return response.Error(c, statusCode, errCode, errMsg)
	}

	camp.CoverImageURL = &storedPath
	if err := h.donationRepo.UpdateCampaign(c.Context(), camp); err != nil {
		return err
	}

	h.resolveCampaignCoverURL(c.Context(), camp)
	return response.OK(c, camp)
}

func (h *DonationHandler) ListMosqueDonations(c *fiber.Ctx) error {
	mosqueID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	limit := 50
	if lStr := c.Query("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			limit = l
		}
	}
	offset := 0
	if oStr := c.Query("offset"); oStr != "" {
		if o, err := strconv.Atoi(oStr); err == nil && o >= 0 {
			offset = o
		}
	}

	donations, err := h.donationRepo.ListMosqueDonations(c.Context(), mosqueID, limit, offset)
	if err != nil {
		return err
	}

	return response.OK(c, donations)
}
