package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
)

// RequireIdempotencyKey checks for presence of Idempotency-Key header
func RequireIdempotencyKey() fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := strings.TrimSpace(c.Get("Idempotency-Key"))
		if key == "" {
			return response.Error(c, fiber.StatusBadRequest, "IDEMPOTENCY_KEY_REQUIRED", "Header Idempotency-Key wajib disertakan pada permintaan ini")
		}
		c.Locals("idempotencyKey", key)
		return c.Next()
	}
}
