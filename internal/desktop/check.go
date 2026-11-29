// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	spdxjson "github.com/spdx/tools-golang/json"
	"monatrack/internal/assets"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/scanner"
	"monatrack/internal/storage"
	"monatrack/internal/triage"
	"monatrack/internal/vulnerability"
	"strings"
	"time"
)

func scanSummary(r *scanner.Result) *ScanSummary {
	v := &ScanSummary{Target: r.Coverage.Target, CompletedAt: r.Coverage.CompletedAt.Format(time.RFC3339), Status: r.Coverage.Status, Packages: r.Coverage.Packages, Unique: r.Coverage.UniquePackages, Excluded: append([]string{}, r.Coverage.ExcludedDirectories...), Targets: []Target{}, Issues: []Issue{}}
	for _, t := range r.Coverage.Targets {
		v.Targets = append(v.Targets, Target{t.Path, t.Extractor, t.Packages, t.UniquePackages, t.Issues, t.Status})
	}
	for _, i := range r.Coverage.Issues {
		v.Issues = append(v.Issues, Issue{i.Path, i.Plugin, i.Reason})
	}
	return v
}
func reportView(report vulnerability.Report, record history.Record) CheckReport {
	view := CheckReport{Summary: &CheckSummary{AssetID: record.AssetID, SBOMID: record.SBOMID, HistoryID: record.ID, Source: record.Source, CompletedAt: report.CompletedAt.Format(time.RFC3339), Packages: len(report.Results)}, Packages: []PackageResult{}}
	ids := map[string]bool{}
	for _, r := range report.Results {
		name := r.Package.QueryName
		if name == "" {
			name = r.Package.Name
		}
		row := PackageResult{Name: name, Version: r.Package.Version, Ecosystem: r.Package.Ecosystem, SkipReason: r.Package.SkipReason, Findings: []Finding{}}
		if r.Package.SkipReason != "" {
			view.Summary.Unmatched++
		} else {
			view.Summary.Matched++
		}
		for _, v := range r.Vulnerabilities {
			h := r.Handling[v.ID]
			if h.Status == "" {
				h.Status = "open"
			}
			if h.Suppressed {
				row.Suppressed++
				view.Summary.Suppressed++
			} else {
				view.Summary.Findings++
				ids[v.ID] = true
			}
			row.Findings = append(row.Findings, Finding{ID: v.ID, Summary: v.Summary, Aliases: append([]string{}, v.Aliases...), Status: h.Status, Reason: h.Reason, Suppressed: h.Suppressed})
		}
		view.Packages = append(view.Packages, row)
	}
	view.Summary.UniqueVulnerabilities = len(ids)
	for _, c := range record.Changes {
		if (c.State == "new" || c.State == "known") && !changeActionable(report, c) {
			continue
		}
		switch c.State {
		case "new":
			view.Summary.NewFindings++
		case "known":
			view.Summary.KnownFindings++
		case "resolved":
			view.Summary.ResolvedFindings++
		case "unverified":
			view.Summary.UnverifiedFindings++
		}
	}
	return view
}
func (s *Service) checkData(ctx context.Context, data []byte, record history.Record, scan *scanner.Result, settings Settings) (taskResult, error) {
	var header struct {
		Comment string `json:"comment"`
	}
	if json.Unmarshal(data, &header) == nil && header.Comment != "" {
		var meta struct {
			Scan struct {
				Status string `json:"status"`
			} `json:"monatrack_scan"`
		}
		if json.Unmarshal([]byte(header.Comment), &meta) == nil && meta.Scan.Status != "" && meta.Scan.Status != "complete" {
			record.Partial = true
		}
	}
	linked, release, linkErr := s.assetStore().PrepareCurrent(ctx, localImport(record.Scope, record.Source), data, record.Scope)
	if linkErr != nil {
		return taskResult{}, linkErr
	}
	keepLock := false
	defer func() {
		if !keepLock {
			release()
		}
	}()
	record.AssetID = linked.AssetID
	record.SBOMID = linked.ID
	if catalog, e := s.assetStore().Read(ctx); e == nil {
		for _, a := range catalog.Assets {
			if a.ID == linked.AssetID {
				record.AssetName = a.Name
			}
		}
	}
	packages, err := sbom.ReadSPDX(bytes.NewReader(data))
	if err != nil {
		return taskResult{}, errors.New("sbom_invalid")
	}

	unique := map[osv.Query]bool{}
	for _, p := range packages {
		if p.SkipReason == "" {
			unique[osv.Query{Package: osv.Package{Name: p.QueryName, Ecosystem: p.Ecosystem}, Version: p.Version}] = true
		}
	}
	s.mu.Lock()
	s.job.Total = len(unique)
	s.mu.Unlock()
	rules, ruleErr := (triage.Store{Dir: s.store.Dir}).Read(ctx)
	if ruleErr != nil {
		return taskResult{}, ruleErr
	}
	report, err := vulnerability.Check(ctx, packages, progressClient{s: s, client: s.client})
	if err != nil {
		return taskResult{}, errors.New("check_failed")
	}
	if ctx.Err() != nil {
		return taskResult{}, ctx.Err()
	}
	report = rules.Annotate(record.AssetID, report)
	record.Status = "completed"
	record.CompletedAt = report.CompletedAt
	record.Report = &report
	var saved history.Record
	keepLock = true
	return taskResult{
		cleanup: release,
		commit: func() error {
			var err error
			saved, err = s.store.Commit(ctx, record, data, settings.HistoryLimit)
			if err != nil {
				return err
			}
			if err = s.assetStore().Remember(ctx, saved); err != nil {
				return err
			}
			s.publishReport(saved)
			s.lastSuccess[record.Scope] = saved.CompletedAt
			if saved.ScheduleKey != "" {
				s.lastSuccess[saved.ScheduleKey] = saved.CompletedAt
			}
			s.historyProblem = ""
			s.notificationProblem = ""
			if scan != nil {
				s.scan = scan
				s.scanView = scanSummary(scan)
			}
			return nil
		},
		after: func(ctx context.Context) {
			s.notifyRecord(ctx, saved)
			cleanupCtx, stop := context.WithTimeout(ctx, 3*time.Second)
			defer stop()
			s.store.Prune(cleanupCtx)
		},
	}, nil
}
func (s *Service) StartCheck(request CheckRequest) error {
	if !request.AllowNetwork {
		return errors.New("network_consent_required")
	}
	settings := s.GetSettings()
	s.mu.Lock()
	scan := s.scan
	problem := s.historyProblem
	s.mu.Unlock()
	if problem != "" {
		return errors.New("history_load_failed")
	}
	source := request.SBOM
	scope := history.Scope("sbom", source, nil, 0, 0)
	partial := false
	var data []byte
	if source == "" {
		if scan == nil {
			return errors.New("scan_required")
		}
		var b bytes.Buffer
		if err := spdxjson.Write(scan.Document, &b); err != nil {
			return errors.New("sbom_invalid")
		}
		data = b.Bytes()
		source = scan.Coverage.Target
		scope = scanScope(scan)
		partial = scan.Coverage.Status != "complete"
	}
	record := history.Record{Scope: scope, Source: source, StartedAt: time.Now().UTC(), Partial: partial}
	meta := recordMeta{source: source, scope: scope}
	return s.launchTask("check", settings.CheckTimeoutSeconds, meta, func(ctx context.Context) (taskResult, error) {
		if request.SBOM != "" {
			var err error
			data, err = storage.ReadRegular(request.SBOM, sbom.MaxSize)
			if err != nil {
				return taskResult{}, errors.New("sbom_invalid")
			}
		}
		return s.checkData(ctx, data, record, nil, settings)
	})
}
func scanScope(scan *scanner.Result) string {
	if scan.Coverage.Kind == "system" {
		return assets.SystemScope(assets.LocalID, scan.Coverage.OS)
	}
	return history.Scope("scan", scan.Coverage.Target, scan.Coverage.ExcludedDirectories, scan.Coverage.MaxFileSize, scan.Coverage.MaxInodes)
}
func scheduleScope(settings Settings) string {
	return history.Scope("scan", settings.DefaultTarget, settings.ExcludedDirectories, int64(settings.MaxFileSizeMB)<<20, settings.MaxInodes)
}
func (s *Service) startScheduled(settings Settings) error {
	scope := scheduleScope(settings)
	record := history.Record{Scope: scope, Source: settings.DefaultTarget, StartedAt: time.Now().UTC(), Scheduled: true, ScheduleKey: scope}
	return s.launchTask("scheduled", settings.ScanTimeoutSeconds+settings.CheckTimeoutSeconds, recordMeta{settings.DefaultTarget, scope, true}, func(ctx context.Context) (taskResult, error) {
		scanCtx, cancel := context.WithTimeout(ctx, time.Duration(settings.ScanTimeoutSeconds)*time.Second)
		scan, err := s.scanFn(scanCtx, scanner.Options{Target: settings.DefaultTarget, Exclude: settings.ExcludedDirectories, Extractors: strings.Split(scanner.DefaultExtractors, ","), MaxFileSize: int64(settings.MaxFileSizeMB) << 20, MaxInodes: settings.MaxInodes})
		cancel()
		if err != nil {
			return taskResult{}, errors.New("scan_failed")
		}
		var b bytes.Buffer
		if err := spdxjson.Write(scan.Document, &b); err != nil {
			return taskResult{}, errors.New("sbom_invalid")
		}
		record.Partial = scan.Coverage.Status != "complete"
		record.Scope = scanScope(scan)
		checkCtx, stop := context.WithTimeout(ctx, time.Duration(settings.CheckTimeoutSeconds)*time.Second)
		result, err := s.checkData(checkCtx, b.Bytes(), record, scan, settings)
		if err != nil {
			stop()
			return taskResult{}, err
		}
		// Keep checkCtx alive through the durable commit and notification phase.
		oldCleanup := result.cleanup
		result.cleanup = func() {
			stop()
			if oldCleanup != nil {
				oldCleanup()
			}
		}
		return result, nil
	})
}

func changeActionable(report vulnerability.Report, c history.Change) bool {
	for _, p := range report.Results {
		if history.PackageIdentity(p.Package) != c.Identity {
			continue
		}
		for _, v := range p.Vulnerabilities {
			if !vulnerability.Actionable(p, v) {
				continue
			}
			if v.ID == c.ID {
				return true
			}
			for _, a := range c.Aliases {
				if v.ID == a {
					return true
				}
			}
			for _, a := range v.Aliases {
				if a == c.ID {
					return true
				}
				for _, b := range c.Aliases {
					if a == b {
						return true
					}
				}
			}
		}
	}
	return false
}
