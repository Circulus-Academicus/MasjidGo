package xendit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	baseURL    string
	secretKey  string
	httpClient *http.Client
}

type QRCodeRequest struct {
	ReferenceID string `json:"reference_id"`
	Type        string `json:"type"`
	Currency    string `json:"currency"`
	Amount      int64  `json:"amount"`
}

type QRCodeResponse struct {
	ID          string     `json:"id"`
	ReferenceID string     `json:"reference_id"`
	Type        string     `json:"type"`
	Currency    string     `json:"currency"`
	Amount      int64      `json:"amount"`
	ChannelCode string     `json:"channel_code"`
	Status      string     `json:"status"`
	QRString    string     `json:"qr_string"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	BusinessID  string     `json:"business_id,omitempty"`
	Created     string     `json:"created,omitempty"`
	Updated     string     `json:"updated,omitempty"`
}

type Option func(*Client)

func WithBaseURL(url string) Option {
	return func(c *Client) {
		if url != "" {
			c.baseURL = url
		}
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			c.httpClient = client
		}
	}
}

func NewClient(secretKey string, opts ...Option) *Client {
	c := &Client{
		baseURL:    "https://api.xendit.co",
		secretKey:  secretKey,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// CreateQRCode generates a dynamic QRIS QR code using Xendit QR Codes API (api-version: 2022-07-31)
func (c *Client) CreateQRCode(ctx context.Context, referenceID string, amount int64) (*QRCodeResponse, error) {
	reqBody := QRCodeRequest{
		ReferenceID: referenceID,
		Type:        "DYNAMIC",
		Currency:    "IDR",
		Amount:      amount,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("gagal serialisasi request QR code: %w", err)
	}

	endpoint := fmt.Sprintf("%s/qr_codes", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("gagal membuat request HTTP: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-version", "2022-07-31")
	req.SetBasicAuth(c.secretKey, "")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim request ke Xendit: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca response body Xendit: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("xendit api error (status %d): %s", resp.StatusCode, string(respBytes))
	}

	var qrResp QRCodeResponse
	if err := json.Unmarshal(respBytes, &qrResp); err != nil {
		return nil, fmt.Errorf("gagal parsing response JSON Xendit: %w", err)
	}

	return &qrResp, nil
}
