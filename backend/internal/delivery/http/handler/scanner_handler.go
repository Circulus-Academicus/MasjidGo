package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
)

type ScannerHandler struct {
	scannerUc *usecase.ScannerUsecase
}

func NewScannerHandler(scannerUc *usecase.ScannerUsecase) *ScannerHandler {
	return &ScannerHandler{scannerUc: scannerUc}
}

// Checkin: Standalone Tiket Kajian Scanner (POST /api/v1/scan/checkin)
func (h *ScannerHandler) Checkin(c *fiber.Ctx) error {
	var scannerUserID uuid.UUID
	if val := c.Locals("userID"); val != nil {
		scannerUserID = val.(uuid.UUID)
	}
	var scannerRole domain.SystemRole
	if val := c.Locals("userRole"); val != nil {
		scannerRole = val.(domain.SystemRole)
	}

	var req usecase.CheckinRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data check-in tidak valid", err.Error())
	}

	res, err := h.scannerUc.Checkin(c.Context(), scannerUserID, scannerRole, &req)
	if err != nil {
		return err
	}

	return response.OK(c, res)
}

// Redeem: Standalone Tiket Jumat Berkah Scanner (POST /api/v1/scan/redeem)
func (h *ScannerHandler) Redeem(c *fiber.Ctx) error {
	var scannerUserID uuid.UUID
	if val := c.Locals("userID"); val != nil {
		scannerUserID = val.(uuid.UUID)
	}
	var scannerRole domain.SystemRole
	if val := c.Locals("userRole"); val != nil {
		scannerRole = val.(domain.SystemRole)
	}

	var req usecase.RedeemRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data redeem tidak valid", err.Error())
	}

	res, err := h.scannerUc.Redeem(c.Context(), scannerUserID, scannerRole, &req)
	if err != nil {
		return err
	}

	return response.OK(c, res)
}
