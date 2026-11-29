// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestSlackValidation(t *testing.T) {
	for _, u := range []string{"http://hooks.slack.com/services/A/B/C", "https://example.org/services/A/B/C", "https://hooks.slack.com:443/services/A/B/C", "https://hooks.slack.com/services/A/B/C?secret=x", "https://hooks.slack.com/services/A/B/C#x"} {
		if ValidateWebhook(u) == nil {
			t.Fatal(u)
		}
	}
}
func TestSlackDeliveryAndNoSecretErrors(t *testing.T) {
	for _, tc := range []struct {
		code         int
		body, status string
	}{{200, "ok", "sent"}, {403, "secret-url", "failed"}, {429, "limited", "failed"}, {500, "unknown", "unknown"}, {302, "redirect", "unknown"}, {200, "bad", "unknown"}} {
		t.Run(tc.status+tc.body, func(t *testing.T) {
			calls := 0
			s := Slack{HTTP: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				calls++
				var p map[string]any
				if json.NewDecoder(r.Body).Decode(&p) != nil || !strings.Contains(string(mustJSON(p)), "plain_text") {
					t.Fatal("invalid payload")
				}
				if r.Context().Err() != nil {
					t.Fatal("cancelled")
				}
				return &http.Response{StatusCode: tc.code, Body: io.NopCloser(strings.NewReader(tc.body)), Header: http.Header{"Location": []string{"https://example.org"}}}, nil
			})}}
			r := s.Send(context.Background(), "https://hooks.slack.com/services/TEST/ONLY/NOTREAL", "<!channel>", 1)
			if r.Status != tc.status || calls != 1 || strings.Contains(r.ErrorCode, "secret-url") {
				t.Fatal(r, calls)
			}
		})
	}
	s := Slack{HTTP: &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { return nil, errors.New("secret webhook") })}}
	if r := s.Send(context.Background(), "https://hooks.slack.com/services/TEST/ONLY/NOTREAL", "x", 1); r.Status != "unknown" || strings.Contains(r.ErrorCode, "webhook") {
		t.Fatal(r)
	}
}
func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
