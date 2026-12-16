package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kelompok-k04/masjidgo-backend/docs"
)

const scalarDocsHTML = `<!doctype html>
<html lang="id">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>MasjidGo API Documentation</title>
  </head>
  <body>
    <script
      id="api-reference"
      data-url="/openapi.yaml"
    ></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>
`

// DocsHandler serves the embedded OpenAPI specification and Scalar UI.
type DocsHandler struct{}

// NewDocsHandler creates a new DocsHandler instance.
func NewDocsHandler() *DocsHandler {
	return &DocsHandler{}
}

// ServeOpenAPISpec serves the embedded OpenAPI 3.0.3 YAML specification.
func (h *DocsHandler) ServeOpenAPISpec(c *fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, "application/yaml")
	return c.Send(docs.OpenAPISpec)
}

// ServeScalarUI serves the interactive Scalar API Reference HTML page.
func (h *DocsHandler) ServeScalarUI(c *fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	return c.SendString(scalarDocsHTML)
}
