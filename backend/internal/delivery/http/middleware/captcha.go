package middleware

import (
	"encoding/json"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/kelompok-k04/masjidgo-backend/pkg/captcha"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
)

// CaptchaMiddleware verifies CAPTCHA token for public routes
func CaptchaMiddleware() fiber.Handler {
	verifier := captcha.NewVerifier()

	return func(c *fiber.Ctx) error {
		// 1. Read token from header
		token := strings.TrimSpace(c.Get("X-Captcha-Token"))

		// 2. If not found in header, attempt to parse from JSON body
		if token == "" && len(c.Body()) > 0 {
			var bodyMap map[string]interface{}
			if err := json.Unmarshal(c.Body(), &bodyMap); err == nil {
				if val, ok := bodyMap["captcha_token"].(string); ok {
					token = strings.TrimSpace(val)
				}
			}
		}

		remoteIP := c.IP()
		if err := verifier.VerifyToken(c.Context(), token, remoteIP); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "CAPTCHA_INVALID", "Token CAPTCHA tidak valid atau belum diisi")
		}

		return c.Next()
	}
}
