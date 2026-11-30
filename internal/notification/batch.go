// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"context"
	"monatrack/internal/history"
	"monatrack/internal/triage"
	"time"
)

func candidates(r history.Record, db history.Database, channel string, conditions Conditions) []history.Change {
	result := []history.Change{}
	if r.Status == "completed" && conditions.New {
		for _, c := range r.Changes {
			if c.State == "new" {
				result = append(result, c)
			} else if c.State == "known" {
				if d, ok := db.Deliveries[r.Scope+":"+channel+":"+c.EventID]; ok && d.Status == "failed" {
					result = append(result, c)
				}
			}
		}
	}
	event := ""
	if r.Status == "failed" && conditions.Failure {
		event = "failure:" + r.ID
	}
	if r.Status == "completed" && conditions.Success {
		event = "success:" + r.ID
	}
	if r.Status == "test" {
		event = "test:" + r.ID
	}
	if event != "" {
		result = append(result, history.Change{EventID: event, State: "new"})
	}
	return result
}

// DeliverBatch combines notifications while reserving and completing each original
// scope independently, preserving partial failures and restart deduplication.
func (m Manager) DeliverBatch(ctx context.Context, records []history.Record) []Outcome {
	out := []Outcome{}
	if len(m.Notifiers) == 0 || len(records) == 0 {
		return out
	}
	rules, err := (triage.Store{Dir: m.Store.Dir}).Read(ctx)
	if err != nil {
		return []Outcome{{Status: "failed", ErrorCode: "triage_load_failed"}}
	}
	db, e := m.Store.Read(ctx)
	if e != nil {
		return []Outcome{{Status: "failed", ErrorCode: "notification_history_failed"}}
	}
	type reservation struct {
		record  history.Record
		changes []history.Change
	}
	for _, n := range m.Notifiers {
		sendCtx, stop := context.WithTimeout(ctx, 30*time.Second)
		reserved := []reservation{}
		message := Message{ID: records[0].ID, Kind: "findings", Language: m.Language, At: records[len(records)-1].CompletedAt}
		for _, r := range records {
			r = rules.Record(r)
			r.Changes = rules.NotificationChanges(r)
			getAssessment := newAssessmentLookup(r)
			cc, filterErr := m.filterCandidates(getAssessment, candidates(r, db, n.Name(), m.Conditions), n.Name())
			if filterErr != nil {
				out = append(out, Outcome{n.Name(), "failed", "notification_filter_invalid"})
				break
			}
			if len(cc) == 0 {
				continue
			}
			claimed, e := m.Store.Claim(sendCtx, r.ID, r.Scope, n.Name(), cc)
			if e != nil {
				out = append(out, Outcome{n.Name(), "failed", "notification_history_failed"})
				continue
			}
			if len(claimed) == 0 {
				continue
			}
			reserved = append(reserved, reservation{r, claimed})
			message.Groups = append(message.Groups, makeMessage(r, claimed, m.Language, getAssessment))
		}
		if len(reserved) == 0 {
			stop()
			continue
		}
		result := n.Notify(sendCtx, message)
		stop()
		if result.Status != "sent" && result.Status != "failed" && result.Status != "unknown" {
			result = Result{"unknown", "notification_delivery_uncertain"}
		}
		for _, r := range reserved {
			save, done := context.WithTimeout(context.Background(), 3*time.Second)
			e := m.Store.FinishDelivery(save, r.record.ID, r.record.Scope, n.Name(), result.Status, result.ErrorCode, r.changes)
			done()
			if e != nil {
				result = Result{"unknown", "notification_history_failed"}
			}
		}
		out = append(out, Outcome{n.Name(), result.Status, result.ErrorCode})
	}
	return out
}
