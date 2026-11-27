package hmac

import (
	"fmt"
	"testing"
)

func TestDynamicHMAC(t *testing.T) {
	entityID := "01931061-0000-7000-8000-000000000001"
	secret := "secret-sample-key-1234567890abcdef"

	token, window := GenerateDynamicToken(entityID, secret)
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	// 1. Validate active window
	validatedID, err := ValidateDynamicToken(token, secret)
	if err != nil {
		t.Fatalf("expected token to be valid: %v", err)
	}
	if validatedID != entityID {
		t.Fatalf("expected entityID %s, got %s", entityID, validatedID)
	}

	// 2. Validate previous window (window - 1)
	prevWindow := window - 1
	prevSig := ComputeHMAC(entityID, secret, prevWindow)
	prevToken := fmt.Sprintf("%s.%d.%s", entityID, prevWindow, prevSig)

	validatedPrevID, err := ValidateDynamicToken(prevToken, secret)
	if err != nil {
		t.Fatalf("expected window-1 token to be valid: %v", err)
	}
	if validatedPrevID != entityID {
		t.Fatalf("expected entityID %s, got %s", entityID, validatedPrevID)
	}

	// 3. Expired window (window - 2)
	oldWindow := window - 2
	oldSig := ComputeHMAC(entityID, secret, oldWindow)
	oldToken := fmt.Sprintf("%s.%d.%s", entityID, oldWindow, oldSig)

	_, err = ValidateDynamicToken(oldToken, secret)
	if err == nil {
		t.Fatal("expected expired token to fail validation")
	}

	// 4. Invalid secret
	_, err = ValidateDynamicToken(token, "wrong-secret")
	if err == nil {
		t.Fatal("expected token with wrong secret to fail validation")
	}
}
