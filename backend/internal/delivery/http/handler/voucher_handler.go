package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
)

type VoucherHandler struct {
	voucherUc *usecase.VoucherUsecase
}

func NewVoucherHandler(voucherUc *usecase.VoucherUsecase) *VoucherHandler {
	return &VoucherHandler{voucherUc: voucherUc}
}

func (h *VoucherHandler) CreateCampaign(c *fiber.Ctx) error {
	eventIDStr := c.Params("eid")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	var req domain.CreateVoucherCampaignRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data kampanye voucher tidak valid", err.Error())
	}

	campaign, err := h.voucherUc.CreateCampaign(c.Context(), eventID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, campaign)
}

// Flash Claim Engine
func (h *VoucherHandler) ClaimVoucher(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	campIDStr := c.Params("id")
	campID, err := uuid.Parse(campIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID kampanye voucher tidak valid")
	}

	res, err := h.voucherUc.FlashClaim(c.Context(), campID, userID)
	if err != nil {
		return err
	}

	return response.Created(c, res)
}

func (h *VoucherHandler) GetVoucherQR(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	claimIDStr := c.Params("id")
	claimID, err := uuid.Parse(claimIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID voucher tidak valid")
	}

	res, err := h.voucherUc.GetDynamicVoucherQR(c.Context(), claimID, userID)
	if err != nil {
		return err
	}

	return response.OK(c, res)
}

func (h *VoucherHandler) GetMeVouchers(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	vouchers, err := h.voucherUc.ListUserClaims(c.Context(), userID)
	if err != nil {
		return err
	}

	return response.OK(c, vouchers)
}
