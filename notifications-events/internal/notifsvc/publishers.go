package notifsvc

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// NoopPublisher drops events cleanly (default dev mode).
type NoopPublisher struct{}

func (NoopPublisher) Publish(context.Context, string, string, []byte, string) error { return nil }

// LogPublisher emits structured slog records for outbox debugging.
type LogPublisher struct{}

func (LogPublisher) Publish(_ context.Context, eventType, schema string, payload []byte, idempotencyKey string) error {
	slog.Info("external event published",
		"type", eventType,
		"schema", schema,
		"idempotencyKey", idempotencyKey,
		"bytes", len(payload),
	)
	return nil
}

// WebhookPublisher delivers external events over HTTP POST with optional HMAC-SHA256 signing.
type WebhookPublisher struct {
	Endpoint string
	Secret   []byte
	Client   *http.Client
}

func NewWebhookPublisher(endpoint string, secret []byte, client *http.Client) *WebhookPublisher {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &WebhookPublisher{
		Endpoint: strings.TrimSpace(endpoint),
		Secret:   secret,
		Client:   client,
	}
}

// ComputeWebhookSignature returns the hex HMAC-SHA256 signature for payload.
func ComputeWebhookSignature(secret, payload []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (p *WebhookPublisher) Publish(ctx context.Context, eventType, schema string, payload []byte, idempotencyKey string) error {
	if p.Endpoint == "" {
		return fmt.Errorf("webhook endpoint is empty")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Fineract-Event-Type", eventType)
	req.Header.Set("X-Fineract-Event-Schema", schema)
	req.Header.Set("Idempotency-Key", idempotencyKey)
	if len(p.Secret) > 0 {
		req.Header.Set("X-Fineract-Signature", ComputeWebhookSignature(p.Secret, payload))
	}
	resp, err := p.Client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}
	return nil
}
