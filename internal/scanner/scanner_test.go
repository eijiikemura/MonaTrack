// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	spdxjson "github.com/spdx/tools-golang/json"
	"monatrack/internal/sbom"
)

func defaults(target string) Options {
	return Options{Target: target, Extractors: strings.Split(DefaultExtractors, ","), MaxFileSize: DefaultMaxFileSize, MaxInodes: DefaultMaxInodes}
}
func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestScanRoundTrip(t *testing.T) {
	r, err := Scan(context.Background(), defaults("../../testdata/scan-project"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Coverage.Status != "complete" || r.Coverage.Packages < 3 || r.Coverage.ExtractedFiles != 3 || r.Coverage.CompletedAt.Before(r.Coverage.StartedAt) {
		t.Fatalf("%+v", r.Coverage)
	}
	var meta struct {
		Scan Coverage `json:"monatrack_scan"`
	}
	if err := json.Unmarshal([]byte(r.Document.DocumentComment), &meta); err != nil || meta.Scan.Target == "" {
		t.Fatalf("%+v %v", meta, err)
	}
	var buf bytes.Buffer
	if err := spdxjson.Write(r.Document, &buf); err != nil {
		t.Fatal(err)
	}
	ps, err := sbom.ReadSPDX(&buf)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, p := range ps {
		if p.SkipReason == "" {
			found[p.QueryName+"@"+p.Version] = true
		}
	}
	for _, name := range []string{"lodash@4.17.20", "github.com/google/uuid@1.6.0", "jinja2@2.11.2"} {
		if !found[name] {
			t.Errorf("missing %s in %+v", name, ps)
		}
	}
}
func TestScanInvalidOptions(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "file", "x")
	for _, target := range []string{"", filepath.Join(dir, "missing"), filepath.Join(dir, "file")} {
		if _, err := Scan(context.Background(), defaults(target)); err == nil {
			t.Fatalf("accepted %q", target)
		}
	}
	opts := defaults(dir)
	opts.Extractors = []string{"windows/ospackages"}
	if _, err := Scan(context.Background(), opts); err == nil {
		t.Fatal("unsupported plugin accepted")
	}
	opts = defaults(dir)
	opts.MaxInodes = 0
	if _, err := Scan(context.Background(), opts); err == nil {
		t.Fatal("limit ignored")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Scan(ctx, defaults(dir)); err != context.Canceled {
		t.Fatalf("%v", err)
	}
}
func TestPartialScan(t *testing.T) {
	for _, tt := range []struct {
		name, file, body string
		max              int64
	}{
		{"broken npm", "package-lock.json", "{SECRET_SOURCE_TEXT", DefaultMaxFileSize},
		{"oversize", "package-lock.json", strings.Repeat(" ", 100), 64},
		{"missing include", "requirements.txt", "-r missing.txt\njinja2==2.11.2", DefaultMaxFileSize},
		{"escaping include", "requirements.txt", "-r ../outside.txt\njinja2==2.11.2", DefaultMaxFileSize},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, tt.file, tt.body)
			opts := defaults(dir)
			opts.MaxFileSize = tt.max
			r, err := Scan(context.Background(), opts)
			if err != nil {
				t.Fatal(err)
			}
			if r.Coverage.Status != "partial" || len(r.Coverage.Issues) == 0 {
				t.Fatalf("%+v", r.Coverage)
			}
			if strings.Contains(r.Document.DocumentComment, "SECRET_SOURCE_TEXT") {
				t.Fatal("source text leaked")
			}
		})
	}
}
func TestExclusionsAndInodeLimit(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{".git", "node_modules"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0700); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, sub), "package-lock.json", "broken")
	}
	r, err := Scan(context.Background(), defaults(dir))
	if err != nil {
		t.Fatal(err)
	}
	if r.Coverage.Status != "complete" || r.Coverage.Packages != 0 {
		t.Fatalf("%+v", r.Coverage)
	}
	opts := defaults(dir)
	opts.MaxInodes = 1
	if _, err := Scan(context.Background(), opts); err == nil {
		t.Fatal("inode limit ignored")
	}
}
func TestSecondaryFileLimits(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "requirements.txt", "-r included.txt\njinja2==2.11.2")
	write(t, dir, "included.txt", strings.Repeat(" ", 200))
	opts := defaults(dir)
	opts.MaxFileSize = 100
	r, err := Scan(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if r.Coverage.Status != "partial" {
		t.Fatalf("included file limit bypassed: %+v", r.Coverage)
	}
}
func TestPermissionFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "denied"), 0000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(filepath.Join(dir, "denied"), 0700)
	if _, err := os.ReadDir(filepath.Join(dir, "denied")); err == nil {
		t.Skip("permissions not enforced (root or host ACL)")
	}
	if _, err := Scan(context.Background(), defaults(dir)); err == nil {
		t.Fatal("permission error presented as success")
	}
}
func TestSymlinkIsNotFollowed(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	write(t, outside, "package-lock.json", "invalid")
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	r, err := Scan(context.Background(), defaults(dir))
	if err != nil {
		t.Fatal(err)
	}
	if r.Coverage.Packages != 0 || r.Coverage.Status != "complete" {
		t.Fatalf("%+v", r.Coverage)
	}
	write(t, dir, "requirements.txt", "-r link/requirements.txt")
	r, err = Scan(context.Background(), defaults(dir))
	if err != nil {
		t.Fatal(err)
	}
	if r.Coverage.Status != "partial" {
		t.Fatal("referenced symlink not reported")
	}
}

func TestUnpinnedRequirementsNeverBecomeExactVersions(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "requirements.txt", "django>=3.0\njinja2==2.11.*\nrequests\n")
	r, err := Scan(context.Background(), defaults(dir))
	if err != nil {
		t.Fatal(err)
	}
	if r.Coverage.Status != "partial" {
		t.Fatal("range was presented as exact inventory")
	}
	var buf bytes.Buffer
	spdxjson.Write(r.Document, &buf)
	ps, err := sbom.ReadSPDX(&buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if p.SkipReason == "" {
			t.Fatalf("range queried as exact: %+v", p)
		}
	}
}

func TestRepositoryURLCredentialsNotExported(t *testing.T) {
	dir := t.TempDir()
	// Synthetic marker only; no real credentials.
	write(t, dir, "package-lock.json", `{"lockfileVersion":3,"packages":{"node_modules/example":{"version":"1.0.0","resolved":"git+https://example-user:PLACEHOLDER_CREDENTIAL@example.org/repo.git#0123456789012345678901234567890123456789"}}}`)
	r, err := Scan(context.Background(), defaults(dir))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := spdxjson.Write(r.Document, &buf); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "PLACEHOLDER_CREDENTIAL") {
		t.Fatal("URL credentials exported")
	}
}
