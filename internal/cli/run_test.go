// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"bytes"
	"context"
	"fmt"
	"monatrack/internal/osv"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckEndToEnd(t *testing.T) {
	for _, tt := range []struct {
		body         string
		status, exit int
	}{
		{`{"vulns":[{"id":"GHSA-example","summary":"demo"}]}`, 200, 1},
		{`{}`, 200, 3}, {`{"error":"secret"}`, 400, 2},
	} {
		t.Run(fmt.Sprint(tt.exit), func(t *testing.T) {
			calls := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			}))
			defer s.Close()
			c := &osv.Client{HTTP: s.Client(), URL: s.URL}
			var out, errOut bytes.Buffer
			code := Run(context.Background(), []string{"check", "--sbom", "../../sample.spdx.json"}, &out, &errOut, c)
			if code != tt.exit || calls != 1 {
				t.Fatalf("exit %d, calls %d, err %s", code, calls, errOut.String())
			}
			if code == 2 {
				if out.Len() != 0 || strings.Contains(errOut.String(), "secret") {
					t.Fatal("failure output incorrect")
				}
				return
			}
			if !strings.Contains(out.String(), "UNMATCHED") || !strings.Contains(out.String(), "matched: 1") {
				t.Fatal(out.String())
			}
		})
	}
}
func TestRunCommands(t *testing.T) {
	for _, tt := range []struct {
		args []string
		exit int
	}{
		{[]string{"version"}, 0}, {[]string{"--help"}, 0}, {nil, 2}, {[]string{"scan"}, 2},
		{[]string{"check"}, 2}, {[]string{"check", "--notify"}, 2},
		{[]string{"check", "--sbom", "missing"}, 2}, {[]string{"check", "--sbom", "x", "extra"}, 2},
		{[]string{"check", "--sbom", "x", "--timeout", "0"}, 2},
	} {
		var out, errOut bytes.Buffer
		if code := Run(context.Background(), tt.args, &out, &errOut, nil); code != tt.exit {
			t.Fatalf("%v: exit %d", tt.args, code)
		}
	}
}
func TestCleanResult(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{}`) }))
	defer s.Close()
	c := &osv.Client{HTTP: s.Client(), URL: s.URL}
	f := filepath.Join(t.TempDir(), "clean.json")
	data := `{"spdxVersion":"SPDX-2.3","packages":[{"name":"x","versionInfo":"1","externalRefs":[{"referenceType":"purl","referenceLocator":"pkg:npm/x@1"}]}]}`
	if err := os.WriteFile(f, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run(context.Background(), []string{"check", "--sbom", f}, &out, &errOut, c); code != 0 || !strings.Contains(out.String(), "does not guarantee safety") {
		t.Fatalf("exit %d: %s %s", code, &out, &errOut)
	}
}

func TestEmptyDocumentIsIncomplete(t *testing.T) {
	f := filepath.Join(t.TempDir(), "empty.json")
	if err := os.WriteFile(f, []byte(`{"spdxVersion":"SPDX-2.3","packages":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run(context.Background(), []string{"check", "--sbom", f}, &out, &errOut, nil); code != 3 || !strings.Contains(out.String(), "incomplete") {
		t.Fatalf("exit %d: %s %s", code, &out, &errOut)
	}
}

func TestCheckPrintsNumericCVSSWithoutChangingFindingExitCode(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"vulns":[{"id":"CVE-critical","severity":[{"type":"CVSS_V3","score":"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"}]},{"id":"CVE-unknown"}]}`)
	}))
	defer s.Close()
	var out, errOut bytes.Buffer
	code := Run(context.Background(), []string{"check", "--sbom", "../../sample.spdx.json"}, &out, &errOut, &osv.Client{HTTP: s.Client(), URL: s.URL})
	if code != 1 || !strings.Contains(out.String(), "CVSS 3.1 base 9.8 (Critical)") || !strings.Contains(out.String(), "CVSS: unavailable") {
		t.Fatalf("code=%d %s %s", code, &out, &errOut)
	}
}
