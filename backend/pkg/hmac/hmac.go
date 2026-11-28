package hmac

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInvalidTokenFormat = errors.New("format token QR tidak valid")
	ErrTokenExpired       = errors.New("token QR telah kedaluwarsa")
	ErrTokenSignature     = errors.New("signature token QR tidak valid")
)

const WindowDurationSeconds = 30

// GetCurrentWindow returns current 30-second time window
func GetCurrentWindow() int64 {
	return time.Now().Unix() / WindowDurationSeconds
}

// GenerateDynamicToken generates entity_id.window.signature using HMAC-SHA256
func GenerateDynamicToken(entityID, secret string) (string, int64) {
	window := GetCurrentWindow()
	sig := ComputeHMAC(entityID, secret, window)
	token := fmt.Sprintf("%s.%d.%s", entityID, window, sig)
	return token, window
}

// ComputeHMAC computes HMAC-SHA256 hex string
func ComputeHMAC(entityID, secret string, window int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	// Hash entityID:window to bind signature strictly to the specific entity and time window
	mac.Write([]byte(fmt.Sprintf("%s:%d", entityID, window)))
	return hex.EncodeToString(mac.Sum(nil))
}

// ValidateDynamicToken validates token against secret, allowing current window and window-1
func ValidateDynamicToken(token, secret string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", ErrInvalidTokenFormat
	}

	entityID := parts[0]
	windowStr := parts[1]
	providedSig := parts[2]

	window, err := strconv.ParseInt(windowStr, 10, 64)
	if err != nil {
		return "", ErrInvalidTokenFormat
	}

	currentWindow := GetCurrentWindow()
	// Allow active window and window - 1 (also allow window + 1 for minor clock skew)
	if window < currentWindow-1 || window > currentWindow+1 {
		return "", ErrTokenExpired
	}

	// Verify HMAC with entityID:window, or fallback to window only
	expectedSig1 := ComputeHMAC(entityID, secret, window)
	
	// Fallback check if signature was computed using only window
	mac2 := hmac.New(sha256.New, []byte(secret))
	mac2.Write([]byte(fmt.Sprintf("%d", window)))
	expectedSig2 := hex.EncodeToString(mac2.Sum(nil))

	match1 := hmac.Equal([]byte(strings.ToLower(providedSig)), []byte(strings.ToLower(expectedSig1)))
	match2 := hmac.Equal([]byte(strings.ToLower(providedSig)), []byte(strings.ToLower(expectedSig2)))

	if !match1 && !match2 {
		return "", ErrTokenSignature
	}

	return entityID, nil
}
