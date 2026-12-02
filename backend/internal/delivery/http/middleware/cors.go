package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// NewCORS configures CORS using configured frontend origin(s), defaulting to http://localhost:3000.
func NewCORS(allowedOrigins ...string) fiber.Handler {
	seen := make(map[string]struct{})
	var origins []string

	replacer := strings.NewReplacer(
		"[", "",
		"]", "",
		"|", ",",
		"https://", ",https://",
		"http://", ",http://",
	)

	for _, raw := range allowedOrigins {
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

	if len(origins) == 0 {
		origins = append(origins, "http://localhost:3000")
	}

	allowOrigins := strings.Join(origins, ",")

	return cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,Idempotency-Key,X-Captcha-Token",
		ExposeHeaders:    "Content-Length,Idempotency-Key",
		AllowCredentials: allowOrigins != "*",
	})
}
