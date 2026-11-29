// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"monatrack/internal/assets"
	"monatrack/internal/osv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type assetQuery struct{ calls int }

func (q *assetQuery) Query(context.Context, osv.Query) ([]osv.Vulnerability, error) {
	q.calls++
	return []osv.Vulnerability{{ID: "GHSA-test"}}, nil
}
func TestCatalogCLIWithoutGUI(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	if e := os.WriteFile(cfg, []byte("schema_version: 1\ndata_dir: ./data\n"), 0600); e != nil {
		t.Fatal(e)
	}
	q := &assetQuery{}
	run := func(args ...string) (int, string) {
		t.Helper()
		args = append(args, "--config", cfg)
		var out, err bytes.Buffer
		code := Run(context.Background(), args, &out, &err, q)
		if code == 2 {
			t.Log(err.String())
		}
		return code, out.String()
	}
	code, output := run("assets", "add", "--name", "Web Server A", "--type", "linux-server")
	var a assets.Asset
	if code != 0 || json.Unmarshal([]byte(output), &a) != nil || a.ID == "" {
		t.Fatal(code, output)
	}
	code, output = run("sbom", "import", "--asset", a.ID, "--file", "../../sample.spdx.json", "--name", "OS", "--collection", "os")
	var b assets.SBOM
	if code != 0 || json.Unmarshal([]byte(output), &b) != nil || b.AssetID != a.ID {
		t.Fatal(code, output)
	}
	if code, _ = run("check", "--all"); code != 1 || q.calls != 1 {
		t.Fatal(code, q.calls)
	}
	if code, _ = run("check", "--asset", a.ID); code != 1 {
		t.Fatal(code)
	}
	if code, _ = run("check", "--sbom-id", b.ID); code != 1 {
		t.Fatal(code)
	}
	code, output = run("assets", "list")
	if code != 0 || !strings.Contains(output, "Web Server A") {
		t.Fatal(code, output)
	}
	code, output = run("assets", "edit", "--id", a.ID, "--name", "Renamed")
	if code != 0 || !strings.Contains(output, "Renamed") {
		t.Fatal(code, output)
	}
	path := filepath.Join(dir, "export.json")
	if code, _ = run("sbom", "export", "--id", b.ID, "--output", path); code != 0 {
		t.Fatal(code)
	}
	if code, _ = run("sbom", "export", "--id", b.ID, "--output", path); code != 2 {
		t.Fatal("overwrote export")
	}
	if code, _ = run("check", "--all", "--sbom", "../../sample.spdx.json"); code != 2 {
		t.Fatal("accepted two targets")
	}
	if code, _ = run("assets", "delete", "--id", a.ID); code != 0 {
		t.Fatal(code)
	}
}
func TestEmptyCatalogCheckIsIncomplete(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	os.WriteFile(cfg, []byte("schema_version: 1\ndata_dir: ./data\n"), 0600)
	var out, err bytes.Buffer
	q := &assetQuery{}
	if code := Run(context.Background(), []string{"check", "--all", "--config", cfg}, &out, &err, q); code != 3 || q.calls != 0 {
		t.Fatal(code, out.String(), err.String())
	}
}

func TestCLIHandlingSuppressesFindingsInManagedAndLegacyChecks(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	os.WriteFile(cfg, []byte("schema_version: 1\ndata_dir: ./data\n"), 0600)
	var out, err bytes.Buffer
	q := &assetQuery{}
	run := func(args ...string) int {
		out.Reset()
		err.Reset()
		return Run(context.Background(), append(args, "--config", cfg), &out, &err, q)
	}
	if code := run("check", "--sbom", "../../sample.spdx.json"); code != 1 {
		t.Fatal(code, err.String())
	}
	if code := run("findings", "set", "--asset", "local", "--ecosystem", "npm", "--package", "lodash", "--version", "4.17.20", "--vuln", "GHSA-test", "--status", "deferred", "--reason", "controlled"); code != 0 {
		t.Fatal(code, err.String())
	}
	for _, args := range [][]string{{"check", "--all"}, {"check", "--sbom", "../../sample.spdx.json"}} {
		if code := run(args...); code != 3 || strings.Contains(out.String(), `"GHSA-test"`) || !strings.Contains(out.String(), "Deferred/accepted") {
			t.Fatal(code, out.String(), err.String())
		}
	}
	if code := run("findings", "history"); code != 0 || !strings.Contains(out.String(), "controlled") {
		t.Fatal(code, out.String(), err.String())
	}
	if code := run("findings", "set", "--asset", "local", "--ecosystem", "npm", "--package", "lodash", "--version", "4.17.20", "--vuln", "GHSA-test", "--status", "open"); code != 0 {
		t.Fatal(code, err.String())
	}
	if code := run("check", "--all"); code != 1 {
		t.Fatal(code, out.String(), err.String())
	}
}
