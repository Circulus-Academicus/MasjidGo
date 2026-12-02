package middleware

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/config"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	redisRepo "github.com/kelompok-k04/masjidgo-backend/internal/repository/redis"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
)

type JWTClaims struct {
	UserID     string `json:"sub"`
	SystemRole string `json:"system_role"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	cfg   *config.Config
	redis *redisRepo.RedisClient
}

func NewJWTManager(cfg *config.Config, redisClient ...*redisRepo.RedisClient) *JWTManager {
	var r *redisRepo.RedisClient
	if len(redisClient) > 0 {
		r = redisClient[0]
	}
	return &JWTManager{cfg: cfg, redis: r}
}

func (j *JWTManager) GenerateTokens(user *domain.User) (string, string, int64, error) {
	if user.SystemRole == domain.SystemRoleSystem {
		return "", "", 0, errors.New("system account cannot generate user tokens")
	}

	now := time.Now()
	accessExpiry := now.Add(j.cfg.JWTAccessTTL)

	accessClaims := JWTClaims{
		UserID:     user.ID.String(),
		SystemRole: string(user.SystemRole),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			ExpiresAt: jwt.NewNumericDate(accessExpiry),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(j.cfg.JWTSecret))
	if err != nil {
		return "", "", 0, err
	}

	refreshExpiry := now.Add(j.cfg.JWTRefreshTTL)
	refreshClaims := JWTClaims{
		UserID:     user.ID.String(),
		SystemRole: string(user.SystemRole),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			ExpiresAt: jwt.NewNumericDate(refreshExpiry),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(j.cfg.JWTSecret))
	if err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, int64(j.cfg.JWTAccessTTL.Seconds()), nil
}

func (j *JWTManager) VerifyToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(j.cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	// Reject system account token
	if claims.SystemRole == string(domain.SystemRoleSystem) {
		return nil, errors.New("system user cannot be authenticated via JWT")
	}

	return claims, nil
}

// Protected middleware requires valid JWT token
func (j *JWTManager) Protected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Header Authorization tidak ditemukan")
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Format token harus 'Bearer <token>'")
		}

		claims, err := j.VerifyToken(parts[1])
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Token tidak valid atau telah kedaluwarsa")
		}

		if j.redis != nil {
			if blacklisted, err := j.redis.IsTokenBlacklisted(c.Context(), parts[1]); err == nil && blacklisted {
				return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Sesi telah berakhir atau token telah dicabut")
			}
		}

		uid, err := uuid.Parse(claims.UserID)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "User ID dalam token tidak valid")
		}

		c.Locals("userID", uid)
		c.Locals("userRole", domain.SystemRole(claims.SystemRole))

		return c.Next()
	}
}

// OptionalAuth middleware extracts JWT if present, but does not enforce it
func (j *JWTManager) OptionalAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
				blacklisted := false
				if j.redis != nil {
					if b, err := j.redis.IsTokenBlacklisted(c.Context(), parts[1]); err == nil && b {
						blacklisted = true
					}
				}
				if !blacklisted {
					if claims, err := j.VerifyToken(parts[1]); err == nil {
						if uid, err := uuid.Parse(claims.UserID); err == nil {
							c.Locals("userID", uid)
							c.Locals("userRole", domain.SystemRole(claims.SystemRole))
						}
					}
				}
			}
		}
		return c.Next()
	}
}
