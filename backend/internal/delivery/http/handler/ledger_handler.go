package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/excel"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
)

type LedgerHandler struct {
	ledgerUc *usecase.LedgerUsecase
}

func NewLedgerHandler(ledgerUc *usecase.LedgerUsecase) *LedgerHandler {
	return &LedgerHandler{
		ledgerUc: ledgerUc,
	}
}

// DownloadTemplate serves the Excel spreadsheet template for bulk ledger import
func (h *LedgerHandler) DownloadTemplate(c *fiber.Ctx) error {
	bytes, err := excel.GenerateLedgerTemplate()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "TEMPLATE_ERROR", "Gagal membuat template buku kas")
	}

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", `attachment; filename="Template_Buku_Kas_MasjidGo.xlsx"`)
	return c.Send(bytes)
}

// ImportLedger receives a multipart Excel (.xlsx) file, validates it, and imports to ledger
func (h *LedgerHandler) ImportLedger(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Berkas file Excel (.xlsx) wajib diunggah pada field 'file'")
	}

	f, err := fileHeader.Open()
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Gagal membuka berkas yang diunggah")
	}
	defer f.Close()

	res, err := h.ledgerUc.ImportLedgerExcel(c.Context(), mosqueID, userID, f)
	if err != nil {
		return err
	}

	return response.Created(c, res)
}

func (h *LedgerHandler) CreateReversal(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	entryIDStr := c.Params("lid")
	entryID, err := uuid.Parse(entryIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID mutasi kas tidak valid")
	}

	var req domain.CreateReversalRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Catatan pembalik tidak valid", err.Error())
	}

	reversal, err := h.ledgerUc.CreateReversal(c.Context(), entryID, userID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, reversal)
}

func (h *LedgerHandler) ListEntries(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	filter := domain.LedgerFilter{
		MosqueID: mosqueID,
	}

	if start := c.Query("start_date"); start != "" {
		filter.StartDate = &start
	}
	if end := c.Query("end_date"); end != "" {
		filter.EndDate = &end
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = l
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			filter.Offset = o
		}
	}

	entries, summary, err := h.ledgerUc.ListEntries(c.Context(), filter)
	if err != nil {
		return err
	}

	return response.OK(c, fiber.Map{
		"entries": entries,
		"summary": summary,
	})
}

// Financial reports (Jumat, monthly, weekly, and PSAK for all verified mosques)
func (h *LedgerHandler) GetReports(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	period := c.Query("period", "monthly")
	date := c.Query("date")
	format := c.Query("format", "json")

	filter := domain.LedgerFilter{
		MosqueID: mosqueID,
	}

	entries, summary, err := h.ledgerUc.ListEntries(c.Context(), filter)
	if err != nil {
		return err
	}

	return response.OK(c, fiber.Map{
		"period":  period,
		"date":    date,
		"format":  format,
		"summary": summary,
		"entries": entries,
	})
}

func (h *LedgerHandler) GetPublicSummary(c *fiber.Ctx) error {
	mosqueID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	summary, err := h.ledgerUc.GetPublicSummary(c.Context(), mosqueID)
	if err != nil {
		return err
	}

	return response.OK(c, summary)
}
