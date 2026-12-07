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

type EventHandler struct {
	eventUc *usecase.EventUsecase
}

func NewEventHandler(eventUc *usecase.EventUsecase) *EventHandler {
	return &EventHandler{eventUc: eventUc}
}

func (h *EventHandler) CreateEvent(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	var req domain.CreateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data kajian tidak valid", err.Error())
	}

	event, err := h.eventUc.CreateEvent(c.Context(), mosqueID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, event)
}

func (h *EventHandler) UpdateEvent(c *fiber.Ctx) error {
	eventIDStr := c.Params("eid")
	if eventIDStr == "" {
		eventIDStr = c.Params("id")
	}
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	var req domain.UpdateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	event, err := h.eventUc.UpdateEvent(c.Context(), eventID, &req)
	if err != nil {
		return err
	}

	return response.OK(c, event)
}

func (h *EventHandler) DeleteEvent(c *fiber.Ctx) error {
	mosqueID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}
	eventID, err := uuid.Parse(c.Params("eid"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	if err := h.eventUc.DeleteEvent(c.Context(), mosqueID, eventID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Kajian berhasil dibatalkan/dihapus"})
}

func (h *EventHandler) ListEventRegistrations(c *fiber.Ctx) error {
	mosqueID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}
	eventID, err := uuid.Parse(c.Params("eid"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	regs, err := h.eventUc.ListEventRegistrations(c.Context(), mosqueID, eventID)
	if err != nil {
		return err
	}

	return response.OK(c, regs)
}

func (h *EventHandler) GetEvent(c *fiber.Ctx) error {
	eventIDStr := c.Params("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	event, err := h.eventUc.GetEvent(c.Context(), eventID)
	if err != nil {
		return err
	}

	if event.Mosque != nil && event.Mosque.Status != domain.MosqueStatusVerified {
		isAdmin := false
		if role, ok := c.Locals("userRole").(domain.SystemRole); ok && role == domain.SystemRoleAdmin {
			isAdmin = true
		}
		isMember := false
		if !isAdmin {
			if uid, ok := c.Locals("userID").(uuid.UUID); ok {
				isMember = h.eventUc.IsMosqueMember(c.Context(), event.MosqueID, uid)
			}
		}
		if !isAdmin && !isMember {
			return domain.ErrNotFound
		}
	}

	return response.OK(c, event)
}

func (h *EventHandler) ListEvents(c *fiber.Ctx) error {
	filter := domain.EventFilter{}

	if mosqueIDStr := c.Query("mosque_id"); mosqueIDStr != "" {
		if mID, err := uuid.Parse(mosqueIDStr); err == nil {
			filter.MosqueID = &mID
		}
	}
	if statusStr := c.Query("status"); statusStr != "" {
		s := domain.EventStatus(statusStr)
		filter.Status = &s
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = l
		}
	}
	if cursor := c.Query("cursor"); cursor != "" {
		filter.Cursor = &cursor
	}

	if filter.MosqueID == nil {
		filter.VerifiedMosqueOnly = true
	} else {
		isAdmin := false
		if role, ok := c.Locals("userRole").(domain.SystemRole); ok && role == domain.SystemRoleAdmin {
			isAdmin = true
		}
		isMember := false
		if !isAdmin {
			if uid, ok := c.Locals("userID").(uuid.UUID); ok {
				isMember = h.eventUc.IsMosqueMember(c.Context(), *filter.MosqueID, uid)
			}
		}
		if !isAdmin && !isMember {
			filter.VerifiedMosqueOnly = true
		}
	}

	events, nextCursor, err := h.eventUc.ListEvents(c.Context(), filter)
	if err != nil {
		return err
	}

	var meta *response.Meta
	if nextCursor != nil {
		meta = &response.Meta{NextCursor: nextCursor}
	}

	return response.OK(c, events, meta)
}

// RSVP Registration
func (h *EventHandler) RegisterEvent(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	eventIDStr := c.Params("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	reg, err := h.eventUc.RegisterEvent(c.Context(), eventID, userID)
	if err != nil {
		return err
	}

	return response.Created(c, reg)
}

func (h *EventHandler) CancelRegistration(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	eventIDStr := c.Params("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID acara tidak valid")
	}

	if err := h.eventUc.CancelRegistration(c.Context(), eventID, userID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Pendaftaran berhasil dibatalkan"})
}

func (h *EventHandler) GetTicketQR(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	regIDStr := c.Params("id")
	regID, err := uuid.Parse(regIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID tiket tidak valid")
	}

	res, err := h.eventUc.GetDynamicTicketQR(c.Context(), regID, userID)
	if err != nil {
		return err
	}

	return response.OK(c, res)
}

func (h *EventHandler) GetMeTickets(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	tickets, err := h.eventUc.ListUserRegistrations(c.Context(), userID)
	if err != nil {
		return err
	}

	return response.OK(c, tickets)
}
