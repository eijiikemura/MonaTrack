// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package history

import (
	"context"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/vulnerability"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func report(id string, aliases ...string) vulnerability.Report {
	r := vulnerability.Report{CompletedAt: time.Now().UTC(), Results: []vulnerability.Result{{Package: sbom.Package{Name: "lodash", QueryName: "lodash", Ecosystem: "npm", Version: "1"}}}}
	if id != "" {
		r.Results[0].Vulnerabilities = []osv.Vulnerability{{ID: id, Aliases: aliases}}
	}
	return r
}
func TestConservativeDiffAndAliases(t *testing.T) {
	now := time.Now()
	changes, old := Compare(nil, report("GHSA-one", "CVE-ONE"), true, now)
	if changes[0].State != "new" {
		t.Fatal(changes)
	}
	changes, next := Compare(old, report("CVE-ONE"), true, now.Add(time.Hour))
	if changes[0].State != "known" || changes[0].EventID != old[0].EventID {
		t.Fatal(changes)
	}
	again, _ := Compare(next, report("GHSA-one"), true, now.Add(2*time.Hour))
	if again[0].State != "known" || again[0].EventID != old[0].EventID {
		t.Fatal("lost historical alias", again)
	}
	for _, partial := range []bool{true, false} {
		r := report("")
		if !partial {
			r.Results = nil
		}
		changes, b := Compare(next, r, false, now)
		if changes[0].State != "unverified" || len(b) != 1 {
			t.Fatal(changes)
		}
	}
	r := report("")
	r.Results = append(r.Results, vulnerability.Result{Package: sbom.Package{Name: "lodash", SkipReason: "unsupported"}})
	changes, _ = Compare(next, r, true, now)
	if changes[0].State != "unverified" {
		t.Fatal(changes)
	}
	changes, b := Compare(next, report(""), true, now)
	if changes[0].State != "resolved" || len(b) != 0 {
		t.Fatal(changes)
	}
	changes, _ = Compare(b, report("GHSA-one"), true, now.Add(2*time.Hour))
	if changes[0].State != "new" || changes[0].EventID == old[0].EventID {
		t.Fatal(changes)
	}
}
func TestStoreRestartClaimsAndRetention(t *testing.T) {
	ctx := context.Background()
	s := Store{Dir: t.TempDir()}
	r := report("GHSA-one")
	rec, e := s.Commit(ctx, Record{Scope: "a", Status: "completed", CompletedAt: r.CompletedAt, Report: &r}, []byte("snapshot"), 2)
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	counts := make(chan int, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, e := s.Claim(ctx, rec.ID, "a", "slack", rec.Changes)
			if e != nil {
				t.Error(e)
			}
			counts <- len(c)
		}()
	}
	wg.Wait()
	close(counts)
	total := 0
	for n := range counts {
		total += n
	}
	if total != 1 {
		t.Fatal("duplicate reservation", total)
	}
	restarted := Store{Dir: s.Dir}
	c, e := restarted.Claim(ctx, rec.ID, "a", "slack", rec.Changes)
	if e != nil || len(c) != 0 {
		t.Fatal("crashed send replayed", c, e)
	}
	if e := s.FinishDelivery(ctx, rec.ID, "a", "slack", "failed", "rejected", rec.Changes); e != nil {
		t.Fatal(e)
	}
	c, e = s.Claim(ctx, rec.ID, "a", "slack", rec.Changes)
	if e != nil || len(c) != 1 {
		t.Fatal("definite failure not retryable", c, e)
	}
	rec2, e := s.Commit(ctx, Record{Scope: "a", Status: "completed", CompletedAt: time.Now(), Report: &r}, []byte("snapshot"), 2)
	if e != nil || rec2.Changes[0].State != "known" {
		t.Fatal(rec2, e)
	}
	_, e = s.Commit(ctx, Record{Scope: "b", Status: "completed", CompletedAt: time.Now(), Report: &r}, []byte("other"), 2)
	if e != nil {
		t.Fatal(e)
	}
	db, e := s.Read(ctx)
	if e != nil || len(db.Records) != 2 || len(db.Baselines) != 2 {
		t.Fatal(db, e)
	}
	p := filepath.Join(s.Dir, "history.json")
	if e = os.WriteFile(p, []byte("broken"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Commit(ctx, Record{}, nil, 2); e == nil {
		t.Fatal("corrupt history overwritten")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "broken" {
		t.Fatal("corruption erased")
	}
}
func TestScopeSeparatesTargetsAndLimits(t *testing.T) {
	a := Scope("scan", "/a", []string{"b", "c"}, 16, 100)
	if a != Scope("scan", "/a", []string{"c", "b"}, 16, 100) || a == Scope("scan", "/a", []string{"b"}, 16, 100) || a == Scope("scan", "/b", []string{"b", "c"}, 16, 100) {
		t.Fatal("scope collision")
	}
}
