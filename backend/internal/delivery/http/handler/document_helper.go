package handler

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/storage"
)

// servePrivateDocument streams a private document from the configured storage backend
// (S3 or local UPLOAD_DIR), or returns a short-lived presigned URL if ?presign=true in S3 mode.
func servePrivateDocument(c *fiber.Ctx, store storage.Storage, relPath string) error {
	if relPath == "" {
		return response.Error(c, fiber.StatusNotFound, "DOCUMENT_NOT_FOUND", "Dokumen verifikasi tidak ditemukan")
	}

	if c.Query("presign") == "true" && store.IsS3() {
		url, err := store.PresignGetURL(c.Context(), relPath, 15*time.Minute)
		if err != nil {
			return response.Error(c, fiber.StatusInternalServerError, "STORAGE_ERROR", "Gagal membuat tautan unduhan sementara: "+err.Error())
		}
		return response.OK(c, fiber.Map{
			"url":        url,
			"expires_in": 900,
		})
	}

	reader, contentType, size, err := store.Open(c.Context(), relPath)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return response.Error(c, fiber.StatusNotFound, "DOCUMENT_NOT_FOUND", "Berkas dokumen tidak ditemukan di penyimpanan")
		}
		if errors.Is(err, storage.ErrInvalidPath) {
			return response.Error(c, fiber.StatusBadRequest, "INVALID_PATH", "Path dokumen tidak valid")
		}
		return response.Error(c, fiber.StatusInternalServerError, "STORAGE_ERROR", "Gagal membaca dokumen: "+err.Error())
	}

	filename := filepath.Base(relPath)
	c.Set("Content-Type", contentType)
	c.Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	if size > 0 {
		return c.SendStream(reader, int(size))
	}
	return c.SendStream(reader)
}
