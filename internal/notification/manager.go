// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"context"
	"monatrack/internal/history"
	"monatrack/internal/triage"
	"time"
)

type Outcome struct {
	Channel   string `json:"channel"`
	Status    string `json:"status"`
	ErrorCode string `json:"errorCode"`
}
type Manager struct {
	Store      history.Store
	Notifiers  []Notifier
	Conditions Conditions
	Filters    ChannelFilters
	Language   string
}

func (m Manager) Deliver(ctx context.Context, r history.Record) []Outcome {
	results := []Outcome{}
	if len(m.Notifiers) == 0 {
		return results
	}
	rules, err := (triage.Store{Dir: m.Store.Dir}).Read(ctx)
	if err != nil {
		return []Outcome{{Status: "failed", ErrorCode: "triage_load_failed"}}
	}
	r = rules.Record(r)
	r.Changes = rules.NotificationChanges(r)
	// Read once for retry eligibility; Claim still atomically enforces deduplication.
	db, e := m.Store.Read(ctx)
	if e != nil {
		return []Outcome{{Status: "failed", ErrorCode: "notification_history_failed"}}
	}
	getAssessment := newAssessmentLookup(r)
	for _, n := range m.Notifiers {
		candidates, filterErr := m.filterCandidates(getAssessment, candidates(r, db, n.Name(), m.Conditions), n.Name())
		if filterErr != nil {
			results = append(results, Outcome{n.Name(), "failed", "notification_filter_invalid"})
			continue
		}
		if len(candidates) == 0 {
			continue
		}
		channelCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		claimed, e := m.Store.Claim(channelCtx, r.ID, r.Scope, n.Name(), candidates)
		if e != nil {
			cancel()
			results = append(results, Outcome{n.Name(), "failed", "notification_history_failed"})
			continue
		}
		if len(claimed) == 0 {
			cancel()
			continue
		}
		result := n.Notify(channelCtx, makeMessage(r, claimed, m.Language, getAssessment))
		cancel()
		if result.Status != "sent" && result.Status != "failed" && result.Status != "unknown" {
			result = Result{"unknown", "notification_delivery_uncertain"}
		}
		save, stop := context.WithTimeout(context.Background(), 3*time.Second)
		e = m.Store.FinishDelivery(save, r.ID, r.Scope, n.Name(), result.Status, result.ErrorCode, claimed)
		stop()
		if e != nil {
			result = Result{"unknown", "notification_history_failed"}
		}
		results = append(results, Outcome{n.Name(), result.Status, result.ErrorCode})
	}
	return results
}
