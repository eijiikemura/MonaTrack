// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"context"
	"monatrack/internal/history"
	"monatrack/internal/triage"
	"os"
	"path/filepath"
	"testing"
)

func TestManagerUsesCurrentHoldForStaleRecordsAndVersionChanges(t *testing.T) {
	ctx := context.Background()
	store := history.Store{Dir: t.TempDir()}
	record := commitDiagnosis(t, store, "completed")
	rules := triage.Store{Dir: store.Dir}
	for _, id := range []string{"GHSA-demo", "GHSA-second"} {
		if _, e := rules.Set(ctx, triage.Request{AssetID: "local", Ecosystem: "npm", Package: "demo", Version: "1.0", VulnerabilityID: id, Status: "deferred", Reason: "controlled"}, nil); e != nil {
			t.Fatal(e)
		}
	}
	n := &fakeNotifier{name: "email", result: Result{Status: "sent"}}
	m := Manager{Store: store, Notifiers: []Notifier{n}, Conditions: DefaultConditions()}
	if out := m.Deliver(ctx, *record); len(out) != 0 || len(n.messages) != 0 {
		t.Fatal("stale record bypassed a hold", out, n.messages)
	}
	report := diagnosis()
	report.Results[0].Package.Version = "2.0"
	for range 2 {
		current, e := store.Commit(ctx, history.Record{Scope: "app", Source: "app", Status: "completed", CompletedAt: report.CompletedAt, Report: &report}, nil, 100)
		if e != nil {
			t.Fatal(e)
		}
		m.DeliverBatch(ctx, []history.Record{current})
	}
	if len(n.messages) != 1 || len(n.messages[0].Groups) != 1 || len(n.messages[0].Groups[0].Findings) != 2 {
		t.Fatal("new unheld version notification/dedup failed", n.messages)
	}
}
func TestCorruptRulesDoNotSilentlyResumeAlerts(t *testing.T) {
	ctx := context.Background()
	store := history.Store{Dir: t.TempDir()}
	record := commitDiagnosis(t, store, "completed")
	os.WriteFile(filepath.Join(store.Dir, "triage.json"), []byte("broken"), 0600)
	n := &fakeNotifier{name: "email", result: Result{Status: "sent"}}
	m := Manager{Store: store, Notifiers: []Notifier{n}, Conditions: DefaultConditions()}
	for _, out := range [][]Outcome{m.Deliver(ctx, *record), m.DeliverBatch(ctx, []history.Record{*record})} {
		if len(out) != 1 || out[0].ErrorCode != "triage_load_failed" || len(n.messages) != 0 {
			t.Fatal(out, n.messages)
		}
	}
}
