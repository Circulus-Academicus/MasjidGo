package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/kelompok-k04/masjidgo-backend/internal/delivery/http/middleware"
)

func TestDocsHandler_RoutesAndCORS(t *testing.T) {
	app := fiber.New()
	app.Use(middleware.NewCORS("http://localhost:3000", "http://localhost:8080"))

	docsHandler := NewDocsHandler()
	app.Get("/openapi.yaml", docsHandler.ServeOpenAPISpec)
	app.Get("/docs", docsHandler.ServeScalarUI)
	app.Post("/api/v1/auth/login", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	t.Run("GET /openapi.yaml returns embedded YAML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if gotCT := resp.Header.Get("Content-Type"); gotCT != "application/yaml" {
			t.Fatalf("Content-Type = %q, want %q", gotCT, "application/yaml")
		}
		body, _ := io.ReadAll(resp.Body)
		if !strings.Contains(string(body), "openapi: 3.0.3") {
			t.Fatalf("expected OpenAPI 3.0.3 header in /openapi.yaml")
		}
	})

	t.Run("GET /docs returns Scalar HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/docs", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if gotCT := resp.Header.Get("Content-Type"); !strings.Contains(gotCT, "text/html") {
			t.Fatalf("Content-Type = %q, want text/html", gotCT)
		}
		body, _ := io.ReadAll(resp.Body)
		html := string(body)
		if !strings.Contains(html, "https://cdn.jsdelivr.net/npm/@scalar/api-reference") {
			t.Fatalf("expected Scalar CDN script in /docs HTML")
		}
		if !strings.Contains(html, `data-url="/openapi.yaml"`) {
			t.Fatalf("expected data-url=\"/openapi.yaml\" in /docs HTML")
		}
	})

	t.Run("CORS allows Try it out from http://localhost:8080", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
		req.Header.Set("Origin", "http://localhost:8080")
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "Authorization,Content-Type,X-Callback-Token")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		defer resp.Body.Close()

		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:8080" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "http://localhost:8080")
		}
		if gotHeaders := resp.Header.Get("Access-Control-Allow-Headers"); !strings.Contains(gotHeaders, "X-Callback-Token") {
			t.Fatalf("Access-Control-Allow-Headers = %q, expected X-Callback-Token", gotHeaders)
		}
	})
}
