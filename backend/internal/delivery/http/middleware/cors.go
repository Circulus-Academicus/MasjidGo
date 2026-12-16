package middleware

import (
	"log"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

const (
	defaultLocalFrontendOrigin      = "http://localhost:3000"
	defaultProductionFrontendOrigin = "https://masjid-go-eight.vercel.app"
)

// NewCORS configures CORS using configured frontend origin(s) and environment variables
// (FRONTEND_URL, TAKMIR_URL, CORS_ORIGINS), defaulting to http://localhost:3000 or
// https://masjid-go-eight.vercel.app in production.
func NewCORS(allowedOrigins ...string) fiber.Handler {
	seen := make(map[string]struct{})
	var origins []string

	rawInputs := make([]string, 0, len(allowedOrigins)+3)
	rawInputs = append(rawInputs, allowedOrigins...)
	for _, envKey := range []string{"FRONTEND_URL", "TAKMIR_URL", "CORS_ORIGINS"} {
		if val := os.Getenv(envKey); val != "" {
			rawInputs = append(rawInputs, val)
		}
	}

	replacer := strings.NewReplacer(
		"[", "",
		"]", "",
		"|", ",",
		";", ",",
		"https://", ",https://",
		"http://", ",http://",
	)

	for _, raw := range rawInputs {
		normalized := replacer.Replace(raw)
		for _, part := range strings.Split(normalized, ",") {
			origin := strings.TrimSpace(part)
			origin = strings.Trim(origin, `"'`)
			origin = strings.TrimRight(origin, "/")
			if origin == "" {
				continue
			}
			if _, exists := seen[origin]; !exists {
				seen[origin] = struct{}{}
				origins = append(origins, origin)
			}
		}
	}

	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		if _, hasWildcard := seen["*"]; !hasWildcard {
			if _, exists := seen[defaultProductionFrontendOrigin]; !exists {
				seen[defaultProductionFrontendOrigin] = struct{}{}
				origins = append(origins, defaultProductionFrontendOrigin)
			}
		}
	}

	if len(origins) == 0 {
		origins = append(origins, defaultLocalFrontendOrigin)
	}

	allowOrigins := strings.Join(origins, ",")
	log.Printf("CORS configured with AllowOrigins: %s", allowOrigins)

	return cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,Idempotency-Key,X-Captcha-Token,X-Callback-Token,X-Callback-Signature,X-Gateway-Provider,X-Event-Id",
		ExposeHeaders:    "Content-Length,Idempotency-Key",
		AllowCredentials: allowOrigins != "*",
	})
}
