package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
)

type AuthHandler struct {
	authUc *usecase.AuthUsecase
}

func NewAuthHandler(authUc *usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{authUc: authUc}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req domain.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	// Fallback captcha token from header
	if req.CaptchaToken == "" {
		req.CaptchaToken = strings.TrimSpace(c.Get("X-Captcha-Token"))
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data pendaftaran tidak valid", err.Error())
	}

	res, err := h.authUc.Register(c.Context(), &req)
	if err != nil {
		return err
	}

	return response.Created(c, res)
}

func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	token := strings.TrimSpace(c.Query("token"))

	if token == "" {
		var req domain.VerifyEmailRequest
		_ = c.BodyParser(&req)
		token = strings.TrimSpace(req.Token)
	}

	if token == "" {
		return domain.ErrVerificationTokenInvalid
	}

	res, err := h.authUc.VerifyEmail(c.Context(), token)
	if err != nil {
		return err
	}

	return response.OK(c, res)
}

func (h *AuthHandler) ResendVerification(c *fiber.Ctx) error {
	var req domain.ResendVerificationRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if req.CaptchaToken == "" {
		req.CaptchaToken = strings.TrimSpace(c.Get("X-Captcha-Token"))
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data permintaan tidak valid", err.Error())
	}

	if err := h.authUc.ResendVerification(c.Context(), &req); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{
		"message": "Email aktivasi telah dikirim ulang",
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req domain.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if req.CaptchaToken == "" {
		req.CaptchaToken = strings.TrimSpace(c.Get("X-Captcha-Token"))
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data login tidak valid", err.Error())
	}

	res, err := h.authUc.Login(c.Context(), &req)
	if err != nil {
		return err
	}

	return response.OK(c, res)
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req domain.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	res, err := h.authUc.RefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return err
	}

	return response.OK(c, res)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var accessToken string
	authHeader := c.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			accessToken = strings.TrimSpace(parts[1])
		}
	}

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if len(c.Body()) > 0 {
		_ = c.BodyParser(&req)
	}

	if err := h.authUc.Logout(c.Context(), accessToken, req.RefreshToken); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{"message": "Sesi berhasil ditutup"})
}

func (h *AuthHandler) GetMe(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	user, err := h.authUc.GetProfile(c.Context(), userID)
	if err != nil {
		return err
	}
	return response.OK(c, user)
}

func (h *AuthHandler) UpdateMe(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	var req domain.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data pembaruan profil tidak valid", err.Error())
	}

	user, err := h.authUc.UpdateProfile(c.Context(), userID, &req)
	if err != nil {
		return err
	}

	return response.OK(c, user)
}

func (h *AuthHandler) GetMeMosques(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	mosques, err := h.authUc.GetUserMosques(c.Context(), userID)
	if err != nil {
		return err
	}
	return response.OK(c, mosques)
}

func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	var req domain.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data kata sandi tidak valid", err.Error())
	}

	if err := h.authUc.ChangePassword(c.Context(), userID, &req); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{
		"message": "Kata sandi berhasil diperbarui",
	})
}

func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	var req domain.ForgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Format email tidak valid", err.Error())
	}

	devToken, err := h.authUc.ForgotPassword(c.Context(), &req)
	if err != nil {
		return err
	}

	res := fiber.Map{
		"message": "Jika email terdaftar, tautan reset kata sandi telah dikirim",
	}
	if devToken != "" {
		res["dev_token"] = devToken
	}

	return response.OK(c, res)
}

func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	var req domain.ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "Format payload JSON tidak valid")
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data reset kata sandi tidak valid", err.Error())
	}

	if err := h.authUc.ResetPassword(c.Context(), &req); err != nil {
		return err
	}

	return response.OK(c, fiber.Map{
		"message": "Kata sandi berhasil diatur ulang",
	})
}
