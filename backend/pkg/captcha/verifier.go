package captcha

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

type Verifier struct {
	enabled   bool
	provider  string
	secretKey string
	client    *http.Client
}

func NewVerifier() *Verifier {
	enabledStr := strings.ToLower(strings.TrimSpace(os.Getenv("CAPTCHA_ENABLED")))
	enabled := enabledStr == "true" || enabledStr == "1"
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("CAPTCHA_PROVIDER")))
	if provider == "" {
		provider = "turnstile"
	}
	secret := os.Getenv("CAPTCHA_SECRET_KEY")

	return &Verifier{
		enabled:   enabled,
		provider:  provider,
		secretKey: secret,
		client:    &http.Client{Timeout: 5 * time.Second},
	}
}

var DefaultVerifier = NewVerifier()

// VerifyToken validates a CAPTCHA token using the default verifier
func VerifyToken(token string) error {
	return DefaultVerifier.VerifyToken(context.Background(), token, "")
}

// Verify validates with context and remote IP
func Verify(ctx context.Context, token, remoteIP string) error {
	return DefaultVerifier.VerifyToken(ctx, token, remoteIP)
}

func (v *Verifier) VerifyToken(ctx context.Context, token, remoteIP string) error {
	enabledStr := strings.ToLower(strings.TrimSpace(os.Getenv("CAPTCHA_ENABLED")))
	enabled := enabledStr == "true" || enabledStr == "1"
	if !enabled {
		return nil
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return domain.ErrCaptchaInvalid
	}

	// Reject explicit mock failure tokens
	lower := strings.ToLower(token)
	if lower == "invalid" || lower == "fail" || lower == "error" || lower == "false" {
		return domain.ErrCaptchaInvalid
	}

	// Read latest provider & secret key from env so package-init order never locks stale/empty values
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("CAPTCHA_PROVIDER")))
	if provider == "" {
		provider = v.provider
	}
	if provider == "" {
		provider = "turnstile"
	}

	secretKey := strings.TrimSpace(os.Getenv("CAPTCHA_SECRET_KEY"))
	if secretKey == "" {
		secretKey = v.secretKey
	}

	// If secret key is not set, allow token in dev/test mode
	if secretKey == "" {
		return nil
	}

	verifyURL := "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	if provider == "recaptcha" {
		verifyURL = "https://www.google.com/recaptcha/api/siteverify"
	}

	form := url.Values{}
	form.Set("secret", secretKey)
	form.Set("response", token)
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, verifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return domain.ErrCaptchaInvalid
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.client.Do(req)
	if err != nil {
		return domain.ErrCaptchaInvalid
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.ErrCaptchaInvalid
	}

	var verifyResp struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&verifyResp); err != nil || !verifyResp.Success {
		return domain.ErrCaptchaInvalid
	}

	return nil
}
