package storage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewStorageFallbackToLocal(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name string
		cfg  Config
	}{
		{
			name: "empty bucket and endpoint",
			cfg:  Config{UploadDir: t.TempDir()},
		},
		{
			name: "missing bucket",
			cfg:  Config{Endpoint: "https://s3.us-west-004.backblazeb2.com", UploadDir: t.TempDir()},
		},
		{
			name: "missing endpoint",
			cfg:  Config{Bucket: "masjidgo-private", UploadDir: t.TempDir()},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store, err := New(ctx, tc.cfg)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if store.IsS3() {
				t.Fatalf("expected local fallback storage, got S3")
			}
		})
	}
}

func TestLocalStorageUploadAndOpen(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	store := NewLocalStorage(tmpDir)

	payload := []byte("dummy-pdf-content")
	relPath, err := store.Upload(ctx, "private/kyc/sk_test.pdf", bytes.NewReader(payload), int64(len(payload)), "application/pdf")
	if err != nil {
		t.Fatalf("Upload failed: %v", err)
	}
	if relPath != "private/kyc/sk_test.pdf" {
		t.Fatalf("unexpected relPath: %q", relPath)
	}

	rc, ct, size, err := store.Open(ctx, relPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer rc.Close()

	if ct != "application/pdf" {
		t.Fatalf("expected application/pdf, got %q", ct)
	}
	if size != int64(len(payload)) {
		t.Fatalf("expected size %d, got %d", len(payload), size)
	}

	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("content mismatch: got %q, want %q", got, payload)
	}

	if _, err := store.PresignGetURL(ctx, relPath, 5*time.Minute); err != ErrPresignNotSupported {
		t.Fatalf("expected ErrPresignNotSupported, got %v", err)
	}
}

func TestS3StoragePathStyleUploadOpenPresign(t *testing.T) {
	ctx := context.Background()
	objects := make(map[string][]byte)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Path-style S3 URL: /{bucket}/{key...}
		if !strings.HasPrefix(r.URL.Path, "/masjidgo-kyc/") {
			http.Error(w, "expected path-style bucket prefix, got "+r.URL.Path, http.StatusBadRequest)
			return
		}
		key := strings.TrimPrefix(r.URL.Path, "/masjidgo-kyc/")

		switch r.Method {
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			objects[key] = body
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			data, ok := objects[key]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/pdf")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	store, err := New(ctx, Config{
		Endpoint:        srv.URL,
		Region:          "us-west-004",
		Bucket:          "masjidgo-kyc",
		AccessKeyID:     "test-key",
		SecretAccessKey: "test-secret",
	})
	if err != nil {
		t.Fatalf("New S3 storage failed: %v", err)
	}
	if !store.IsS3() {
		t.Fatalf("expected IsS3() == true")
	}

	payload := []byte("%PDF-1.4 test")
	relPath, err := store.Upload(ctx, "/private/kyc/sk_b2.pdf", bytes.NewReader(payload), int64(len(payload)), "application/pdf")
	if err != nil {
		t.Fatalf("S3 Upload failed: %v", err)
	}
	if relPath != "private/kyc/sk_b2.pdf" {
		t.Fatalf("expected relative path without URL prefix, got %q", relPath)
	}

	rc, ct, _, err := store.Open(ctx, relPath)
	if err != nil {
		t.Fatalf("S3 Open failed: %v", err)
	}
	defer rc.Close()

	if ct != "application/pdf" {
		t.Fatalf("expected application/pdf, got %q", ct)
	}
	got, _ := io.ReadAll(rc)
	if !bytes.Equal(got, payload) {
		t.Fatalf("S3 content mismatch: got %q, want %q", got, payload)
	}

	presignedURL, err := store.PresignGetURL(ctx, relPath, 10*time.Minute)
	if err != nil {
		t.Fatalf("PresignGetURL failed: %v", err)
	}
	if !strings.HasPrefix(presignedURL, srv.URL+"/masjidgo-kyc/private/kyc/sk_b2.pdf") {
		t.Fatalf("expected path-style presigned URL, got %q", presignedURL)
	}
}

func TestNormalizeRelPathRejectsInvalid(t *testing.T) {
	invalid := []string{
		"",
		"/",
		"..",
		"../secret.pdf",
		"private/../secret.pdf",
		"https://example.com/file.pdf",
		"s3://bucket/file.pdf",
	}
	for _, p := range invalid {
		if _, err := normalizeRelPath(p); err == nil {
			t.Errorf("expected error for invalid path %q, got nil", p)
		}
	}
}
