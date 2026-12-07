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
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	var eventID *uuid.UUID
	eidStr := c.Params("eid")
	if eidStr != "" {
		eid, err := uuid.Parse(eidStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
		}
		eventID = &eid
	}

	var req domain.CreateVoucherCampaignRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if eventID != nil {
		req.EventID = eventID
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data kampanye voucher tidak valid", err.Error())
	}

	campaign, err := h.voucherUc.CreateCampaign(c.Context(), mosqueID, eventID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, campaign)
}

func (h *VoucherHandler) UpdateCampaign(c *fiber.Ctx) error {
	mosqueID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}
	campID, err := uuid.Parse(c.Params("cid"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID kampanye voucher tidak valid")
	}

	var req domain.UpdateVoucherCampaignRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}
	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data pembaruan kampanye voucher tidak valid", err.Error())
	}

	camp, err := h.voucherUc.UpdateCampaign(c.Context(), mosqueID, campID, &req)
	if err != nil {
		return err
	}

	return response.OK(c, camp)
}

func (h *VoucherHandler) ListMosqueCampaigns(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	isAdmin := false
	if role, ok := c.Locals("userRole").(domain.SystemRole); ok && role == domain.SystemRoleAdmin {
		isAdmin = true
	}
	isMember := false
	if !isAdmin {
		if uid, ok := c.Locals("userID").(uuid.UUID); ok {
			isMember = h.voucherUc.IsMosqueMember(c.Context(), mosqueID, uid)
		}
	}

	var campaigns []domain.VoucherCampaign
	if isAdmin || isMember {
		campaigns, err = h.voucherUc.ListCampaignsByMosque(c.Context(), mosqueID)
	} else {
		campaigns, err = h.voucherUc.ListPublicCampaignsByMosque(c.Context(), mosqueID)
	}
	if err != nil {
		return err
	}

	return response.OK(c, campaigns)
}

// Flash Claim Engine
func (h *VoucherHandler) ClaimVoucher(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	campIDStr := c.Params("id")
	var campID uuid.UUID
	var err error

	if campIDStr != "" {
		campID, err = uuid.Parse(campIDStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID kampanye voucher tidak valid")
		}
	} else {
		var body struct {
			CampaignID uuid.UUID `json:"campaign_id"`
		}
		if err := c.BodyParser(&body); err != nil || body.CampaignID == uuid.Nil {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "campaign_id diperlukan dalam body request")
		}
		campID = body.CampaignID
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
