// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"bytes"
	"context"
	"errors"
	spdxjson "github.com/spdx/tools-golang/json"
	"io"
	"monatrack/internal/assets"
	"monatrack/internal/history"
	"monatrack/internal/notification"
	"monatrack/internal/scanner"
	"monatrack/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (s *Service) assetStore() assets.Store { return assets.Store{Dir: s.store.Dir} }
func (s *Service) initAssets() {
	ctx, stop := context.WithTimeout(s.ctx, 15*time.Second)
	defer stop()
	if s.historyProblem != "" {
		return
	}
	if _, e := os.Lstat(filepath.Join(s.store.Dir, "assets.json")); os.IsNotExist(e) {
		if e = s.assetStore().Backup(ctx, s.settingsPath, "settings.json"); e != nil {
			s.historyProblem = e.Error()
			return
		}
	}
	if e := s.assetStore().Ensure(ctx); e != nil {
		s.historyProblem = e.Error()
		return
	}
	if c, e := s.assetStore().Read(ctx); e == nil && c.LastBatchAt != nil {
		s.lastSuccess["assets-all"] = *c.LastBatchAt
	}
}
func (s *Service) GetAssets() (assets.Overview, error) {
	ctx, stop := context.WithTimeout(s.ctx, 5*time.Second)
	defer stop()
	return s.assetStore().Overview(ctx)
}
func (s *Service) assetMutation(work func(context.Context) error) error {
	s.mu.Lock()
	if s.closed || s.busy() || s.dialogOpen {
		s.mu.Unlock()
		return errors.New("busy")
	}
	s.dialogOpen = true
	s.wg.Add(1)
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.dialogOpen = false; s.mu.Unlock(); s.wg.Done() }()
	ctx, stop := context.WithTimeout(s.ctx, 30*time.Second)
	defer stop()
	return work(ctx)
}
func (s *Service) SaveAsset(input assets.AssetInput) (assets.Asset, error) {
	var a assets.Asset
	e := s.assetMutation(func(ctx context.Context) error { var e error; a, e = s.assetStore().Save(ctx, input); return e })
	return a, e
}
func (s *Service) DeleteAsset(id string) error {
	return s.assetMutation(func(ctx context.Context) error { return s.assetStore().Delete(ctx, id) })
}
func (s *Service) ImportAssetSBOM(request assets.ImportRequest) (assets.SBOM, error) {
	var b assets.SBOM
	e := s.assetMutation(func(ctx context.Context) error { var e error; b, e = s.assetStore().Import(ctx, request); return e })
	return b, e
}
func (s *Service) SetSBOMStaleDays(days int) error {
	return s.assetMutation(func(ctx context.Context) error { return s.assetStore().SetStaleDays(ctx, days) })
}
func (s *Service) GetAssetSBOM(id string) (assets.Detail, error) {
	ctx, stop := context.WithTimeout(s.ctx, 5*time.Second)
	defer stop()
	b, data, e := s.assetStore().Get(ctx, id)
	return assets.Detail{SBOM: b, JSON: string(data)}, e
}
func (s *Service) ExportAssetSBOM(id string) (string, error) {
	ctx, stop := context.WithTimeout(s.ctx, 5*time.Second)
	defer stop()
	_, data, e := s.assetStore().Get(ctx, id)
	if e != nil {
		return "", e
	}
	path, e := s.pick(s.dialogs.Export)
	if e != nil || path == "" {
		return path, e
	}
	if e = storage.Create(s.ctx, path, func(w io.Writer) error { _, e := w.Write(data); return e }); e != nil {
		return "", errors.New("export_failed")
	}
	return path, nil
}
func (s *Service) ListAssetHistory(id string) ([]HistorySummary, error) {
	ctx, stop := context.WithTimeout(s.ctx, 5*time.Second)
	defer stop()
	rr, e := s.assetStore().History(ctx, id)
	if e != nil {
		return nil, e
	}
	result := []HistorySummary{}
	for _, r := range rr {
		result = append(result, historySummary(r))
	}
	return result, nil
}
func (s *Service) StartAssetCheck(request assets.CheckRequest) error {
	if !request.AllowNetwork {
		return errors.New("network_consent_required")
	}
	settings := s.GetSettings()
	return s.launchTask("assets-check", settings.CheckTimeoutSeconds, recordMeta{}, func(ctx context.Context) (taskResult, error) { return s.assetBatch(ctx, request, settings) })
}
func (s *Service) assetBatch(ctx context.Context, request assets.CheckRequest, settings Settings, additional ...history.Record) (taskResult, error) {
	records := append([]history.Record{}, additional...)
	if c, e := s.assetStore().Read(ctx); e == nil {
		total := 0
		enabled := map[string]bool{}
		for _, a := range c.Assets {
			enabled[a.ID] = a.Enabled
		}
		for _, b := range c.SBOMs {
			if (request.SBOMID != "" && b.ID == request.SBOMID) || (request.SBOMID == "" && b.Active && enabled[b.AssetID] && (request.All || request.AssetID == b.AssetID)) {
				total++
			}
		}
		s.mu.Lock()
		s.job.Total = total
		s.mu.Unlock()
	}

	batch, e := s.assetStore().Check(ctx, request, s.client, settings.HistoryLimit, func(r history.Record) int {
		s.mu.Lock()
		if r.Report != nil {
			s.publishReport(r)
		}
		s.job.Done++
		s.mu.Unlock()
		records = append(records, r)
		return 0
	})
	s.mu.Lock()
	s.notificationProblem = ""
	s.mu.Unlock()
	manager := notification.Manager{Store: s.store, Notifiers: s.notifiers(settings), Conditions: settings.NotificationConditions, Language: settings.Language}
	for _, o := range manager.DeliverBatch(ctx, records) {
		if o.Status != "sent" {
			s.setNotificationProblem(o.ErrorCode)
		}
	}
	if e != nil {
		return taskResult{}, e
	}
	if batch.Code&3 == 2 {
		return taskResult{}, errors.New("check_failed")
	}
	return taskResult{commit: func() error {
		s.historyProblem = ""
		if request.All && len(batch.Items) > 0 {
			s.lastSuccess["assets-all"] = time.Now().UTC()
		}
		return nil
	}}, nil
}

// Local scan/import compatibility keeps the old comparison scope and notifications.
func (s *Service) registerLocal(ctx context.Context, data []byte, scope, name string) (assets.SBOM, error) {
	return s.assetStore().RegisterCurrent(ctx, localImport(scope, name), data, scope)
}
func (s *Service) managedSchedule() bool {
	c, e := s.assetStore().Read(s.ctx)
	if e != nil {
		return false
	}
	for _, a := range c.Assets {
		if a.ID != assets.LocalID && a.Enabled {
			return true
		}
	}
	count := 0
	for _, b := range c.SBOMs {
		if b.Active {
			count++
		}
	}
	return count > 0
}
func (s *Service) startManagedScheduled(settings Settings) error {
	return s.launchTask("scheduled", settings.ScanTimeoutSeconds+settings.CheckTimeoutSeconds, recordMeta{}, func(ctx context.Context) (taskResult, error) {
		var scanProblem error
		extra := []history.Record{}
		if filepath.IsAbs(settings.DefaultTarget) {
			started := time.Now().UTC()
			scanCtx, stop := context.WithTimeout(ctx, time.Duration(settings.ScanTimeoutSeconds)*time.Second)
			scan, e := s.scanFn(scanCtx, scanner.Options{Target: settings.DefaultTarget, Exclude: settings.ExcludedDirectories, Extractors: strings.Split(scanner.DefaultExtractors, ","), MaxFileSize: int64(settings.MaxFileSizeMB) << 20, MaxInodes: settings.MaxInodes})
			stop()
			if ctx.Err() != nil {
				return taskResult{}, ctx.Err()
			}
			if e == nil {
				var buf bytes.Buffer
				if spdxjson.Write(scan.Document, &buf) != nil {
					return taskResult{}, errors.New("sbom_invalid")
				}
				if _, e = s.registerLocal(ctx, buf.Bytes(), scanScope(scan), scan.Coverage.Target); e != nil {
					return taskResult{}, e
				}
				s.mu.Lock()
				s.scan = scan
				s.scanView = scanSummary(scan)
				s.mu.Unlock()
			} else {
				scanProblem = errors.New("scan_failed")
				r, e := s.store.Commit(ctx, history.Record{AssetID: assets.LocalID, AssetName: "Local PC", Scope: scheduleScope(settings), Source: settings.DefaultTarget, Status: "failed", ErrorCode: "scan_failed", Scheduled: true, StartedAt: started, CompletedAt: time.Now().UTC()}, nil, settings.HistoryLimit)
				if e != nil {
					return taskResult{}, e
				}
				extra = append(extra, r)
			}
		}
		result, e := s.assetBatch(ctx, assets.CheckRequest{All: true, AllowNetwork: true, Scheduled: true}, settings, extra...)
		if e != nil {
			return taskResult{}, e
		}
		if scanProblem != nil {
			return taskResult{}, scanProblem
		}
		return result, nil
	})
}

func (s *Service) GetAssetResults(id string) ([]HistoryDetail, error) {
	ctx, stop := context.WithTimeout(s.ctx, 5*time.Second)
	defer stop()
	rr, e := s.assetStore().Results(ctx, id)
	if e != nil {
		return nil, e
	}
	out := []HistoryDetail{}
	for _, r := range rr {
		view := CheckReport{Packages: []PackageResult{}}
		if r.Report != nil {
			view = reportView(*r.Report, r)
		}
		out = append(out, HistoryDetail{historySummary(r), view, r.Changes, r.Notifications})
	}
	return out, nil
}

// Preserve asset/SBOM association for failures in the original scan/check flow.
func (s *Service) attachLocalRecord(ctx context.Context, r *history.Record) {
	r.AssetID = assets.LocalID
	r.AssetName = "Local PC"
	c, e := s.assetStore().Read(ctx)
	if e != nil {
		return
	}
	for _, a := range c.Assets {
		if a.ID == assets.LocalID {
			r.AssetName = a.Name
		}
	}
	for _, b := range c.SBOMs {
		if b.Active && b.AssetID == assets.LocalID && b.Scope == r.Scope {
			r.SBOMID = b.ID
			break
		}
	}
}

func localImport(scope, name string) assets.ImportRequest {
	r := assets.ImportRequest{AssetID: assets.LocalID, Collection: "legacy:" + scope, Name: name}
	for _, os := range []string{"windows", "linux"} {
		if scope == assets.SystemScope(assets.LocalID, os) {
			r.Collection = assets.SystemCollection(os)
			r.Name = "System inventory (" + os + ")"
		}
	}
	return r
}
