// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"monatrack/internal/osv"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSystemCLIValidation(t *testing.T) {
	for _, args := range [][]string{{"scan", "--system", "--target", ".", "--output", "unused"}, {"scan", "--system", "--output", "unused", "--exclude", "a"}, {"check", "--system", "--sbom", "unused"}, {"history", "show"}} {
		var o, e bytes.Buffer
		if n := Run(context.Background(), args, &o, &e, nil); n != 2 {
			t.Fatalf("%v: %d", args, n)
		}
	}
	var o, e bytes.Buffer
	if n := Run(context.Background(), []string{"doctor", "--json"}, &o, &e, nil); n != 0 {
		t.Fatal(n, e.String())
	}
	var v map[string]any
	if json.Unmarshal(o.Bytes(), &v) != nil || v["os"] == nil {
		t.Fatal(o.String())
	}
}
func TestCheckJSONAndHistory(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(root, "config.json")
	dataDir := filepath.Join(root, "data")
	b, _ := json.Marshal(map[string]any{"schemaVersion": 1, "dataDir": dataDir})
	if e := os.WriteFile(cfg, b, 0600); e != nil {
		t.Fatal(e)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"vulns":[{"id":"GHSA-example","summary":"test"}]}`)
	}))
	defer server.Close()
	var o, e bytes.Buffer
	code := Run(context.Background(), []string{"check", "--sbom", "../../sample.spdx.json", "--json", "--config", cfg}, &o, &e, &osv.Client{HTTP: server.Client(), URL: server.URL})
	if code != 1 {
		t.Fatalf("%d %s %s", code, &o, &e)
	}
	var result struct {
		ExitCode int `json:"exitCode"`
		Record   struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"record"`
	}
	if json.Unmarshal(o.Bytes(), &result) != nil || result.ExitCode != code || result.Record.Status != "completed" {
		t.Fatal(o.String())
	}
	o.Reset()
	e.Reset()
	if code = Run(context.Background(), []string{"history", "list", "--config", cfg, "--json"}, &o, &e, nil); code != 0 {
		t.Fatal(code, e.String())
	}
	var records []map[string]any
	if json.Unmarshal(o.Bytes(), &records) != nil || len(records) != 1 {
		t.Fatal(o.String())
	}
	id := records[0]["id"].(string)
	o.Reset()
	if code = Run(context.Background(), []string{"history", "show", "--id", id, "--config", cfg}, &o, &e, nil); code != 0 {
		t.Fatal(code, e.String())
	}
}
func TestFolderScanRegisterJSON(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(root, "config.json")
	b, _ := json.Marshal(map[string]any{"schemaVersion": 1, "dataDir": filepath.Join(root, "data")})
	os.WriteFile(cfg, b, 0600)
	var o, e bytes.Buffer
	code := Run(context.Background(), []string{"scan", "--target", "../../testdata/scan-project", "--register", "--config", cfg, "--json"}, &o, &e, nil)
	if code != 0 && code != 3 {
		t.Fatalf("%d %s", code, &e)
	}
	var v map[string]any
	if json.Unmarshal(o.Bytes(), &v) != nil || v["sbomId"] == "" || v["exitCode"] != float64(code) {
		t.Fatal(o.String())
	}
}
