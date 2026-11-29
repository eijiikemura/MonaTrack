// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"monatrack/internal/history"
	"monatrack/internal/storage"
	"monatrack/internal/vulnerability"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

func (s *Service) restoreHistory() {
	ctx, stop := context.WithTimeout(s.ctx, 3*time.Second)
	defer stop()
	db, err := s.store.Read(ctx)
	if err != nil {
		s.historyProblem = "history_load_failed"
		return
	}
	for scope, b := range db.Baselines {
		s.lastSuccess[scope] = b.At
	}
	for _, r := range db.Records {
		if r.ScheduleKey != "" && r.Status == "completed" {
			if old := s.lastSuccess[r.ScheduleKey]; r.CompletedAt.After(old) {
				s.lastSuccess[r.ScheduleKey] = r.CompletedAt
			}
		}
	}
	for _, r := range db.Records {
		if r.Status == "completed" && r.Report != nil {
			s.publishReport(r)
			break
		}
	}
}
func historySummary(r history.Record) HistorySummary {
	result := HistorySummary{ID: r.ID, Source: r.Source, CompletedAt: r.CompletedAt.Format(time.RFC3339), Status: r.Status, Scheduled: r.Scheduled, ErrorCode: r.ErrorCode, Partial: r.Partial, NotificationStatus: "none"}
	if r.Report != nil {
		for _, p := range r.Report.Results {
			count, _ := vulnerability.Count(p)
			result.Findings += count
		}
	}
	for _, c := range r.Changes {
		if r.Report != nil && (c.State == "new" || c.State == "known") && !changeActionable(*r.Report, c) {
			continue
		}
		switch c.State {
		case "new":
			result.New++
		case "known":
			result.Known++
		case "resolved":
			result.Resolved++
		case "unverified":
			result.Unverified++
		}
	}
	for _, d := range r.Notifications {
		if result.NotificationStatus == "none" {
			result.NotificationStatus = "sent"
		}
		if d.Status == "failed" {
			result.NotificationStatus = "failed"
		}
		if d.Status == "unknown" || d.Status == "sending" {
			result.NotificationStatus = "unknown"
		}
	}
	return result
}
func (s *Service) ListHistory() ([]HistorySummary, error) {
	ctx, stop := context.WithTimeout(s.ctx, 3*time.Second)
	defer stop()
	db, err := s.store.Read(ctx)
	if err != nil {
		return nil, errors.New("history_load_failed")
	}
	s.mu.Lock()
	s.historyProblem = ""
	s.mu.Unlock()
	result := []HistorySummary{}
	for _, r := range db.Records {
		result = append(result, historySummary(r))
	}
	return result, nil
}
func (s *Service) GetHistory(id string) (HistoryDetail, error) {
	ctx, stop := context.WithTimeout(s.ctx, 3*time.Second)
	defer stop()
	db, err := s.store.Read(ctx)
	if err != nil {
		return HistoryDetail{}, errors.New("history_load_failed")
	}
	for _, r := range db.Records {
		if r.ID == id {
			report := CheckReport{Packages: []PackageResult{}}
			if r.Report != nil {
				report = reportView(*r.Report, r)
			}
			return HistoryDetail{historySummary(r), report, r.Changes, r.Notifications}, nil
		}
	}
	return HistoryDetail{}, errors.New("history_not_found")
}

var digestPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

func (s *Service) ExportHistorySBOM(id string) (string, error) {
	ctx, stop := context.WithTimeout(s.ctx, 5*time.Second)
	defer stop()
	db, err := s.store.Read(ctx)
	if err != nil {
		return "", errors.New("history_load_failed")
	}
	digest := ""
	for _, r := range db.Records {
		if r.ID == id {
			digest = r.SBOMHash
			break
		}
	}
	if !digestPattern.MatchString(digest) {
		return "", errors.New("history_not_found")
	}
	data, err := os.ReadFile(filepath.Join(s.store.Dir, "sboms", digest+".spdx.json"))
	sum := sha256.Sum256(data)
	if err != nil || hex.EncodeToString(sum[:]) != digest {
		return "", errors.New("history_load_failed")
	}
	path, err := s.pick(s.dialogs.Export)
	if err != nil || path == "" {
		return path, err
	}
	if err = storage.Create(s.ctx, path, func(w io.Writer) error { _, err := w.Write(data); return err }); err != nil {
		return "", errors.New("export_failed")
	}
	return path, nil
}
