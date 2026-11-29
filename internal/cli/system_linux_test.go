// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"monatrack/internal/osv"
	"os"
	"path/filepath"
	"testing"
)

type systemMock struct {
	calls      int
	ecosystems map[string]int
}

func (m *systemMock) Query(ctx context.Context, q osv.Query) ([]osv.Vulnerability, error) {
	m.calls++
	m.ecosystems[q.Package.Ecosystem]++
	return []osv.Vulnerability{{ID: "GHSA-system-fixture", Summary: "local test fixture"}}, nil
}

// Uses the host's readable package databases and a mock vulnerability API.
func TestNativeSystemWorkflow(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(root, "config.json")
	b, _ := json.Marshal(map[string]any{"schemaVersion": 1, "dataDir": filepath.Join(root, "data")})
	if e := os.WriteFile(cfg, b, 0600); e != nil {
		t.Fatal(e)
	}
	var out, errOut bytes.Buffer
	output := filepath.Join(root, "inventory.spdx.json")
	code := Run(context.Background(), []string{"scan", "--system", "--output", output, "--register", "--config", cfg, "--json"}, &out, &errOut, nil)
	// A runner may have multiple package managers but no readable RPM database.
	// Partial inventory is valid here; it must remain visibly partial.
	if code != 0 && code != 3 {
		t.Fatalf("scan %d %s %s", code, &out, &errOut)
	}
	var scan map[string]any
	if json.Unmarshal(out.Bytes(), &scan) != nil || scan["sbomId"] == "" {
		t.Fatal(out.String())
	}
	coverage, ok := scan["coverage"].(map[string]any)
	if !ok || coverage["unique_packages"].(float64) <= 0 {
		t.Fatal("expected a non-empty host inventory", out.String())
	}
	if code == 3 {
		issues, ok := coverage["issues"].([]any)
		if !ok || len(issues) == 0 || coverage["status"] != "partial" {
			t.Fatal("partial inventory must expose its collection issues", out.String())
		}
	}
	t.Log("scan:", out.String())
	out.Reset()
	errOut.Reset()
	m := &systemMock{ecosystems: map[string]int{}}
	code = Run(context.Background(), []string{"check", "--system", "--config", cfg, "--notify", "--json"}, &out, &errOut, m)
	if code != 1 && code != 3 {
		t.Fatalf("check %d %s %s", code, &out, &errOut)
	}
	var checked map[string]any
	if json.Unmarshal(out.Bytes(), &checked) != nil || checked["exitCode"] != float64(code) {
		t.Fatal(out.String())
	}
	t.Logf("check: code=%d queries=%d ecosystems=%v", code, m.calls, m.ecosystems)
	out.Reset()
	errOut.Reset()
	if code = Run(context.Background(), []string{"history", "list", "--json", "--config", cfg}, &out, &errOut, nil); code != 0 {
		t.Fatal(code, errOut.String())
	}
	var records []map[string]any
	if json.Unmarshal(out.Bytes(), &records) != nil || len(records) != 1 {
		t.Fatal(out.String())
	}
	out.Reset()
	if code = Run(context.Background(), []string{"scan", "--system", "--output", filepath.Join(root, "limited.json"), "--max-packages", "1", "--json"}, &out, &errOut, nil); code != 3 {
		t.Fatalf("limited: %d %s", code, &out)
	}
	out.Reset()
	if code = Run(context.Background(), []string{"scan", "--system", "--output", output}, &out, &errOut, nil); code != 2 {
		t.Fatal("existing output replaced")
	}
}
