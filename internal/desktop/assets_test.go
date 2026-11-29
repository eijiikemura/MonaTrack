// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"context"
	"monatrack/internal/assets"
	"monatrack/internal/osv"
	"testing"
	"time"
)

func TestManagedAssetsAndScheduleWithoutLocalScan(t *testing.T) {
	s := newTestService(t, func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		return []osv.Vulnerability{{ID: "GHSA-test"}}, nil
	})
	a, e := s.SaveAsset(assets.AssetInput{Name: "External", Type: "linux-server", Enabled: true})
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.ImportAssetSBOM(assets.ImportRequest{AssetID: a.ID, Collection: "os", Name: "OS", File: "../../sample.spdx.json"})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.StartAssetCheck(assets.CheckRequest{AssetID: a.ID}); e == nil {
		t.Fatal("network consent bypassed")
	}
	st := s.GetSettings()
	st.ScheduleEnabled = true
	st.ScheduleConsent = true
	if e = s.SaveSettings(st); e != nil {
		t.Fatal(e)
	}
	s.schedulerTick(time.Now())
	if j := awaitJob(t, s); j.Status != "completed" {
		t.Fatal(j)
	}
	result, e := s.GetAssetResults(a.ID)
	if e != nil || len(result) != 1 || result[0].Report.Summary.Findings != 1 {
		t.Fatal(result, e)
	}
	d, e := s.GetAssetSBOM(b.ID)
	if e != nil || d.JSON == "" || d.SBOM.AssetID != a.ID {
		t.Fatal(d, e)
	}
	entries, e := s.ListAssetHistory(a.ID)
	if e != nil || len(entries) != 1 {
		t.Fatal(entries, e)
	}
	overview, e := s.GetAssets()
	if e != nil || overview.Catalog.LastBatchAt == nil {
		t.Fatal(overview, e)
	}
}

func TestScheduledLocalScanFailureDoesNotSkipExternalAssets(t *testing.T) {
	calls := 0
	s := newTestService(t, func(context.Context, osv.Query) ([]osv.Vulnerability, error) { calls++; return nil, nil })
	a, e := s.SaveAsset(assets.AssetInput{Name: "External", Type: "linux-server", Enabled: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.ImportAssetSBOM(assets.ImportRequest{AssetID: a.ID, Collection: "os", Name: "OS", File: "../../sample.spdx.json"}); e != nil {
		t.Fatal(e)
	}
	st := s.GetSettings()
	st.DefaultTarget = "/nonexistent-monatrack-test-folder"
	st.ScheduleEnabled = true
	st.ScheduleConsent = true
	if e = s.SaveSettings(st); e != nil {
		t.Fatal(e)
	}
	s.schedulerTick(time.Now())
	if j := awaitJob(t, s); j.Status != "failed" || j.ErrorCode != "scan_failed" || calls != 1 {
		t.Fatal(j, calls)
	}
	rr, e := s.GetAssetResults(a.ID)
	if e != nil || len(rr) != 1 || rr[0].Entry.Status != "completed" {
		t.Fatal(rr, e)
	}
}

func TestLegacyCheckFailureIsVisibleInAssetStatus(t *testing.T) {
	fail := false
	s := newTestService(t, func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		if fail {
			return nil, context.DeadlineExceeded
		}
		return nil, nil
	})
	if e := s.StartCheck(CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}); e != nil {
		t.Fatal(e)
	}
	if j := awaitJob(t, s); j.Status != "completed" {
		t.Fatal(j)
	}
	fail = true
	if e := s.StartCheck(CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}); e != nil {
		t.Fatal(e)
	}
	if j := awaitJob(t, s); j.Status != "failed" {
		t.Fatal(j)
	}
	o, e := s.GetAssets()
	if e != nil || o.Summaries[0].Status != "failed" {
		t.Fatal(o, e)
	}
}
