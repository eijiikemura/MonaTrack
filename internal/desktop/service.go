// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
// Package desktop exposes a UI-neutral service used by the Wails GUI. It never
// imports Wails, WebView, or frontend code and can be tested on all CLI hosts.
package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"time"

	spdxjson "github.com/spdx/tools-golang/json"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/scanner"
	"monatrack/internal/storage"
	"monatrack/internal/vulnerability"
	"path/filepath"
)

type Dialogs struct {
	Folder func() (string, error)
	SBOM   func() (string, error)
	Export func() (string, error)
}
type Service struct {
	mu                  sync.Mutex
	ctx                 context.Context
	cancel              context.CancelFunc
	wg                  sync.WaitGroup
	closed              bool
	dialogOpen          bool
	jobCancel           context.CancelFunc
	job                 Job
	settings            Settings
	settingsPath        string
	settingsProblem     string
	dialogs             Dialogs
	client              vulnerability.Querier
	scan                *scanner.Result
	scanView            *ScanSummary
	currentRecord       *history.Record
	report              CheckReport
	scanFn              func(context.Context, scanner.Options) (*scanner.Result, error)
	integrations        Integrations
	store               history.Store
	historyProblem      string
	notificationProblem string
	scheduleError       string
	schedulerStarted    bool
	suspended           bool
	lastAttempt         map[string]time.Time
	lastSuccess         map[string]time.Time
}

func New(ctx context.Context, path string, dialogs Dialogs, client vulnerability.Querier) *Service {
	return NewWithIntegrations(ctx, path, dialogs, client, Integrations{DataDir: filepath.Join(filepath.Dir(path), "data")})
}
func NewWithIntegrations(ctx context.Context, path string, dialogs Dialogs, client vulnerability.Querier, options Integrations) *Service {
	ctx, cancel := context.WithCancel(ctx)
	settings, err := loadSettings(path)
	problem := ""
	if err != nil {
		settings = DefaultSettings()
		problem = "settings_load_failed"
	}
	if client == nil {
		client = osv.NewClient()
	}
	if options.DataDir == "" {
		options.DataDir = filepath.Join(filepath.Dir(path), "data")
	}
	s := &Service{ctx: ctx, cancel: cancel, settings: settings, settingsPath: path, settingsProblem: problem, dialogs: dialogs, client: client, job: Job{Status: "idle"}, scanFn: scanner.Scan, report: CheckReport{Packages: []PackageResult{}}, integrations: options, store: history.Store{Dir: options.DataDir}, lastAttempt: map[string]time.Time{}, lastSuccess: map[string]time.Time{}}
	s.restoreHistory()
	s.initAssets()
	return s
}

func (s *Service) GetSettings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneSettings(s.settings)
}
func (s *Service) SaveSettings(settings Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("closed")
	}
	if err := saveSettings(s.ctx, s.settingsPath, settings); err != nil {
		if err.Error() == "settings_invalid" || err.Error() == "schedule_consent_required" || err.Error() == "smtp_invalid" {
			return err
		}
		return errors.New("settings_save_failed")
	}
	s.settings = cloneSettings(settings)
	s.settingsProblem = ""
	return nil
}
func (s *Service) GetState() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshHandlingLocked()
	// Published summaries are immutable. Clone for Go callers as well as bindings.
	state := State{Job: s.job, Scan: s.scanView, Check: s.report.Summary, SettingsProblem: s.settingsProblem, Automation: s.automationState(time.Now())}
	var copy State
	data, _ := json.Marshal(state)
	json.Unmarshal(data, &copy)
	return copy
}
func (s *Service) GetReport() CheckReport {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshHandlingLocked()
	var copy CheckReport
	data, _ := json.Marshal(s.report)
	json.Unmarshal(data, &copy)
	return copy
}
func (s *Service) busy() bool { return s.job.Status == "running" || s.job.Status == "cancelling" }
func (s *Service) pick(fn func() (string, error)) (string, error) {
	s.mu.Lock()
	if s.closed || s.busy() || s.dialogOpen {
		s.mu.Unlock()
		return "", errors.New("busy")
	}
	s.dialogOpen = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.dialogOpen = false; s.mu.Unlock() }()
	if fn == nil {
		return "", errors.New("dialog_failed")
	}
	p, err := fn()
	if err != nil {
		return "", errors.New("dialog_failed")
	}
	return p, nil
}
func (s *Service) ChooseFolder() (string, error) { return s.pick(s.dialogs.Folder) }
func (s *Service) ChooseSBOM() (string, error)   { return s.pick(s.dialogs.SBOM) }
func (s *Service) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.jobCancel != nil && s.busy() {
		s.job.Status = "cancelling"
		s.jobCancel()
	}
}

// ServiceShutdown is a Wails lifecycle hook, expressed without a Wails import.
func (s *Service) ServiceShutdown() error {
	s.cancel()
	s.mu.Lock()
	s.closed = true
	if s.jobCancel != nil {
		s.jobCancel()
	}
	s.mu.Unlock()
	s.wg.Wait()
	return nil
}

type taskResult struct {
	cleanup func()
	commit  func() error
	after   func(context.Context)
}
type recordMeta struct {
	source, scope string
	scheduled     bool
}

func (s *Service) launch(kind string, seconds int, work func(context.Context) (func(), error)) error {
	return s.launchTask(kind, seconds, recordMeta{}, func(ctx context.Context) (taskResult, error) {
		commit, err := work(ctx)
		if err != nil {
			return taskResult{}, err
		}
		return taskResult{commit: func() error { commit(); return nil }}, nil
	})
}
func (s *Service) launchTask(kind string, seconds int, meta recordMeta, work func(context.Context) (taskResult, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("closed")
	}
	if s.busy() || s.dialogOpen || s.suspended {
		return errors.New("busy")
	}
	ctx, cancel := context.WithTimeout(s.ctx, time.Duration(seconds)*time.Second)
	s.jobCancel = cancel
	s.job = Job{ID: s.job.ID + 1, Kind: kind, Status: "running", StartedAt: time.Now().UTC().Format(time.RFC3339)}
	started := time.Now().UTC()
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer cancel()
		result, err := work(ctx)
		if result.cleanup != nil {
			defer result.cleanup()
		}
		committed := false
		s.mu.Lock()
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded):
			s.job.Status = "failed"
			s.job.ErrorCode = "timeout"
		case ctx.Err() != nil || errors.Is(err, context.Canceled):
			s.job.Status = "cancelled"
			s.job.ErrorCode = "cancelled"
		case err != nil:
			s.job.Status = "failed"
			s.job.ErrorCode = err.Error()
		default:
			if err = result.commit(); err != nil {
				s.job.Status = "failed"
				s.job.ErrorCode = err.Error()
				s.historyProblem = err.Error()
			} else {
				committed = true
			}
		}
		var failureRecord *history.Record
		if !committed && meta.source != "" {
			record := history.Record{Scope: meta.scope, Source: meta.source, Status: s.job.Status, StartedAt: started, CompletedAt: time.Now().UTC(), Scheduled: meta.scheduled, ErrorCode: s.job.ErrorCode}
			saveCtx, stop := context.WithTimeout(context.Background(), 3*time.Second)
			s.attachLocalRecord(saveCtx, &record)
			saved, storeErr := s.store.Commit(saveCtx, record, nil, s.settings.HistoryLimit)
			if storeErr == nil && saved.SBOMID != "" {
				storeErr = s.assetStore().Remember(saveCtx, saved)
			}
			if storeErr == nil && record.Status == "failed" {
				failureRecord = &saved
			}
			stop()
			if storeErr != nil {
				s.historyProblem = storeErr.Error()
			}
		}
		if !committed {
			finalStatus := s.job.Status
			if failureRecord != nil && s.ctx.Err() == nil {
				s.job.Status = "running"
				s.mu.Unlock()
				notifyCtx, stop := context.WithTimeout(s.ctx, 90*time.Second)
				s.notifyRecord(notifyCtx, *failureRecord)
				stop()
				s.mu.Lock()
				s.job.Status = finalStatus
			}
			s.job.CompletedAt = time.Now().UTC().Format(time.RFC3339)
			s.jobCancel = nil
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
		if result.after != nil {
			result.after(ctx)
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if committed {
			s.job.Status = "completed"
			s.job.ErrorCode = ""
		}
		s.job.CompletedAt = time.Now().UTC().Format(time.RFC3339)
		s.jobCancel = nil
	}()
	return nil
}

func (s *Service) StartScan(request ScanRequest) error {
	settings := s.GetSettings()
	if !request.System && strings.TrimSpace(request.Target) == "" {
		return errors.New("target_required")
	}
	if request.System && (request.Target != "" || len(request.ExcludedDirectories) > 0) {
		return errors.New("system_scan_options_invalid")
	}
	if request.System && !scanner.SystemSupport().Supported {
		return errors.New("system_scan_unsupported")
	}
	request.ExcludedDirectories = append([]string{}, request.ExcludedDirectories...)
	return s.launch("scan", settings.ScanTimeoutSeconds, func(ctx context.Context) (func(), error) {
		var r *scanner.Result
		var err error
		if request.System {
			r, err = scanner.ScanSystem(ctx, scanner.SystemOptions{})
		} else {
			r, err = s.scanFn(ctx, scanner.Options{Target: request.Target, Exclude: request.ExcludedDirectories, Extractors: strings.Split(scanner.DefaultExtractors, ","), MaxFileSize: int64(settings.MaxFileSizeMB) << 20, MaxInodes: settings.MaxInodes})
		}
		if err != nil {
			return nil, errors.New("scan_failed")
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		v := &ScanSummary{Target: r.Coverage.Target, CompletedAt: r.Coverage.CompletedAt.Format(time.RFC3339), Status: r.Coverage.Status, Packages: r.Coverage.Packages, Unique: r.Coverage.UniquePackages, Excluded: append([]string{}, r.Coverage.ExcludedDirectories...), Targets: []Target{}, Issues: []Issue{}}
		if request.System {
			v.Excluded = append(v.Excluded, r.Coverage.Exclusions...)
		}
		for _, t := range r.Coverage.Targets {
			v.Targets = append(v.Targets, Target{t.Path, t.Extractor, t.Packages, t.UniquePackages, t.Issues, t.Status})
		}
		for _, i := range r.Coverage.Issues {
			v.Issues = append(v.Issues, Issue{i.Path, i.Plugin, i.Reason})
		}
		var encoded bytes.Buffer
		if spdxjson.Write(r.Document, &encoded) != nil {
			return nil, errors.New("sbom_invalid")
		}
		if _, err := s.registerLocal(ctx, encoded.Bytes(), scanScope(r), r.Coverage.Target); err != nil {
			return nil, err
		}
		return func() { s.scan = r; s.scanView = v }, nil
	})
}

func (s *Service) ExportSBOM() (string, error) {
	s.mu.Lock()
	if s.scan == nil {
		s.mu.Unlock()
		return "", errors.New("scan_required")
	}
	doc := s.scan.Document
	s.mu.Unlock()
	p, err := s.pick(s.dialogs.Export)
	if err != nil || p == "" {
		return p, err
	}
	if !strings.HasSuffix(strings.ToLower(p), ".json") {
		p += ".spdx.json"
	}
	if err := storage.Create(s.ctx, p, func(w io.Writer) error { return spdxjson.Write(doc, w, spdxjson.Indent("  ")) }); err != nil {
		return "", errors.New("export_failed")
	}
	return p, nil
}

type progressClient struct {
	s      *Service
	client vulnerability.Querier
}

func (p progressClient) Query(ctx context.Context, q osv.Query) ([]osv.Vulnerability, error) {
	v, err := p.client.Query(ctx, q)
	if err == nil {
		p.s.mu.Lock()
		p.s.job.Done++
		p.s.mu.Unlock()
	}
	return v, err
}
