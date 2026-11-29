package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
)

func CustomErrorHandler(c *fiber.Ctx, err error) error {
	// Check if domain AppError
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return response.Error(c, appErr.HTTPStatus, appErr.Code, appErr.Message, appErr.Details)
	}

	// Check if Fiber error
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		code := "HTTP_ERROR"
		switch fiberErr.Code {
		case fiber.StatusNotFound:
			code = "ROUTE_NOT_FOUND"
		case fiber.StatusMethodNotAllowed:
			code = "METHOD_NOT_ALLOWED"
		case fiber.StatusBadRequest:
			code = "BAD_REQUEST"
		}
		return response.Error(c, fiberErr.Code, code, fiberErr.Message)
	}

	// Default internal error
	return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Terjadi kesalahan internal pada server")
}
