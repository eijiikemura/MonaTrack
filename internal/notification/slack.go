// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type SecretStore interface {
	Get(context.Context) (string, error)
	Set(context.Context, string) error
	Delete(context.Context) error
}
type Result struct {
	Status    string
	ErrorCode string
}

var slackPath = regexp.MustCompile(`^/services/[A-Za-z0-9_-]+/[A-Za-z0-9_-]+/[A-Za-z0-9_-]+$`)

func ValidateWebhook(value string) error {
	u, err := url.Parse(value)
	if len(value) > 2048 || err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Host != "hooks.slack.com" && u.Host != "hooks.slack-gov.com") || !slackPath.MatchString(u.Path) || u.RawPath != "" {
		return errors.New("webhook_invalid")
	}
	return nil
}

type Slack struct{ HTTP *http.Client }

func NewSlack() *Slack { return &Slack{HTTP: &http.Client{Timeout: 15 * time.Second}} }
func (s *Slack) Send(ctx context.Context, webhook, text string, count int) Result {
	return s.send(ctx, webhook, text, fmt.Sprintf("MonaTrack: %d previously unnotified known vulnerabilities", count))
}
func (s *Slack) send(ctx context.Context, webhook, text, fallback string) Result {
	if ValidateWebhook(webhook) != nil {
		return Result{"failed", "webhook_invalid"}
	}
	// plain_text blocks prevent mentions/markup from package/advisory data.
	payload := map[string]any{"text": fallback, "blocks": []any{map[string]any{"type": "section", "text": map[string]any{"type": "plain_text", "text": text, "emoji": false}}}, "unfurl_links": false, "unfurl_media": false}
	body, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", webhook, bytes.NewReader(body))
	if err != nil {
		return Result{"failed", "webhook_invalid"}
	}
	req.Header.Set("Content-Type", "application/json")
	client := *s.HTTP
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return Result{"unknown", "notification_network_uncertain"}
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 4096))
	if res.StatusCode == 200 && err == nil && strings.TrimSpace(string(data)) == "ok" {
		return Result{"sent", ""}
	}
	if res.StatusCode >= 400 && res.StatusCode < 500 && res.StatusCode != 408 {
		return Result{"failed", "notification_rejected"}
	}
	// Slack has no idempotency key: do not auto-replay ambiguous outcomes.
	return Result{"unknown", "notification_delivery_uncertain"}
}
