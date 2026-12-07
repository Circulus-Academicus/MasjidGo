package domain

import (
	"errors"
	"fmt"
)

type AppError struct {
	Code       string      `json:"code"`
	Message    string      `json:"message"`
	HTTPStatus int         `json:"-"`
	Details    interface{} `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func NewAppError(status int, code, message string, details ...interface{}) *AppError {
	var detailData interface{} = nil
	if len(details) > 0 {
		detailData = details[0]
	}
	return &AppError{
		HTTPStatus: status,
		Code:       code,
		Message:    message,
		Details:    detailData,
	}
}

// Common domain errors
var (
	ErrUserNotFound             = NewAppError(404, "USER_NOT_FOUND", "Pengguna belum terdaftar")
	ErrNotFound                 = NewAppError(404, "NOT_FOUND", "Data tidak ditemukan")
	ErrUnauthorized             = NewAppError(401, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir")
	ErrForbidden                = NewAppError(403, "FORBIDDEN", "Anda tidak memiliki akses ke sumber daya ini")
	ErrBadRequest               = NewAppError(400, "BAD_REQUEST", "Permintaan tidak valid")
	ErrConflict                 = NewAppError(409, "CONFLICT", "Data sudah ada atau terjadi konflik")
	ErrQuotaExhausted           = NewAppError(409, "QUOTA_EXHAUSTED", "Kuota voucher telah habis")
	ErrAlreadyClaimed           = NewAppError(409, "ALREADY_CLAIMED", "Anda sudah mengklaim voucher pada kampanye ini")
	ErrQRInvalid                = NewAppError(422, "QR_INVALID", "QR code tidak valid atau tanda tangan keliru")
	ErrQRExpired                = NewAppError(410, "QR_EXPIRED", "QR code telah kedaluwarsa")
	ErrAlreadyRedeemed          = NewAppError(409, "ALREADY_REDEEMED", "Voucher sudah digunakan sebelumnya")
	ErrAlreadyCheckedIn         = NewAppError(409, "ALREADY_CHECKED_IN", "Jamaah sudah melakukan check-in")
	ErrIdempotencyConflict      = NewAppError(409, "IDEMPOTENCY_CONFLICT", "Permintaan duplikat sedang diproses")
	ErrInternal                 = NewAppError(500, "INTERNAL_SERVER_ERROR", "Terjadi kesalahan internal pada server")
	ErrEmailNotVerified         = NewAppError(403, "EMAIL_NOT_VERIFIED", "Akun belum mengklik tautan verifikasi email")
	ErrVerificationTokenInvalid = NewAppError(400, "VERIFICATION_TOKEN_INVALID", "Tautan aktivasi email tidak valid atau sudah kedaluwarsa")
	ErrCaptchaInvalid           = NewAppError(400, "CAPTCHA_INVALID", "Validasi token CAPTCHA gagal")
	ErrMosqueNotVerified        = NewAppError(403, "MOSQUE_NOT_VERIFIED", "Masjid harus terverifikasi KYC terlebih dahulu")
	ErrRateLimited              = NewAppError(429, "RATE_LIMITED", "Melebihi batas frekuensi permintaan")
	ErrExcelValidationError     = NewAppError(422, "EXCEL_VALIDATION_ERROR", "Data file Excel tidak valid")
)

func IsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
