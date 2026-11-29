package handler

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
)

type MosqueHandler struct {
	mosqueUc  *usecase.MosqueUsecase
	uploadDir string
}

func NewMosqueHandler(mosqueUc *usecase.MosqueUsecase, uploadDir ...string) *MosqueHandler {
	dir := "./uploads"
	if len(uploadDir) > 0 && uploadDir[0] != "" {
		dir = uploadDir[0]
	}
	return &MosqueHandler{
		mosqueUc:  mosqueUc,
		uploadDir: dir,
	}
}

func (h *MosqueHandler) saveBase64File(dataURI string) (string, error) {
	parts := strings.SplitN(dataURI, ",", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("format Data URI Base64 tidak valid")
	}

	header := parts[0]
	b64Data := parts[1]

	ext := ".pdf"
	if strings.Contains(header, "image/jpeg") || strings.Contains(header, "image/jpg") {
		ext = ".jpg"
	} else if strings.Contains(header, "image/png") {
		ext = ".png"
	}

	data, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return "", err
	}

	dir := filepath.Join(h.uploadDir, "private", "kyc")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	fileName := fmt.Sprintf("sk_%d%s", time.Now().UnixNano(), ext)
	filePath := filepath.Join(dir, fileName)

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return "", err
	}

	return filepath.ToSlash(filepath.Join("private", "kyc", fileName)), nil
}

// UploadFile handles multipart/form-data file uploads for KYC and documents
func (h *MosqueHandler) UploadFile(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		fileHeader, err = c.FormFile("document")
	}
	if err != nil {
		fileHeader, err = c.FormFile("sk_document")
	}
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Berkas file wajib diunggah pada field 'file'")
	}

	if fileHeader.Size > 5*1024*1024 {
		return response.Error(c, fiber.StatusBadRequest, "FILE_TOO_LARGE", "Ukuran berkas maksimal 5 MB")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if ext != ".pdf" && ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_FILE_TYPE", "Format berkas harus PDF, JPG, atau PNG")
	}

	dir := filepath.Join(h.uploadDir, "private", "kyc")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "UPLOAD_ERROR", "Gagal menyiapkan direktori penyimpanan berkas")
	}

	cleanOriginal := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, fileHeader.Filename)

	savedName := fmt.Sprintf("sk_%d_%s", time.Now().UnixNano(), cleanOriginal)
	destPath := filepath.Join(dir, savedName)

	if err := c.SaveFile(fileHeader, destPath); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "UPLOAD_ERROR", "Gagal menyimpan berkas di server: "+err.Error())
	}

	relPath := filepath.ToSlash(filepath.Join("private", "kyc", savedName))
	staticURL := "/uploads/" + relPath

	return response.OK(c, fiber.Map{
		"path":      relPath,
		"url":       staticURL,
		"file_name": fileHeader.Filename,
	})
}

func (h *MosqueHandler) CreateMosque(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	var req domain.CreateMosqueRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	// Handle Base64 Data URI if sent in SkDocumentURL during onboarding
	if req.SkDocumentURL != nil && strings.HasPrefix(*req.SkDocumentURL, "data:") {
		savedRelPath, err := h.saveBase64File(*req.SkDocumentURL)
		if err == nil {
			req.SkDocumentURL = &savedRelPath
		}
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data masjid tidak valid", err.Error())
	}

	mosque, err := h.mosqueUc.CreateMosque(c.Context(), userID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, mosque)
}

func (h *MosqueHandler) GetMosque(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	mosque, err := h.mosqueUc.GetMosqueByID(c.Context(), id)
	if err != nil {
		return err
	}

	return response.OK(c, mosque)
}

func (h *MosqueHandler) UpdateMosque(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	var req domain.UpdateMosqueRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	mosque, err := h.mosqueUc.UpdateMosque(c.Context(), id, &req)
	if err != nil {
		return err
	}

	return response.OK(c, mosque)
}

func (h *MosqueHandler) ListMosques(c *fiber.Ctx) error {
	filter := domain.MosqueFilter{}

	if latStr := c.Query("lat"); latStr != "" {
		if lat, err := strconv.ParseFloat(latStr, 64); err == nil {
			filter.Lat = &lat
		}
	}
	if lngStr := c.Query("lng"); lngStr != "" {
		if lng, err := strconv.ParseFloat(lngStr, 64); err == nil {
			filter.Lng = &lng
		}
	}
	if radiusStr := c.Query("radius_km"); radiusStr != "" {
		if r, err := strconv.ParseFloat(radiusStr, 64); err == nil {
			filter.RadiusKM = &r
		}
	}
	if q := c.Query("q"); q != "" {
		filter.Search = &q
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = l
		}
	}

	mosques, err := h.mosqueUc.ListMosques(c.Context(), filter)
	if err != nil {
		return err
	}

	return response.OK(c, mosques)
}

// Members
func (h *MosqueHandler) InviteMember(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	var req domain.MemberInviteRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data undangan tidak valid", err.Error())
	}

	member, err := h.mosqueUc.InviteMember(c.Context(), mosqueID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, member)
}

func (h *MosqueHandler) ListMembers(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	members, err := h.mosqueUc.ListMembers(c.Context(), mosqueID)
	if err != nil {
		return err
	}

	return response.OK(c, members)
}

func (h *MosqueHandler) RemoveMember(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	userIDStr := c.Params("user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID pengguna tidak valid")
	}

	if err := h.mosqueUc.RemoveMember(c.Context(), mosqueID, userID); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Pengurus berhasil dihapus"})
}

func (h *MosqueHandler) UpdateMemberRole(c *fiber.Ctx) error {
	mosqueID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}
	userID, err := uuid.Parse(c.Params("user_id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID pengguna tidak valid")
	}

	var req domain.MemberRoleUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}
	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data peran pengurus tidak valid", err.Error())
	}

	if err := h.mosqueUc.UpdateMemberRole(c.Context(), mosqueID, userID, req.MemberRole); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Peran pengurus berhasil diperbarui"})
}

// Verification KYC
func (h *MosqueHandler) SubmitVerification(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	var req domain.VerificationRequest

	contentType := c.Get("Content-Type")
	if strings.Contains(contentType, "multipart/form-data") {
		req.DmiNumber = func() *string {
			v := strings.TrimSpace(c.FormValue("dmi_number"))
			if v == "" {
				return nil
			}
			return &v
		}()
		req.SkDocumentURL = strings.TrimSpace(c.FormValue("sk_document_url"))

		fileHeader, err := c.FormFile("file")
		if err != nil {
			fileHeader, _ = c.FormFile("sk_document")
		}
		if fileHeader != nil {
			if fileHeader.Size > 5*1024*1024 {
				return response.Error(c, fiber.StatusBadRequest, "FILE_TOO_LARGE", "Ukuran berkas maksimal 5 MB")
			}
			ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
			if ext != ".pdf" && ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
				return response.Error(c, fiber.StatusBadRequest, "INVALID_FILE_TYPE", "Format berkas harus PDF, JPG, atau PNG")
			}
			dir := filepath.Join(h.uploadDir, "private", "kyc")
			_ = os.MkdirAll(dir, 0755)
			cleanOriginal := strings.Map(func(r rune) rune {
				if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
					return r
				}
				return '_'
			}, fileHeader.Filename)
			savedName := fmt.Sprintf("sk_%d_%s", time.Now().UnixNano(), cleanOriginal)
			destPath := filepath.Join(dir, savedName)
			if err := c.SaveFile(fileHeader, destPath); err == nil {
				req.SkDocumentURL = filepath.ToSlash(filepath.Join("private", "kyc", savedName))
			}
		}
	} else {
		if err := c.BodyParser(&req); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
		}
	}

	// Handle Base64 Data URI if sent in JSON
	if strings.HasPrefix(req.SkDocumentURL, "data:") {
		savedRelPath, err := h.saveBase64File(req.SkDocumentURL)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "INVALID_FILE", "Gagal memproses berkas Base64: "+err.Error())
		}
		req.SkDocumentURL = savedRelPath
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data verifikasi tidak valid", err.Error())
	}

	verif, err := h.mosqueUc.SubmitVerification(c.Context(), mosqueID, &req)
	if err != nil {
		return err
	}

	return response.Created(c, verif)
}

func (h *MosqueHandler) GetVerification(c *fiber.Ctx) error {
	mosqueIDStr := c.Params("id")
	mosqueID, err := uuid.Parse(mosqueIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format ID masjid tidak valid")
	}

	verif, err := h.mosqueUc.GetVerification(c.Context(), mosqueID)
	if err != nil {
		return err
	}

	return response.OK(c, verif)
}

