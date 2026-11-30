// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package osv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func mockClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return &Client{HTTP: s.Client(), URL: s.URL, RetryDelay: time.Millisecond}
}
func TestQueryPaginationAndDedup(t *testing.T) {
	calls := 0
	c := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("wrong request")
		}
		var q Query
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			t.Error(err)
		}
		if q.Package.Name != "@scope/lib" || q.Package.Ecosystem != "npm" || q.Version != "1.0" {
			t.Errorf("wrong query: %+v", q)
		}
		if calls == 1 {
			fmt.Fprint(w, `{"vulns":[{"id":"GHSA-example","summary":"test"}],"next_page_token":"next"}`)
		} else {
			if q.PageToken != "next" {
				t.Error("missing page token")
			}
			fmt.Fprint(w, `{"vulns":[{"id":"GHSA-example"},{"id":"CVE-example"}]}`)
		}
	})
	vs, err := c.Query(context.Background(), Query{Package: Package{Name: "@scope/lib", Ecosystem: "npm"}, Version: "1.0"})
	if err != nil || calls != 2 || len(vs) != 2 {
		t.Fatalf("%+v %v calls=%d", vs, err, calls)
	}
}
func TestRetry(t *testing.T) {
	for _, status := range []int{429, 500, 503} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			calls := 0
			c := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if calls < 3 {
					w.WriteHeader(status)
					return
				}
				fmt.Fprint(w, `{}`)
			})
			if _, err := c.Query(context.Background(), Query{}); err != nil || calls != 3 {
				t.Fatalf("%v calls=%d", err, calls)
			}
		})
	}
}
func TestFailuresNeverReturnClean(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		calls  int
	}{
		{"bad request", 400, `sensitive response must not appear`, 1},
		{"retry exhaustion", 503, `sensitive response must not appear`, 3},
		{"malformed", 200, `broken`, 1}, {"null", 200, `null`, 1}, {"array", 200, `[]`, 1},
		{"bad ID", 200, `{"vulns":[{}]}`, 1}, {"error", 200, `{"error":"secret"}`, 1},
		{"repeated token", 200, `{"next_page_token":"same"}`, 2},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			c := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			})
			vs, err := c.Query(context.Background(), Query{})
			if err == nil || vs != nil || calls != tt.calls {
				t.Fatalf("%+v %v calls=%d", vs, err, calls)
			}
			if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "sensitive") {
				t.Fatal("response leaked")
			}
		})
	}
}
func TestCancellationAndTimeout(t *testing.T) {
	c := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(100 * time.Millisecond):
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := c.Query(ctx, Query{}); err == nil {
		t.Fatal("timeout ignored")
	}
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	if _, err := c.Query(ctx, Query{}); err != context.Canceled {
		t.Fatalf("%v", err)
	}
}
func TestCancellationDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := mockClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503); cancel() })
	c.RetryDelay = time.Hour
	if _, err := c.Query(ctx, Query{}); err != context.Canceled {
		t.Fatalf("%v", err)
	}
}
func TestOversizedResponse(t *testing.T) {
	c := mockClient(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, strings.Repeat(" ", maxResponse+1)) })
	if _, err := c.Query(context.Background(), Query{}); err == nil {
		t.Fatal("oversize accepted")
	}
}

func TestQueryPreservesAssessmentSourcesAndAffectedPackages(t *testing.T) {
	c := mockClient(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"vulns":[{"id":"CVE-fixture","severity":[{"type":"CVSS_V3","score":"vector","source":"NVD"}],"affected":[{"package":{"name":"demo","ecosystem":"npm"},"severity":[{"type":"CVSS_V4","score":"vector4","source":"CNA"}]}]}]}`)
	})
	vs, err := c.Query(context.Background(), Query{})
	if err != nil || len(vs) != 1 || vs[0].Severity[0].Source != "NVD" || vs[0].Affected[0].Package.Name != "demo" || vs[0].Affected[0].Severity[0].Source != "CNA" {
		t.Fatalf("%+v %v", vs, err)
	}
}
