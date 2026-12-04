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

	var qrResp QRCodeResponse
	if err := c.doPostJSON(ctx, "/qr_codes", "2022-07-31", reqBody, &qrResp); err != nil {
		return nil, err
	}

	return &qrResp, nil
}

// SimulateQRPayment triggers a simulated QRIS payment in Xendit Test Mode (QR Codes API).
func (c *Client) SimulateQRPayment(ctx context.Context, qrID string, amount int64) error {
	path := fmt.Sprintf("/qr_codes/%s/payments/simulate", qrID)
	reqBody := map[string]int64{"amount": amount}
	return c.doPostJSON(ctx, path, "2022-07-31", reqBody, nil)
}

// SimulatePaymentRequest triggers a simulated payment in Xendit Test Mode (Payment Requests API).
func (c *Client) SimulatePaymentRequest(ctx context.Context, paymentRequestID string, amount int64) error {
	path := fmt.Sprintf("/payment_requests/%s/simulate", paymentRequestID)
	reqBody := map[string]int64{"amount": amount}
	return c.doPostJSON(ctx, path, "", reqBody, nil)
}

func (c *Client) doPostJSON(ctx context.Context, path, apiVersion string, reqBody, respOut any) error {
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("gagal serialisasi request Xendit: %w", err)
	}

	endpoint := fmt.Sprintf("%s%s", c.baseURL, path)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("gagal membuat request HTTP: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if apiVersion != "" {
		req.Header.Set("api-version", apiVersion)
	}
	req.SetBasicAuth(c.secretKey, "")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("gagal mengirim request ke Xendit: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("gagal membaca response body Xendit: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("xendit api error (status %d): %s", resp.StatusCode, string(respBytes))
	}

	if respOut != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, respOut); err != nil {
			return fmt.Errorf("gagal parsing response JSON Xendit: %w", err)
		}
	}

	return nil
}
