// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"monatrack/internal/osv"
)

type recordedQueries struct{ queries []osv.Query }

func (r *recordedQueries) Query(_ context.Context, q osv.Query) ([]osv.Vulnerability, error) {
	r.queries = append(r.queries, q)
	return nil, nil
}
func TestScanThenCheck(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "sbom.spdx.json")
	var out, errs bytes.Buffer
	if code := Run(context.Background(), []string{"scan", "--target", "../../testdata/scan-project", "--output", dest}, &out, &errs, nil); code != 0 {
		t.Fatalf("exit %d: %s", code, &errs)
	}
	if !strings.Contains(out.String(), "Scan: complete; packages: 3") {
		t.Fatal(out.String())
	}
	before, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errs.Reset()
	if code := Run(context.Background(), []string{"scan", "--target", "../../testdata/scan-project", "--output", dest}, &out, &errs, nil); code != 2 {
		t.Fatal("existing output accepted")
	}
	after, _ := os.ReadFile(dest)
	if !bytes.Equal(before, after) {
		t.Fatal("existing output changed")
	}
	out.Reset()
	errs.Reset()
	client := &recordedQueries{}
	// SCALIBR's synthetic main container has no purl, and is explicitly unmatched.
	if code := Run(context.Background(), []string{"check", "--sbom", dest}, &out, &errs, client); code != 3 {
		t.Fatalf("exit %d: %s %s", code, &out, &errs)
	}
	if len(client.queries) != 3 {
		t.Fatalf("queries: %+v", client.queries)
	}
	for _, q := range client.queries {
		if q.Package.Name == "lodash" && q.Version != "4.17.20" {
			t.Fatal(q)
		}
	}
}
func TestScanPartialAndCancellation(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte("broken SECRET_TOKEN"), 0600); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "partial.json")
	var out, errs bytes.Buffer
	args := []string{"scan", "--target", dir, "--output", dest}
	if code := Run(context.Background(), args, &out, &errs, nil); code != 3 {
		t.Fatalf("exit %d: %s", code, &errs)
	}
	b, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b)+out.String()+errs.String(), "SECRET_TOKEN") {
		t.Fatal("source text leaked")
	}
	os.Remove(dest)
	out.Reset()
	errs.Reset()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if code := Run(ctx, args, &out, &errs, nil); code != 2 {
		t.Fatalf("canceled scan exit %d", code)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("canceled output exists")
	}
}
func TestScanRejectsArguments(t *testing.T) {
	for _, args := range [][]string{
		{"scan"}, {"scan", "--target", "."}, {"scan", "--target", ".", "--output", "x", "--timeout", "0"},
		{"scan", "--target", ".", "--output", "x", "--max-inodes", "0"}, {"scan", "--target", ".", "--output", "x", "extra"},
	} {
		var out, errs bytes.Buffer
		if code := Run(context.Background(), args, &out, &errs, nil); code != 2 {
			t.Fatalf("%v: exit %d", args, code)
		}
	}
}

func TestRepeatedExcludeAndTargetSummary(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"archive", "video"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "package-lock.json"), []byte("broken"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "requirements.txt"), []byte("requests==2.32.0"), 0600); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "output.json")
	var out, errs bytes.Buffer
	args := []string{"scan", "--target", dir, "--output", dest, "--exclude", "archive", "--exclude", "video"}
	if code := Run(context.Background(), args, &out, &errs, nil); code != 0 {
		t.Fatalf("exit %d: %s", code, &errs)
	}
	for _, want := range []string{`Excluded directory: "archive"`, `Excluded directory: "video"`, `"requirements.txt" (python/requirements): complete; packages: 1; unique: 1; issues: 0`, `Unique package identities across inputs: 1`} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %q in %s", want, &out)
		}
	}
}
