// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package triage

import (
	"context"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/vulnerability"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScopedPersistenceAliasesAndReopen(t *testing.T) {
	ctx := context.Background()
	s := Store{Dir: t.TempDir()}
	req := Request{AssetID: "asset-a", Ecosystem: "PyPI", Package: "Example_Package", Version: "1.0", VulnerabilityID: "GHSA-fixture", Status: "deferred", Reason: "Compensating control"}
	if _, e := s.Set(ctx, req, []string{"CVE-fixture"}); e != nil {
		t.Fatal(e)
	}
	db, e := s.Read(ctx)
	if e != nil {
		t.Fatal(e)
	}
	p := sbom.Package{Ecosystem: "PyPI", QueryName: "example-package", Version: "1.0"}
	v := osv.Vulnerability{ID: "CVE-fixture"}
	if d := db.Lookup("asset-a", p, v); d.Status != "deferred" {
		t.Fatal(d)
	}
	if db.Lookup("asset-b", p, v).Status != "open" {
		t.Fatal("another asset suppressed")
	}
	p.Version = "2.0"
	if db.Lookup("asset-a", p, v).Status != "open" {
		t.Fatal("another version suppressed")
	}
	p.Version = "1.0"
	if db.Lookup("asset-a", p, osv.Vulnerability{ID: "OTHER"}).Status != "open" {
		t.Fatal("another vulnerability suppressed")
	}
	req.Status = "open"
	req.Reason = "Control withdrawn"
	req.VulnerabilityID = "CVE-fixture"
	if _, e = s.Set(ctx, req, []string{"GHSA-fixture"}); e != nil {
		t.Fatal(e)
	}
	db, e = s.Read(ctx)
	if e != nil || len(db.Decisions) != 1 || len(db.History) != 2 || db.History[1].PreviousStatus != "deferred" || db.Lookup("asset-a", p, v).Status != "open" {
		t.Fatal(db, e)
	}
}
func TestValidationCorruptionAndNoSideEffectsOnAbsentRules(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "absent")
	s := Store{Dir: dir}
	if _, e := s.Read(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(dir); !os.IsNotExist(e) {
		t.Fatal("empty read created profile")
	}
	req := Request{AssetID: "a", Ecosystem: "npm", Package: "x", Version: "1", VulnerabilityID: "ID", Status: "deferred"}
	if _, e := s.Set(ctx, req, nil); e == nil {
		t.Fatal("reason not required")
	}
	req.Reason = "approved control"
	req.Status = "resolved"
	if _, e := s.Set(ctx, req, nil); e == nil {
		t.Fatal("unsupported status")
	}
	os.MkdirAll(dir, 0700)
	os.WriteFile(filepath.Join(dir, "triage.json"), []byte("broken"), 0600)
	if _, e := s.Read(ctx); e == nil {
		t.Fatal("corruption ignored")
	}
}
func TestAnnotationKeepsEvidenceAndVersionSpecificNotification(t *testing.T) {
	ctx := context.Background()
	s := Store{Dir: t.TempDir()}
	if _, e := s.Set(ctx, Request{AssetID: "a", Ecosystem: "npm", Package: "x", Version: "1", VulnerabilityID: "V", Status: "accepted_risk", Reason: "controlled"}, nil); e != nil {
		t.Fatal(e)
	}
	db, _ := s.Read(ctx)
	raw := vulnerability.Report{Results: []vulnerability.Result{{Package: sbom.Package{Ecosystem: "npm", QueryName: "x", Version: "1"}, Vulnerabilities: []osv.Vulnerability{{ID: "V"}, {ID: "NEW"}}}}}
	report := db.Annotate("a", raw)
	if a, s := vulnerability.Count(report.Results[0]); a != 1 || s != 1 {
		t.Fatal(a, s)
	}
	if raw.Results[0].Handling != nil || len(report.Results[0].Vulnerabilities) != 2 {
		t.Fatal("evidence changed")
	}
	record := history.Record{AssetID: "a", Report: &report, Changes: []history.Change{{Identity: "npm:x", Package: "x", Versions: []string{"1", "2"}, ID: "V", State: "known", EventID: "old"}}}
	cc := db.NotificationChanges(record)
	if len(cc) != 1 || len(cc[0].Versions) != 1 || cc[0].Versions[0] != "2" || cc[0].State != "new" || cc[0].EventID == "old" {
		t.Fatal(cc)
	}
	changes, baseline := history.Compare(nil, report, true, time.Now())
	if len(changes) != 2 || len(baseline) != 2 {
		t.Fatal("held finding removed from baseline", changes)
	}
}
