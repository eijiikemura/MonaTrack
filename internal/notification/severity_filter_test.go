// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"context"
	"math"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/severity"
	"monatrack/internal/vulnerability"
	"testing"
)

func TestSeverityFilterBoundariesAndDefaults(t *testing.T) {
	for _, score := range []float64{0, 0.1, 3.9, 4, 6.9, 7, 8.9, 9, 10, -1, 11, math.NaN()} {
		a := severity.Assessment{Score: &score}
		for _, threshold := range []struct {
			min    float64
			levels []string
		}{{7, []string{"critical", "high"}}, {4, []string{"critical", "high", "medium"}}} {
			if got := (SeverityFilter{Levels: threshold.levels}).Allows(a); got != (score >= threshold.min && score <= 10) {
				t.Fatalf("threshold %v score %v", threshold.min, score)
			}
		}
		want := score >= 0.1 && score <= 10
		if got := (SeverityFilter{}).Allows(a); got != want {
			t.Fatalf("default %v: %v", score, got)
		}
		if (SeverityFilter{Levels: []string{}}).Allows(a) {
			t.Fatalf("empty allows %v", score)
		}
		if got := (SeverityFilter{Levels: []string{"critical"}}).Allows(a); got != (score >= 9 && score <= 10) {
			t.Fatalf("critical %v", score)
		}
	}
	if (SeverityFilter{}).Allows(severity.Assessment{}) || !(SeverityFilter{IncludeUnknown: true}).Allows(severity.Assessment{}) {
		t.Fatal("unknown default/opt-in")
	}
	zero := 0.0
	if !(SeverityFilter{Levels: []string{"none"}}).Allows(severity.Assessment{Score: &zero}) {
		t.Fatal("explicit none")
	}
	for _, levels := range [][]string{{"unknown"}, {"critical", "critical"}, {"Critical"}} {
		if (SeverityFilter{Levels: levels}).Validate() == nil {
			t.Fatal("invalid accepted", levels)
		}
	}
	f := DefaultChannelFilters()
	c := f.Clone()
	c.Slack.Levels[0] = "none"
	if f.Slack.Levels[0] != "critical" || c.Email.Levels[0] != "critical" {
		t.Fatal("shared defaults")
	}
	if (SeverityFilter{Levels: []string{}}).Clone().Levels == nil {
		t.Fatal("empty lost")
	}
}

func severityDiagnosis() vulnerability.Report {
	r := diagnosis()
	r.Results[0].Vulnerabilities = nil
	vectors := []string{
		"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H",
		"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:N/A:N",
		"CVSS:3.1/AV:N/AC:L/PR:L/UI:R/S:C/C:L/I:L/A:N",
		"CVSS:3.1/AV:L/AC:H/PR:H/UI:R/S:U/C:L/I:N/A:N",
		"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:N",
	}
	for i, id := range []string{"critical", "high", "medium", "low", "none", "unknown"} {
		v := osv.Vulnerability{ID: id}
		if i < len(vectors) {
			v.Severity = []osv.Severity{{Type: "CVSS_V3", Score: vectors[i]}}
		}
		r.Results[0].Vulnerabilities = append(r.Results[0].Vulnerabilities, v)
	}
	return r
}
func commitSeverity(t *testing.T, s history.Store, scope, status string) history.Record {
	t.Helper()
	r := severityDiagnosis()
	record, e := s.Commit(context.Background(), history.Record{Scope: scope, Status: status, CompletedAt: r.CompletedAt, Report: &r}, nil, 100)
	if e != nil {
		t.Fatal(e)
	}
	return record
}
func TestSeverityChannelsFilterBeforeReservationAndKeepBaseline(t *testing.T) {
	ctx := context.Background()
	store := history.Store{Dir: t.TempDir()}
	slack := &fakeNotifier{name: "slack", result: Result{"sent", ""}}
	email := &fakeNotifier{name: "email", result: Result{"sent", ""}}
	m := Manager{Store: store, Notifiers: []Notifier{slack, email}, Conditions: DefaultConditions(), Filters: DefaultChannelFilters()}
	m.Filters.Slack.Levels = []string{"critical"}
	r := commitSeverity(t, store, "asset-a", "completed")
	if out := m.Deliver(ctx, r); len(out) != 2 {
		t.Fatal(out)
	}
	if len(slack.messages[0].Findings) != 1 || slack.messages[0].Findings[0].ID != "critical" || len(email.messages[0].Findings) != 4 {
		t.Fatal(slack.messages, email.messages)
	}
	db, e := store.Read(ctx)
	if e != nil || len(db.Deliveries) != 5 {
		t.Fatal("excluded reserved", db.Deliveries, e)
	}
	// Broadening the filter must not turn historical known findings into new ones.
	m.Filters.Slack.Levels = []string{"critical", "high", "medium", "low", "none"}
	m.Filters.Slack.IncludeUnknown = true
	r = commitSeverity(t, store, "asset-a", "completed")
	if out := m.Deliver(ctx, r); len(out) != 0 {
		t.Fatal("historical resend", out)
	}
	if len(r.Changes) != 6 {
		t.Fatal("baseline was filtered", r.Changes)
	}
}
func TestSeverityBatchEmptyUnknownAndPartialFailure(t *testing.T) {
	ctx := context.Background()
	s := history.Store{Dir: t.TempDir()}
	slack := &fakeNotifier{name: "slack", result: Result{"failed", "notification_rejected"}}
	email := &fakeNotifier{name: "email", result: Result{"sent", ""}}
	m := Manager{Store: s, Notifiers: []Notifier{slack, email}, Conditions: DefaultConditions(), Filters: ChannelFilters{Slack: SeverityFilter{Levels: []string{"critical"}}, Email: SeverityFilter{Levels: []string{}, IncludeUnknown: true}}}
	records := []history.Record{commitSeverity(t, s, "a", "completed"), commitSeverity(t, s, "b", "completed")}
	out := m.DeliverBatch(ctx, records)
	if len(out) != 2 || out[0].Status != "failed" || out[1].Status != "sent" {
		t.Fatal(out)
	}
	for _, group := range email.messages[0].Groups {
		if len(group.Findings) != 1 || group.Findings[0].ID != "unknown" {
			t.Fatal(group)
		}
	}
	db, _ := s.Read(ctx)
	if len(db.Deliveries) != 4 {
		t.Fatal(db.Deliveries)
	}
	// Failed known notifications must still satisfy the current severity filter.
	m.Filters.Slack.Levels = []string{}
	records = []history.Record{commitSeverity(t, s, "a", "completed"), commitSeverity(t, s, "b", "completed")}
	if out = m.DeliverBatch(ctx, records); len(out) != 0 {
		t.Fatal(out)
	}
	m.Filters.Slack.Levels = []string{"critical"}
	slack.result = Result{"sent", ""}
	if out = m.DeliverBatch(ctx, records); len(out) != 1 || out[0].Status != "sent" {
		t.Fatal(out)
	}
	if len(slack.messages) != 2 || len(email.messages) != 1 {
		t.Fatal("retry/dedup")
	}
}
func TestSeverityDoesNotFilterOperationalEventsOrDesktop(t *testing.T) {
	ctx := context.Background()
	s := history.Store{Dir: t.TempDir()}
	email := &fakeNotifier{name: "email", result: Result{"sent", ""}}
	m := Manager{Store: s, Notifiers: []Notifier{email}, Conditions: Conditions{New: true, Failure: true, Success: true}, Filters: ChannelFilters{Email: SeverityFilter{Levels: []string{}}}}
	for _, status := range []string{"failed", "completed", "test"} {
		r := commitSeverity(t, s, status, status)
		if out := m.Deliver(ctx, r); len(out) != 1 || len(email.messages[len(email.messages)-1].Findings) != 0 {
			t.Fatal(status, out, email.messages)
		}
	}
	desktop := &fakeNotifier{name: "desktop", result: Result{"sent", ""}}
	m.Notifiers = []Notifier{desktop}
	m.Conditions = DefaultConditions()
	m.Deliver(ctx, commitSeverity(t, s, "desktop", "completed"))
	if len(desktop.messages) != 1 || len(desktop.messages[0].Findings) != 6 {
		t.Fatal("desktop filtered")
	}
}

func TestSeverityMergedAliasesAndVersions(t *testing.T) {
	r := severityDiagnosis()
	rows := r.Results
	critical := rows[0].Vulnerabilities[0]
	critical.ID = "CVE-example"
	critical.Aliases = []string{"GHSA-example"}
	none := rows[0].Vulnerabilities[4]
	none.ID = "GHSA-example"
	none.Aliases = []string{"CVE-example"}
	rows[0].Vulnerabilities = []osv.Vulnerability{critical, none}
	a := newAssessmentLookup(history.Record{Report: &r})(history.Change{Identity: "npm:demo", ID: "GHSA-example", Aliases: []string{"CVE-example"}, Versions: []string{"1.0"}})
	if a.Score == nil || *a.Score != 9.8 {
		t.Fatal("alias rating lost", a)
	}
}
