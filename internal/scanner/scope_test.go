// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const oneNPM = `{"lockfileVersion":3,"packages":{"node_modules/example":{"version":"1.0.0"}}}`

func TestExcludedDirectoryIsPrunedAndRecorded(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"archive", "archive-old", "nested", "nested/archive"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write(t, dir, "package-lock.json", oneNPM)
	write(t, filepath.Join(dir, "archive"), "package-lock.json", "broken input")
	write(t, filepath.Join(dir, "archive-old"), "package-lock.json", oneNPM)
	write(t, filepath.Join(dir, "nested/archive"), "package-lock.json", oneNPM)
	opts := defaults(dir)
	opts.Exclude = []string{"./archive/", "archive"}
	r, err := Scan(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if r.Coverage.Status != "complete" || r.Coverage.Packages != 3 || r.Coverage.ExtractedFiles != 3 {
		t.Fatalf("%+v", r.Coverage)
	}
	if r.Coverage.UniquePackages != 1 || len(r.Coverage.Targets) != 3 {
		t.Fatalf("duplicate identities not separated from occurrences: %+v", r.Coverage)
	}
	if len(r.Coverage.ExcludedDirectories) != 1 || r.Coverage.ExcludedDirectories[0] != "archive" {
		t.Fatalf("%+v", r.Coverage.ExcludedDirectories)
	}
	var saved struct {
		Scan Coverage `json:"monatrack_scan"`
	}
	if err := json.Unmarshal([]byte(r.Document.DocumentComment), &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Scan.Targets) != 3 || saved.Scan.UniquePackages != 1 || saved.Scan.SchemaVersion != 2 {
		t.Fatalf("summary not persisted: %+v", saved)
	}
	total := 0
	for _, s := range saved.Scan.Targets {
		total += s.Packages
		if s.Packages != 1 || s.UniquePackages != 1 || s.Runs != 1 || s.Status != "complete" {
			t.Fatalf("%+v", s)
		}
	}
	if total != saved.Scan.Packages {
		t.Fatal("target totals disagree with scan")
	}
}
func TestExcludedReferenceCannotBypassTraversalPolicy(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "archive"), 0700); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "requirements.txt", "-r archive/deps.txt\nrequests==2.32.0")
	write(t, filepath.Join(dir, "archive"), "deps.txt", "excluded-package==1.0.0")
	opts := defaults(dir)
	opts.Exclude = []string{"archive"}
	r, err := Scan(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if r.Coverage.Status != "partial" || r.Coverage.Packages != 1 {
		t.Fatalf("excluded include was read: %+v", r.Coverage)
	}
	issues, packages := 0, 0
	found := false
	for _, s := range r.Coverage.Targets {
		issues += s.Issues
		packages += s.Packages
		if s.Path == "archive/deps.txt" && s.Issues == 1 {
			found = true
		}
	}
	if !found || issues != len(r.Coverage.Issues) || packages != r.Coverage.Packages {
		t.Fatalf("%+v", r.Coverage.Targets)
	}
}
func TestExcludeValidation(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "file", "x")
	for _, excluded := range []string{"", ".", "..", "../outside", dir, "C:\\outside", "missing", "file", "*.old"} {
		t.Run(excluded, func(t *testing.T) {
			opts := defaults(dir)
			opts.Exclude = []string{excluded}
			if _, err := Scan(context.Background(), opts); err == nil {
				t.Fatalf("accepted %q", excluded)
			}
		})
	}
	if err := os.Mkdir(filepath.Join(dir, "directory with spaces,commas"), 0700); err != nil {
		t.Fatal(err)
	}
	opts := defaults(dir)
	opts.Exclude = []string{"directory with spaces,commas"}
	if _, err := Scan(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
}
func TestSummaryIncludesEmptyAndFailedInputs(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "requirements.txt", "")
	write(t, dir, "package-lock.json", "broken")
	r, err := Scan(context.Background(), defaults(dir))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Coverage.Targets) != 2 {
		t.Fatalf("%+v", r.Coverage)
	}
	for _, s := range r.Coverage.Targets {
		if s.Packages != 0 {
			t.Fatal(s)
		}
		if s.Path == "package-lock.json" && (s.Status != "partial" || s.Issues != 1) {
			t.Fatal(s)
		}
		if s.Path == "requirements.txt" && (s.Status != "complete" || s.Runs != 1) {
			t.Fatal(s)
		}
	}
}
func TestOversizedInputAppearsInSummary(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package-lock.json", oneNPM)
	opts := defaults(dir)
	opts.MaxFileSize = 4
	r, err := Scan(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Coverage.Targets) != 1 {
		t.Fatalf("%+v", r.Coverage)
	}
	s := r.Coverage.Targets[0]
	if s.Runs != 0 || s.Packages != 0 || s.Issues != 1 || s.Status != "partial" {
		t.Fatal(s)
	}
}
func TestPortableExclusionSeparators(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "nested", "archive"), 0700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "nested", "archive"), "package-lock.json", "broken")
	opts := defaults(dir)
	opts.Exclude = []string{`nested\archive`}
	r, err := Scan(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if r.Coverage.Status != "complete" || r.Coverage.ExtractedFiles != 0 || r.Coverage.ExcludedDirectories[0] != "nested/archive" {
		t.Fatalf("%+v", r.Coverage)
	}
}
