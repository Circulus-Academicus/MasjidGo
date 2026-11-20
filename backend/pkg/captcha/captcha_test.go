package captcha

import (
	"errors"
	"testing"

	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

func TestVerifyToken(t *testing.T) {
	t.Setenv("CAPTCHA_ENABLED", "true")
	DefaultVerifier = NewVerifier()

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"empty token", "", true},
		{"whitespace token", "   ", true},
		{"invalid keyword", "invalid", true},
		{"fail keyword", "FAIL", true},
		{"valid simulated token", "valid-captcha-token", false},
		{"generic token", "cf-turnstile-token-12345", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := VerifyToken(tt.token)
			if (err != nil) != tt.wantErr {
				t.Errorf("VerifyToken() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, domain.ErrCaptchaInvalid) {
				t.Errorf("expected ErrCaptchaInvalid, got %v", err)
			}
		})
	}
}
