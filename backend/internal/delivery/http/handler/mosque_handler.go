package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
)

type MosqueHandler struct {
	mosqueUc *usecase.MosqueUsecase
}

func NewMosqueHandler(mosqueUc *usecase.MosqueUsecase) *MosqueHandler {
	return &MosqueHandler{mosqueUc: mosqueUc}
}

func (h *MosqueHandler) CreateMosque(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	var req domain.CreateMosqueRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data masjid tidak valid", err.Error())
	}

	mosque, err := h.mosqueUc.CreateMosque(c.Context(), userID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, mosque)
}

func (h *MosqueHandler) GetMosque(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	mosque, err := h.mosqueUc.GetMosqueByID(c.Context(), id)
	if err != nil {
		return err
	}

	return response.OK(c, mosque)
}

func (h *MosqueHandler) UpdateMosque(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	var req domain.UpdateMosqueRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	mosque, err := h.mosqueUc.UpdateMosque(c.Context(), id, &req)
	if err != nil {
		return err
	}

	return response.OK(c, mosque)
}

func (h *MosqueHandler) ListMosques(c *fiber.Ctx) error {
	filter := domain.MosqueFilter{}

	if latStr := c.Query("lat"); latStr != "" {
		if lat, err := strconv.ParseFloat(latStr, 64); err == nil {
			filter.Lat = &lat
		}
	}
	if lngStr := c.Query("lng"); lngStr != "" {
		if lng, err := strconv.ParseFloat(lngStr, 64); err == nil {
			filter.Lng = &lng
		}
	}
	if radiusStr := c.Query("radius_km"); radiusStr != "" {
		if r, err := strconv.ParseFloat(radiusStr, 64); err == nil {
			filter.RadiusKM = &r
		}
	}
	if q := c.Query("q"); q != "" {
		filter.Search = &q
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = l
		}
	}

	mosques, err := h.mosqueUc.ListMosques(c.Context(), filter)
	if err != nil {
		return err
	}

	return response.OK(c, mosques)
}

// Members
func (h *MosqueHandler) InviteMember(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	var req domain.MemberInviteRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data undangan tidak valid", err.Error())
	}

	member, err := h.mosqueUc.InviteMember(c.Context(), mosqueID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, member)
}

func (h *MosqueHandler) ListMembers(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	members, err := h.mosqueUc.ListMembers(c.Context(), mosqueID)
	if err != nil {
		return err
	}

	return response.OK(c, members)
}

func (h *MosqueHandler) RemoveMember(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	userIDStr := c.Params("user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID pengguna tidak valid")
	}

	if err := h.mosqueUc.RemoveMember(c.Context(), mosqueID, userID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Pengurus berhasil dihapus"})
}

// Verification KYC
func (h *MosqueHandler) SubmitVerification(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	var req domain.VerificationRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data verifikasi tidak valid", err.Error())
	}

	verif, err := h.mosqueUc.SubmitVerification(c.Context(), mosqueID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, verif)
}

func (h *MosqueHandler) GetVerification(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	verif, err := h.mosqueUc.GetVerification(c.Context(), mosqueID)
	if err != nil {
		return err
	}

	return response.OK(c, verif)
}

