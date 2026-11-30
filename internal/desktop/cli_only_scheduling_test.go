// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"monatrack/internal/osv"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestLegacyEnabledScheduleIsIgnoredAndRemovedOnSave(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	settings := DefaultSettings()
	settings.Language = "en"
	settings.SlackEnabled = true
	raw, _ := json.Marshal(settings)
	var fields map[string]any
	json.Unmarshal(raw, &fields)
	fields["scheduleEnabled"] = true
	fields["scheduleConsent"] = true
	fields["scheduleIntervalMinutes"] = -9
	raw, _ = json.Marshal(fields)
	if e := os.WriteFile(p, raw, 0600); e != nil {
		t.Fatal(e)
	}
	var calls atomic.Int32
	q := queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) { calls.Add(1); return nil, nil })
	s := New(context.Background(), p, Dialogs{}, q)
	if s.GetState().SettingsProblem != "" || s.GetSettings().Language != "en" || !s.GetSettings().SlackEnabled {
		t.Fatal("legacy preferences lost", s.GetState())
	}
	for range 3 {
		s.SystemWillSleep()
		s.SystemDidWake()
		s.GetState()
	}
	if calls.Load() != 0 || s.GetState().Job.Status != "idle" {
		t.Fatal("automatic diagnosis on wake")
	}
	if e := s.SaveSettings(s.GetSettings()); e != nil {
		t.Fatal(e)
	}
	data, _ := os.ReadFile(p)
	for _, field := range []string{"scheduleEnabled", "scheduleConsent", "scheduleIntervalMinutes"} {
		if bytes.Contains(data, []byte(field)) {
			t.Fatal("obsolete schedule persisted", field)
		}
	}
	s.ServiceShutdown()
	s = New(context.Background(), p, Dialogs{}, q)
	defer s.ServiceShutdown()
	s.SystemDidWake()
	if calls.Load() != 0 || s.GetState().Job.Status != "idle" {
		t.Fatal("automatic diagnosis on restart")
	}
	if e := s.StartCheck(CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}); e != nil {
		t.Fatal(e)
	}
	if j := awaitJob(t, s); j.Status != "completed" || calls.Load() != 1 {
		t.Fatal("manual diagnosis broken", j, calls.Load())
	}
}

func TestSleepCancelsManualCheckAndWakeDoesNotRestart(t *testing.T) {
	entered := make(chan struct{})
	var calls atomic.Int32
	s := newTestService(t, func(ctx context.Context, _ osv.Query) ([]osv.Vulnerability, error) {
		calls.Add(1)
		close(entered)
		<-ctx.Done()
		return nil, ctx.Err()
	})
	if e := s.StartCheck(CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}); e != nil {
		t.Fatal(e)
	}
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown before query")
	}
	s.SystemWillSleep()
	if j := awaitJob(t, s); j.Status != "cancelled" {
		t.Fatal(j)
	}
	s.SystemDidWake()
	if calls.Load() != 1 || s.GetState().Job.Status != "cancelled" {
		t.Fatal("wake restarted cancelled diagnosis")
	}
}
