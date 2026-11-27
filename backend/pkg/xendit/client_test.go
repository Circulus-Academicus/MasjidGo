package xendit

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateQRCode_Success(t *testing.T) {
	expectedSecret := "test-secret-key"
	expectedRef := "ref-12345"
	expectedAmount := int64(25000)
	expectedQR := "00020101021226570011ID.DANA.WWW..."

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Verify Method and Path
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/qr_codes" {
			t.Errorf("expected /qr_codes, got %s", r.URL.Path)
		}

		// 2. Verify Headers
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected application/json, got %s", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("api-version") != "2022-07-31" {
			t.Errorf("expected api-version 2022-07-31, got %s", r.Header.Get("api-version"))
		}

		// 3. Verify Basic Auth (secretKey with empty password)
		authHeader := r.Header.Get("Authorization")
		expectedAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte(expectedSecret+":"))
		if authHeader != expectedAuth {
			t.Errorf("expected auth %s, got %s", expectedAuth, authHeader)
		}

		// 4. Verify Request Body
		var body QRCodeRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body.ReferenceID != expectedRef {
			t.Errorf("expected reference_id %s, got %s", expectedRef, body.ReferenceID)
		}
		if body.Amount != expectedAmount {
			t.Errorf("expected amount %d, got %d", expectedAmount, body.Amount)
		}
		if body.Type != "DYNAMIC" {
			t.Errorf("expected type DYNAMIC, got %s", body.Type)
		}
		if body.Currency != "IDR" {
			t.Errorf("expected currency IDR, got %s", body.Currency)
		}

		// 5. Send Response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id":           "qr_123456789",
			"reference_id": expectedRef,
			"type":         "DYNAMIC",
			"currency":     "IDR",
			"amount":       expectedAmount,
			"channel_code": "ID_XENDIT",
			"status":       "ACTIVE",
			"qr_string":    expectedQR,
		})
	}))
	defer server.Close()

	client := NewClient(expectedSecret, WithBaseURL(server.URL), WithHTTPClient(server.Client()))
	resp, err := client.CreateQRCode(context.Background(), expectedRef, expectedAmount)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.ID != "qr_123456789" {
		t.Errorf("expected id qr_123456789, got %s", resp.ID)
	}
	if resp.QRString != expectedQR {
		t.Errorf("expected qr_string %s, got %s", expectedQR, resp.QRString)
	}
	if resp.Status != "ACTIVE" {
		t.Errorf("expected status ACTIVE, got %s", resp.Status)
	}
}

func TestCreateQRCode_ErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error_code":"INVALID_AMOUNT","message":"Amount must be greater than 0"}`))
	}))
	defer server.Close()

	client := NewClient("secret", WithBaseURL(server.URL), WithHTTPClient(server.Client()))
	_, err := client.CreateQRCode(context.Background(), "ref-err", 0)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
