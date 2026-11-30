// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"context"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/vulnerability"
	"testing"
	"time"
)

type fakeNotifier struct {
	name     string
	result   Result
	messages []Message
}

func (f *fakeNotifier) Name() string { return f.name }
func (f *fakeNotifier) Notify(_ context.Context, m Message) Result {
	f.messages = append(f.messages, m)
	return f.result
}
func diagnosis() vulnerability.Report {
	return vulnerability.Report{CompletedAt: time.Now().UTC(), Results: []vulnerability.Result{{Package: sbom.Package{Name: "demo", QueryName: "demo", Version: "1.0", Ecosystem: "npm"}, Vulnerabilities: []osv.Vulnerability{{ID: "GHSA-demo", Severity: []osv.Severity{{Type: "CVSS_V3", Score: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"}}}, {ID: "GHSA-second", Severity: []osv.Severity{{Type: "CVSS_V3", Score: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"}}}}}}}
}
func commitDiagnosis(t *testing.T, store history.Store, status string) *history.Record {
	t.Helper()
	r := diagnosis()
	record, e := store.Commit(context.Background(), history.Record{Scope: "app", Source: "/srv/app", Status: status, CompletedAt: r.CompletedAt, Report: &r}, nil, 100)
	if e != nil {
		t.Fatal(e)
	}
	return &record
}
func TestManagerBatchPartialFailureAndRestartDeduplication(t *testing.T) {
	ctx := context.Background()
	store := history.Store{Dir: t.TempDir()}
	slack := &fakeNotifier{name: "slack", result: Result{"failed", "notification_rejected"}}
	email := &fakeNotifier{name: "email", result: Result{"sent", ""}}
	m := Manager{Store: store, Notifiers: []Notifier{slack, email}, Conditions: DefaultConditions(), Language: "ja"}
	r := commitDiagnosis(t, store, "completed")
	out := m.Deliver(ctx, *r)
	if len(out) != 2 || out[0].Status != "failed" || out[1].Status != "sent" || len(email.messages) != 1 || len(email.messages[0].Findings) != 2 || !email.messages[0].Findings[0].New || email.messages[0].Findings[0].Severity == "" {
		t.Fatal(out, email.messages)
	}
	r = commitDiagnosis(t, store, "completed")
	slack.result = Result{"sent", ""}
	out = m.Deliver(ctx, *r)
	if len(slack.messages) != 2 || len(email.messages) != 1 || len(out) != 1 || out[0].Status != "sent" || slack.messages[1].Findings[0].New {
		t.Fatal("retry/dedup", out)
	}
	// A fresh manager sharing the persisted history must not repeat known findings.
	restart := Manager{Store: history.Store{Dir: store.Dir}, Notifiers: []Notifier{slack, email}, Conditions: DefaultConditions()}
	r = commitDiagnosis(t, store, "completed")
	if len(restart.Deliver(ctx, *r)) != 0 {
		t.Fatal("repeated known findings")
	}
}
func TestManagerConditionsInitialDetectionAndUnknown(t *testing.T) {
	ctx := context.Background()
	store := history.Store{Dir: t.TempDir()}
	email := &fakeNotifier{name: "email", result: Result{"unknown", "notification_delivery_uncertain"}}
	m := Manager{Store: store, Notifiers: []Notifier{email}, Conditions: DefaultConditions()}
	r := commitDiagnosis(t, store, "completed")
	m.Deliver(ctx, *r)
	r = commitDiagnosis(t, store, "completed")
	if len(m.Deliver(ctx, *r)) != 0 {
		t.Fatal("unknown auto retried")
	}
	m.Conditions.Success = true
	m.Deliver(ctx, *r)
	if len(email.messages) != 2 || email.messages[1].Kind != "success" {
		t.Fatal("success condition")
	}
	m.Deliver(ctx, *r)
	if len(email.messages) != 2 {
		t.Fatal("same success replayed")
	}
	failed := commitDiagnosis(t, store, "failed")
	m.Deliver(ctx, *failed)
	if email.messages[len(email.messages)-1].Kind != "failure" {
		t.Fatal("failure not notified")
	}
	cancelled := commitDiagnosis(t, store, "cancelled")
	if len(m.Deliver(ctx, *cancelled)) != 0 {
		t.Fatal("cancel notified")
	}
	fresh := history.Store{Dir: t.TempDir()}
	m = Manager{Store: fresh, Notifiers: []Notifier{email}, Conditions: Conditions{}}
	r = commitDiagnosis(t, fresh, "completed")
	if len(m.Deliver(ctx, *r)) != 0 {
		t.Fatal("disabled condition")
	}
	m.Conditions = DefaultConditions()
	r = commitDiagnosis(t, fresh, "completed")
	if len(m.Deliver(ctx, *r)) != 0 {
		t.Fatal("old unnotified known findings sent")
	}
}

func TestNotificationCVSSMatchesPackageAndEcosystem(t *testing.T) {
	vector := "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"
	rows := []vulnerability.Result{}
	for _, eco := range []string{"npm", "PyPI"} {
		rows = append(rows, vulnerability.Result{Package: sbom.Package{Name: "demo", QueryName: "demo", Version: "1", Ecosystem: eco}, Vulnerabilities: []osv.Vulnerability{{ID: "CVE-example", Affected: []osv.Affected{{Package: osv.Package{Name: "demo", Ecosystem: eco}, Severity: []osv.Severity{{Type: "CVSS_V3", Score: vector}}}}}}})
	}
	rows[1].Vulnerabilities[0].Affected[0].Severity[0].Score = "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:N"
	m := makeMessage(history.Record{Report: &vulnerability.Report{Results: rows}}, []history.Change{{ID: "CVE-example", Package: "demo", Identity: "npm:demo", Versions: []string{"1"}, State: "new"}}, "en")
	if len(m.Findings) != 1 || m.Findings[0].Severity != "CVSS 3.1 base 9.8 (Critical)" {
		t.Fatalf("%+v", m)
	}
}
