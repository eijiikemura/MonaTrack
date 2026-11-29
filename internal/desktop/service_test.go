// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"monatrack/internal/osv"
	"monatrack/internal/scanner"
)

type queryFunc func(context.Context, osv.Query) ([]osv.Vulnerability, error)

func (f queryFunc) Query(c context.Context, q osv.Query) ([]osv.Vulnerability, error) { return f(c, q) }
func newTestService(t *testing.T, client queryFunc) *Service {
	t.Helper()
	s := New(context.Background(), filepath.Join(t.TempDir(), "settings.json"), Dialogs{}, client)
	t.Cleanup(func() { s.ServiceShutdown() })
	return s
}
func awaitJob(t *testing.T, s *Service) Job {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		job := s.GetState().Job
		if job.Status != "running" && job.Status != "cancelling" {
			return job
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("job did not finish")
	return Job{}
}
func TestScanExportAndCheck(t *testing.T) {
	calls := 0
	s := newTestService(t, func(_ context.Context, q osv.Query) ([]osv.Vulnerability, error) {
		calls++
		if q.Package.Name == "lodash" {
			return []osv.Vulnerability{{ID: "GHSA-test", Summary: "test advisory"}}, nil
		}
		return nil, nil
	})
	if err := s.StartScan(ScanRequest{Target: "../../testdata/scan-project"}); err != nil {
		t.Fatal(err)
	}
	if j := awaitJob(t, s); j.Status != "completed" {
		t.Fatal(j)
	}
	state := s.GetState()
	if state.Scan == nil || state.Scan.Packages != 3 || len(state.Scan.Targets) != 3 {
		t.Fatalf("%+v", state)
	}
	dest := filepath.Join(t.TempDir(), "out.json")
	s.dialogs.Export = func() (string, error) { return dest, nil }
	if _, err := s.ExportSBOM(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExportSBOM(); err == nil {
		t.Fatal("existing export replaced")
	}
	if err := s.StartCheck(CheckRequest{}); err == nil || calls != 0 {
		t.Fatal("network consent bypassed")
	}
	if err := s.StartCheck(CheckRequest{AllowNetwork: true}); err != nil {
		t.Fatal(err)
	}
	if j := awaitJob(t, s); j.Status != "completed" {
		t.Fatal(j)
	}
	report := s.GetReport()
	if report.Summary.Matched != 3 || report.Summary.Unmatched != 1 || report.Summary.Findings != 1 || calls != 3 {
		t.Fatalf("%+v calls=%d", report, calls)
	}
	// Previously returned views are detached from internal state.
	report.Packages[0].Name = "modified"
	if s.GetReport().Packages[0].Name == "modified" {
		t.Fatal("mutable view escaped")
	}
}
func TestSingleJobCancellationAndShutdown(t *testing.T) {
	s := newTestService(t, func(ctx context.Context, q osv.Query) ([]osv.Vulnerability, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	if err := s.StartCheck(CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}); err != nil {
		t.Fatal(err)
	}
	if err := s.StartScan(ScanRequest{Target: "."}); err == nil {
		t.Fatal("overlapping job accepted")
	}
	if _, err := s.ChooseFolder(); err == nil {
		t.Fatal("dialog accepted while busy")
	}
	s.Cancel()
	if j := awaitJob(t, s); j.Status != "cancelled" {
		t.Fatal(j)
	}
	if s.GetReport().Summary != nil {
		t.Fatal("cancelled job published report")
	}
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	if err := s.StartScan(ScanRequest{Target: "."}); err == nil {
		t.Fatal("job started after shutdown")
	}
}
func TestFailedCheckRetainsPriorSuccess(t *testing.T) {
	fail := false
	s := newTestService(t, func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		if fail {
			return nil, errors.New("private response text")
		}
		return nil, nil
	})
	request := CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}
	s.StartCheck(request)
	if j := awaitJob(t, s); j.Status != "completed" {
		t.Fatal(j)
	}
	before := s.GetReport().Summary.CompletedAt
	fail = true
	s.StartCheck(request)
	if j := awaitJob(t, s); j.Status != "failed" || j.ErrorCode != "check_failed" {
		t.Fatal(j)
	}
	if s.GetReport().Summary.CompletedAt != before {
		t.Fatal("failed check overwrote success")
	}
}
func TestSettingsPersistenceAndCorruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app", "settings.json")
	s := New(context.Background(), path, Dialogs{}, nil)
	defer s.ServiceShutdown()
	settings := s.GetSettings()
	settings.Language = "en"
	settings.ExcludedDirectories = []string{"archive"}
	if err := s.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	settings.Theme = "dark"
	if err := s.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	next := New(context.Background(), path, Dialogs{}, nil)
	defer next.ServiceShutdown()
	if next.GetSettings().Theme != "dark" || next.GetSettings().Language != "en" {
		t.Fatal("settings not persisted")
	}
	settings.MaxInodes = 0
	if err := s.SaveSettings(settings); err == nil {
		t.Fatal("invalid settings saved")
	}
	os.WriteFile(path, []byte("broken"), 0600)
	broken := New(context.Background(), path, Dialogs{}, nil)
	defer broken.ServiceShutdown()
	if broken.GetState().SettingsProblem != "settings_load_failed" || broken.GetSettings().Language != "ja" {
		t.Fatal("corruption not surfaced")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "broken" {
		t.Fatal("corrupt settings silently replaced")
	}
}
func TestShutdownCancelsScan(t *testing.T) {
	s := newTestService(t, nil)
	started := make(chan struct{})
	s.scanFn = func(ctx context.Context, _ scanner.Options) (*scanner.Result, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	s.StartScan(ScanRequest{Target: "."})
	<-started
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); s.ServiceShutdown() }()
	wg.Wait()
	if s.GetState().Job.Status != "cancelled" {
		t.Fatal(s.GetState().Job)
	}
}
func TestInvalidSBOMAndScanFailures(t *testing.T) {
	s := newTestService(t, nil)
	s.StartCheck(CheckRequest{SBOM: "missing", AllowNetwork: true})
	if j := awaitJob(t, s); j.Status != "failed" || j.ErrorCode != "sbom_invalid" {
		t.Fatal(j)
	}
	s.StartScan(ScanRequest{Target: "missing"})
	if j := awaitJob(t, s); j.Status != "failed" || j.ErrorCode != "scan_failed" {
		t.Fatal(j)
	}
}

func TestCancelBeforeCommitNeverPublishes(t *testing.T) {
	s := newTestService(t, nil)
	ready := make(chan struct{})
	release := make(chan struct{})
	published := false
	if err := s.launch("scan", 10, func(context.Context) (func(), error) {
		close(ready)
		<-release
		return func() { published = true }, nil
	}); err != nil {
		t.Fatal(err)
	}
	<-ready
	s.Cancel()
	close(release)
	if j := awaitJob(t, s); j.Status != "cancelled" {
		t.Fatal(j)
	}
	if published {
		t.Fatal("cancelled result committed")
	}
}

func TestSystemCollectionSharedWithCLI(t *testing.T) {
	for _, os := range []string{"windows", "linux"} {
		r := &scanner.Result{Coverage: scanner.Coverage{Kind: "system", OS: os, Target: "/", MaxPackages: 4000}}
		scope := scanScope(r)
		req := localImport(scope, "/")
		if req.Collection != "system:"+os || req.AssetID != "local" {
			t.Fatalf("%+v", req)
		}
		r.Coverage.MaxPackages = 1
		if scanScope(r) != scope {
			t.Fatal("package limit split system history")
		}
	}
}
