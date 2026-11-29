// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package assets

import (
	"context"
	"monatrack/internal/history"
	"monatrack/internal/notification"
	"monatrack/internal/osv"
	"monatrack/internal/triage"
	"testing"
)

func TestHoldingFindingExcludesActionAndNotificationsButFindsNewVulnerability(t *testing.T) {
	ctx := context.Background()
	s := setup(t)
	a := add(t, s, "A")
	register(t, s, a, "OS", fixture(t))
	b := add(t, s, "B")
	register(t, s, b, "OS", fixture(t))
	all := []osv.Vulnerability{{ID: "GHSA-held", Aliases: []string{"CVE-held"}}}
	calls := 0
	q := queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) { calls++; return all, nil })
	n := &capture{}
	manager := notification.Manager{Store: history.Store{Dir: s.Dir}, Notifiers: []notification.Notifier{n}, Conditions: notification.DefaultConditions()}
	run := func() (Batch, error) {
		rr := []history.Record{}
		batch, e := s.Check(ctx, CheckRequest{All: true, AllowNetwork: true}, q, 100, func(r history.Record) int { rr = append(rr, r); return 0 })
		manager.DeliverBatch(ctx, rr)
		return batch, e
	}
	batch, e := run()
	if e != nil {
		t.Fatal(e)
	}
	p := batch.Items[0].Record.Report.Results[0].Package
	// Fixture order is not assumed; choose the matched package.
	for _, r := range batch.Items[0].Record.Report.Results {
		if r.Package.SkipReason == "" {
			p = r.Package
			break
		}
	}
	r := triage.Request{AssetID: a.ID, Ecosystem: p.Ecosystem, Package: p.QueryName, Version: p.Version, VulnerabilityID: "GHSA-held", Status: "deferred", Reason: "Network control"}
	if _, e = s.SetFindingStatus(ctx, r); e != nil {
		t.Fatal(e)
	}
	o, e := s.Overview(ctx)
	if e != nil || o.Findings != 1 || o.Suppressed != 1 {
		t.Fatal(o, e)
	}
	n.messages = nil
	batch, e = run()
	if e != nil || len(n.messages) != 0 {
		t.Fatal(batch, e, n.messages)
	}
	if batch.Items[0].Code == 1 || batch.Items[1].Code != 1 {
		t.Fatal("hold leaked across assets", batch)
	}
	all = append(all, osv.Vulnerability{ID: "GHSA-new"})
	batch, e = run()
	if e != nil || len(n.messages) != 1 {
		t.Fatal(batch, e, n.messages)
	}
	for _, g := range n.messages[0].Groups {
		for _, v := range g.Findings {
			if v.ID == "GHSA-held" {
				t.Fatal("held vuln leaked into notification")
			}
		}
	}
	if calls != 3 {
		t.Fatal("package queries must continue to find other vulnerabilities", calls)
	}
	r.Status = "open"
	r.Reason = "Revisit"
	if _, e = s.SetFindingStatus(ctx, r); e != nil {
		t.Fatal(e)
	}
	o, e = s.Overview(ctx)
	if e != nil || o.Suppressed != 0 || o.Findings != 4 {
		t.Fatal(o, e)
	}
}
func TestUnknownFindingCannotBeHeld(t *testing.T) {
	s := setup(t)
	_, e := s.SetFindingStatus(context.Background(), triage.Request{AssetID: LocalID, Ecosystem: "npm", Package: "arbitrary", Version: "1", VulnerabilityID: "V", Status: "deferred", Reason: "x"})
	if e == nil {
		t.Fatal("accepted unobserved rule")
	}
}
