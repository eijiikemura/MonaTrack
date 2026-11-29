// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"context"
	"monatrack/internal/history"
	"monatrack/internal/triage"
	"time"
)

func (s *Service) SaveFindingStatus(request triage.Request) (triage.Decision, error) {
	var saved triage.Decision
	e := s.assetMutation(func(ctx context.Context) error {
		var e error
		saved, e = s.assetStore().SetFindingStatus(ctx, request)
		return e
	})
	if e == nil {
		s.mu.Lock()
		s.refreshHandlingLocked()
		s.mu.Unlock()
	}
	return saved, e
}
func (s *Service) ListFindingStatuses() (triage.Database, error) {
	ctx, stop := context.WithTimeout(s.ctx, 3*time.Second)
	defer stop()
	return (triage.Store{Dir: s.store.Dir}).Read(ctx)
}

// Caller holds s.mu. Published raw evidence is immutable and re-annotated for the UI.
func (s *Service) publishReport(r history.Record) {
	s.currentRecord = &r
	s.report = reportView(*r.Report, r)
}
func (s *Service) refreshHandlingLocked() {
	if s.currentRecord == nil || s.currentRecord.Report == nil {
		return
	}
	ctx, stop := context.WithTimeout(s.ctx, 3*time.Second)
	defer stop()
	db, e := (triage.Store{Dir: s.store.Dir}).Read(ctx)
	if e != nil {
		s.historyProblem = "triage_load_failed"
		return
	}
	r := db.Record(*s.currentRecord)
	s.report = reportView(*r.Report, r)
	if len(db.History) > 0 {
		s.report.Summary.HandlingRevision = db.History[len(db.History)-1].Decision.UpdatedAt.Format(time.RFC3339Nano)
	}
}
