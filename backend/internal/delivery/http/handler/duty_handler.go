package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
)

type DutyHandler struct {
	dutyUc *usecase.DutyUsecase
}

func NewDutyHandler(dutyUc *usecase.DutyUsecase) *DutyHandler {
	return &DutyHandler{dutyUc: dutyUc}
}

func (h *DutyHandler) SetDutyRosters(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	var req domain.SetDutyRostersRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data jadwal sholat tidak valid", err.Error())
	}

	if err := h.dutyUc.SetDutyRosters(c.Context(), mosqueID, req.Rosters); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Jadwal petugas sholat berhasil disimpan"})
}

func (h *DutyHandler) ListDutyRosters(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	rosters, err := h.dutyUc.ListDutyRosters(c.Context(), mosqueID, startDate, endDate)
	if err != nil {
		return err
	}

	return response.OK(c, rosters)
}

func (h *DutyHandler) RequestSwap(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	rosterIDStr := c.Params("id")
	rosterID, err := uuid.Parse(rosterIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID jadwal tidak valid")
	}

	var req domain.CreateDutySwapRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data permohonan tukar tidak valid", err.Error())
	}

	swap, err := h.dutyUc.RequestSwap(c.Context(), rosterID, userID, req.ToUserID)
	if err != nil {
		return err
	}

	return response.Created(c, swap)
}

func (h *DutyHandler) ProcessSwapDecision(c *fiber.Ctx) error {
	swapIDStr := c.Params("id")
	swapID, err := uuid.Parse(swapIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID tukar jadwal tidak valid")
	}

	var req domain.UpdateDutySwapRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data keputusan tukar tidak valid", err.Error())
	}

	if err := h.dutyUc.ProcessSwapDecision(c.Context(), swapID, req.Status); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Keputusan tukar jadwal berhasil diproses"})
}

func (h *DutyHandler) ListSwaps(c *fiber.Ctx) error {
	mosqueID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	swaps, err := h.dutyUc.ListSwapsByMosque(c.Context(), mosqueID)
	if err != nil {
		return err
	}

	return response.OK(c, swaps)
}
