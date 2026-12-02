package middleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestNewCORS_EnvAndProductionFallback(t *testing.T) {
	t.Run("reads FRONTEND_URL, TAKMIR_URL, CORS_ORIGINS and logs AllowOrigins", func(t *testing.T) {
		t.Setenv("APP_ENV", "staging")
		t.Setenv("FRONTEND_URL", "[https://masjid-go-eight.vercel.app|https://frontend.example.com]")
		t.Setenv("TAKMIR_URL", "https://takmir.example.com/")
		t.Setenv("CORS_ORIGINS", "https://extra.example.com|https://frontend.example.com")

		var logBuf bytes.Buffer
		prevWriter := log.Writer()
		log.SetOutput(&logBuf)
		t.Cleanup(func() { log.SetOutput(prevWriter) })

		app := fiber.New()
		app.Use(NewCORS())
		app.Get("/health", func(c *fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})

		for _, origin := range []string{
			"https://masjid-go-eight.vercel.app",
			"https://frontend.example.com",
			"https://takmir.example.com",
			"https://extra.example.com",
		} {
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			req.Header.Set("Origin", origin)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			resp.Body.Close()

			if got := resp.Header.Get("Access-Control-Allow-Origin"); got != origin {
				t.Fatalf("origin %q: Access-Control-Allow-Origin = %q, want %q", origin, got, origin)
			}
		}

		wantLog := "CORS configured with AllowOrigins: https://masjid-go-eight.vercel.app,https://frontend.example.com,https://takmir.example.com,https://extra.example.com"
		if !strings.Contains(logBuf.String(), wantLog) {
			t.Fatalf("log output %q does not contain %q", logBuf.String(), wantLog)
		}
	})

	t.Run("production fallback includes vercel origin even when localhost default is passed", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("FRONTEND_URL", "")
		t.Setenv("TAKMIR_URL", "")
		t.Setenv("CORS_ORIGINS", "")

		app := fiber.New()
		app.Use(NewCORS("http://localhost:3000"))
		app.Get("/health", func(c *fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.Header.Set("Origin", "https://masjid-go-eight.vercel.app")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://masjid-go-eight.vercel.app" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "https://masjid-go-eight.vercel.app")
		}
	})
}
