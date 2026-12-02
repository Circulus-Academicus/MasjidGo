package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestNewCORS(t *testing.T) {
	tests := []struct {
		name           string
		allowedOrigins []string
		requestOrigin  string
		wantAllowed    string
	}{
		{
			name:           "bracketed pipe-separated duplicate origins",
			allowedOrigins: []string{"[https://masjid-go-eight.vercel.app|https://masjid-go-eight.vercel.app]"},
			requestOrigin:  "https://masjid-go-eight.vercel.app",
			wantAllowed:    "https://masjid-go-eight.vercel.app",
		},
		{
			name:           "concatenated origins without separator",
			allowedOrigins: []string{"https://masjid-go-eight.vercel.apphttps://masjid-go-eight.vercel.apphttp://localhost:3000"},
			requestOrigin:  "http://localhost:3000",
			wantAllowed:    "http://localhost:3000",
		},
		{
			name:           "mixed separators whitespace trailing slash and quotes",
			allowedOrigins: []string{` "https://a.example.com/" | 'https://b.example.com' , https://a.example.com `},
			requestOrigin:  "https://b.example.com",
			wantAllowed:    "https://b.example.com",
		},
		{
			name:           "empty falls back to localhost",
			allowedOrigins: []string{"[]", " | , "},
			requestOrigin:  "http://localhost:3000",
			wantAllowed:    "http://localhost:3000",
		},
		{
			name:           "wildcard origin",
			allowedOrigins: []string{"*"},
			requestOrigin:  "https://any.example.com",
			wantAllowed:    "*",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			app.Use(NewCORS(tt.allowedOrigins...))
			app.Get("/health", func(c *fiber.Ctx) error {
				return c.SendStatus(fiber.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			req.Header.Set("Origin", tt.requestOrigin)

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			defer resp.Body.Close()

			got := resp.Header.Get("Access-Control-Allow-Origin")
			if got != tt.wantAllowed {
				t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, tt.wantAllowed)
			}
		})
	}
}
