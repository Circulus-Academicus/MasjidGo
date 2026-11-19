package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
)

// RequireMosqueRole checks if the authenticated user has one of the allowed roles in the mosque
func RequireMosqueRole(mosqueRepo domain.MosqueRepository, allowedRoles ...domain.MemberRole) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userIDVal := c.Locals("userID")
		if userIDVal == nil {
			return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Sesi autentikasi diperlukan")
		}
		userID := userIDVal.(uuid.UUID)

		// System admin bypasses mosque membership check
		userRoleVal := c.Locals("userRole")
		if userRoleVal != nil && userRoleVal.(domain.SystemRole) == domain.SystemRoleAdmin {
			return c.Next()
		}

		mosqueIDStr := c.Params("id")
		if mosqueIDStr == "" {
			mosqueIDStr = c.Params("mosque_id")
		}
		if mosqueIDStr == "" {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Parameter id masjid diperlukan")
		}

		mosqueID, err := uuid.Parse(mosqueIDStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
		}

		member, err := mosqueRepo.GetMember(c.Context(), mosqueID, userID)
		if err != nil {
			return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Anda bukan anggota pengurus takmir masjid ini")
		}

		if len(allowedRoles) > 0 {
			allowed := false
			for _, r := range allowedRoles {
				if member.MemberRole == r {
					allowed = true
					break
				}
			}
			if !allowed {
				return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Peran Anda tidak memiliki izin untuk aksi ini")
			}
		}

		c.Locals("memberRole", member.MemberRole)
		return c.Next()
	}
}

// RequireAdmin ensures the user is a system admin
func RequireAdmin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRoleVal := c.Locals("userRole")
		if userRoleVal == nil || userRoleVal.(domain.SystemRole) != domain.SystemRoleAdmin {
			return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "Hanya administrator pusat yang dapat mengakses fitur ini")
		}
		return c.Next()
	}
}
