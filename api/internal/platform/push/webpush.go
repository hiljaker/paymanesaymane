package push

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

var ErrNotConfigured = errors.New("web push belum dikonfigurasi")

type Subscription struct {
	Endpoint string
	P256DH   string
	Auth     string
}

type Sender interface {
	Configured() bool
	Send(ctx context.Context, sub Subscription, payload []byte) (int, error)
}

type WebPushSender struct {
	publicKey  string
	privateKey string
	subject    string
	client     *http.Client
}

func NewWebPushSender(publicKey, privateKey, subject string) *WebPushSender {
	return &WebPushSender{
		publicKey: publicKey, privateKey: privateKey, subject: subject,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *WebPushSender) Configured() bool {
	return s != nil && s.publicKey != "" && s.privateKey != ""
}

func (s *WebPushSender) PublicKey() string {
	if s == nil {
		return ""
	}
	return s.publicKey
}

func (s *WebPushSender) Send(ctx context.Context, sub Subscription, payload []byte) (int, error) {
	if !s.Configured() {
		return 0, ErrNotConfigured
	}
	response, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256DH, Auth: sub.Auth},
	}, &webpush.Options{
		Subscriber:      s.subject,
		VAPIDPublicKey:  s.publicKey,
		VAPIDPrivateKey: s.privateKey,
		TTL:             60,
		HTTPClient:      s.client,
	})
	if err != nil {
		return 0, fmt.Errorf("send web push: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	_, _ = io.Copy(io.Discard, response.Body)
	return response.StatusCode, nil
}
