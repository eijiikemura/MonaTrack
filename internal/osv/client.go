// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package osv

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const Endpoint = "https://api.osv.dev/v1/query"
const maxResponse = 32 << 20

type Package struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem"`
}
type Query struct {
	Package   Package `json:"package"`
	Version   string  `json:"version"`
	PageToken string  `json:"page_token,omitempty"`
}
type Severity struct {
	Type   string `json:"type"`
	Score  string `json:"score"`
	Source string `json:"source,omitempty"`
}
type Affected struct {
	Package  Package    `json:"package"`
	Severity []Severity `json:"severity,omitempty"`
}
type Vulnerability struct {
	Affected []Affected `json:"affected,omitempty"`
	Severity []Severity `json:"severity,omitempty"`
	ID       string     `json:"id"`
	Summary  string     `json:"summary"`
	Aliases  []string   `json:"aliases,omitempty"`
}
type response struct {
	Vulns []Vulnerability `json:"vulns"`
	Next  string          `json:"next_page_token"`
}

// Client is reusable; HTTP and URL can be injected by tests. Production uses Endpoint.
type Client struct {
	HTTP       *http.Client
	URL        string
	RetryDelay time.Duration
}

func NewClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, URL: Endpoint, RetryDelay: 250 * time.Millisecond}
}

func (c *Client) Query(ctx context.Context, q Query) ([]Vulnerability, error) {
	var all []Vulnerability
	ids := map[string]bool{}
	tokens := map[string]bool{}
	for page := 0; page < 1000; page++ {
		res, err := c.request(ctx, q)
		if err != nil {
			return nil, err
		}
		for _, v := range res.Vulns {
			if v.ID == "" {
				return nil, fmt.Errorf("OSV response contains an empty vulnerability ID")
			}
			if !ids[v.ID] {
				ids[v.ID] = true
				all = append(all, v)
			}
		}
		if res.Next == "" {
			return all, nil
		}
		if tokens[res.Next] {
			return nil, fmt.Errorf("OSV returned a repeated page token")
		}
		tokens[res.Next] = true
		q.PageToken = res.Next
	}
	return nil, fmt.Errorf("OSV pagination limit exceeded")
}

func (c *Client) request(ctx context.Context, q Query) (response, error) {
	data, err := json.Marshal(q)
	if err != nil {
		return response{}, err
	}
	for attempt := 0; attempt < 3; attempt++ {
		if err := ctx.Err(); err != nil {
			return response{}, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(data))
		if err != nil {
			return response{}, fmt.Errorf("invalid OSV endpoint")
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := c.HTTP.Do(req)
		retry := false
		if err != nil {
			if ctx.Err() != nil {
				return response{}, ctx.Err()
			}
			retry = true
		} else {
			body, readErr := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
			res.Body.Close()
			if res.StatusCode == 429 || res.StatusCode >= 500 {
				retry = true
			} else if res.StatusCode != http.StatusOK {
				return response{}, fmt.Errorf("OSV HTTP status %d", res.StatusCode)
			} else {
				if readErr != nil {
					return response{}, fmt.Errorf("read OSV response failed")
				}
				if len(body) > maxResponse {
					return response{}, fmt.Errorf("OSV response exceeds 32 MiB")
				}
				var out response
				// A JSON object is required: null/arrays must never mean a clean result.
				var object map[string]json.RawMessage
				if json.Unmarshal(body, &object) != nil || object == nil {
					return response{}, fmt.Errorf("invalid OSV JSON response")
				}
				if err := json.Unmarshal(body, &out); err != nil {
					return response{}, fmt.Errorf("invalid OSV JSON response")
				}
				if _, ok := object["error"]; ok {
					return response{}, fmt.Errorf("OSV returned an error object")
				}
				return out, nil
			}
		}
		if retry && attempt < 2 {
			timer := time.NewTimer(c.RetryDelay * time.Duration(1<<attempt))
			select {
			case <-ctx.Done():
				timer.Stop()
				return response{}, ctx.Err()
			case <-timer.C:
			}
		}
	}
	return response{}, fmt.Errorf("OSV request failed after 3 attempts")
}
