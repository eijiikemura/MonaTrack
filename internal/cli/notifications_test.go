// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"bytes"
	"context"
	"fmt"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fixedQuerier struct{ fail bool }

func (q fixedQuerier) Query(context.Context, osv.Query) ([]osv.Vulnerability, error) {
	if q.fail {
		return nil, fmt.Errorf("DO-NOT-LOG-ME")
	}
	return []osv.Vulnerability{{ID: "GHSA-demo", Severity: []osv.Severity{{Type: "CVSS_V3", Score: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"}}}}, nil
}
func TestCLINotificationExitHistoryAndSecrets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte(`schema_version: 1
notifications:
  slack:
    enabled: true
    webhook: {env: MONATRACK_CLI_TEST_WEBHOOK}
`), 0600)
	t.Setenv("MONATRACK_CLI_TEST_WEBHOOK", "DO-NOT-LOG-ME")
	for _, tc := range []struct {
		notify, fail bool
		exit         int
	}{{false, false, 1}, {true, true, 6}} {
		var out, err bytes.Buffer
		args := []string{"check", "--sbom", "../../sample.spdx.json", "--config", path}
		if tc.notify {
			args = append(args, "--notify")
		}
		code := Run(context.Background(), args, &out, &err, fixedQuerier{tc.fail})
		if code != tc.exit || strings.Contains(out.String()+err.String(), "DO-NOT-LOG-ME") {
			t.Fatal(code, err.String())
		}
	}
	db, e := (history.Store{Dir: path + ".data"}).Read(context.Background())
	if e != nil || len(db.Records) != 2 || db.Records[0].Status != "failed" || len(db.Baselines) != 1 || db.Records[0].Notifications[0].Status != "failed" {
		t.Fatal("CLI persistence", e)
	}
	// A fresh scope and invalid secret produce finding + notification failure = 5.
	path2 := filepath.Join(dir, "other.yaml")
	b, _ := os.ReadFile(path)
	os.WriteFile(path2, b, 0600)
	var out, err bytes.Buffer
	if code := Run(context.Background(), []string{"check", "--sbom", "../../sample.spdx.json", "--config", path2, "--notify"}, &out, &err, fixedQuerier{}); code != 5 {
		t.Fatal(code)
	}
}

func TestCorruptHistoryFailsBeforeQueriesAndPartialExit(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	os.WriteFile(cfg, []byte("schema_version: 1\n"), 0600)
	os.MkdirAll(cfg+".data", 0700)
	os.WriteFile(filepath.Join(cfg+".data", "history.json"), []byte("broken"), 0600)
	var out, err bytes.Buffer
	if code := Run(context.Background(), []string{"check", "--sbom", "../../sample.spdx.json", "--config", cfg}, &out, &err, nil); code != 2 || !strings.Contains(err.String(), "history_load_failed") {
		t.Fatal(code, err.String())
	}
	sb := filepath.Join(dir, "partial.json")
	os.WriteFile(sb, []byte(`{"spdxVersion":"SPDX-2.3","comment":"{\"monatrack_scan\":{\"status\":\"partial\"}}","packages":[{"name":"x","versionInfo":"1","externalRefs":[{"referenceType":"purl","referenceLocator":"pkg:npm/x@1"}]}]}`), 0600)
	out.Reset()
	err.Reset()
	if code := Run(context.Background(), []string{"check", "--sbom", sb}, &out, &err, cleanQuerier{}); code != 3 {
		t.Fatal("partial result returned success", code)
	}
}

type cleanQuerier struct{}

func (cleanQuerier) Query(context.Context, osv.Query) ([]osv.Vulnerability, error) { return nil, nil }

type lowSeverityQuerier struct{}

func (lowSeverityQuerier) Query(context.Context, osv.Query) ([]osv.Vulnerability, error) {
	return []osv.Vulnerability{{ID: "GHSA-low", Severity: []osv.Severity{{Type: "CVSS_V3", Score: "CVSS:3.1/AV:L/AC:H/PR:H/UI:R/S:U/C:L/I:N/A:N"}}}}, nil
}
func TestCLICriticalFilterDoesNotSendLowOrReadSecret(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yaml")
	if e := os.WriteFile(p, []byte("notifications:\n  slack:\n    enabled: true\n    severity:\n      levels: [critical]\n    webhook: {env: MONATRACK_MISSING_FILTER_TEST_SECRET}\n"), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("MONATRACK_MISSING_FILTER_TEST_SECRET", "")
	var out, err bytes.Buffer
	if code := Run(context.Background(), []string{"check", "--sbom", "../../sample.spdx.json", "--config", p, "--notify"}, &out, &err, lowSeverityQuerier{}); code != 1 {
		t.Fatal(code, err.String())
	}
	db, e := (history.Store{Dir: p + ".data"}).Read(context.Background())
	if e != nil || len(db.Deliveries) != 0 || len(db.Baselines) == 0 || !strings.Contains(out.String(), "Low") {
		t.Fatal("filter changed diagnosis or reserved a notification", e, out.String())
	}
}
