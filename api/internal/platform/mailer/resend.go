package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const resendEndpoint = "https://api.resend.com/emails"

type PasswordReset struct {
	To       string
	ResetURL string
}

// Sender mengirim email reset kata sandi. Pengirim harus menghormati context.
type Sender interface {
	SendPasswordReset(ctx context.Context, message PasswordReset) error
}

// Resend mengirim email lewat Resend HTTP API tanpa dependency SDK.
type Resend struct {
	APIKey  string
	From    string
	Client  *http.Client
	BaseURL string
}

func NewResend(apiKey, from string) *Resend {
	return &Resend{
		APIKey:  apiKey,
		From:    from,
		Client:  &http.Client{Timeout: 10 * time.Second},
		BaseURL: resendEndpoint,
	}
}

func (r *Resend) SendPasswordReset(ctx context.Context, message PasswordReset) error {
	if r.APIKey == "" {
		return errors.New("resend api key kosong")
	}
	payload := map[string]any{
		"from":    r.From,
		"to":      []string{message.To},
		"subject": "Reset kata sandi PayManeSayMane",
		"text": "Kami menerima permintaan reset kata sandi PayManeSayMane.\n\n" +
			"Buka tautan berikut dalam 30 menit untuk membuat kata sandi baru:\n" +
			message.ResetURL + "\n\n" +
			"Jika kamu tidak meminta reset, abaikan email ini.",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode resend payload: %w", err)
	}

	endpoint := r.BaseURL
	if endpoint == "" {
		endpoint = resendEndpoint
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create resend request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+r.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := r.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send resend request: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("resend mengembalikan status %d", resp.StatusCode)
	}
	return nil
}
