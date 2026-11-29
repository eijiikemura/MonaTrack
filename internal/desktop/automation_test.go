// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"monatrack/internal/osv"
	"monatrack/internal/scanner"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHistoryRestorationAndNotificationFailureIndependent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	calls := 0
	client := queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		return []osv.Vulnerability{{ID: "GHSA-test"}}, nil
	})
	s := NewWithIntegrations(context.Background(), path, Dialogs{}, client, Integrations{DesktopAvailable: true, Notify: func(context.Context, string, string, string) error { calls++; return errors.New("OS unavailable") }})
	st := s.GetSettings()
	st.DesktopNotifications = true
	if e := s.SaveSettings(st); e != nil {
		t.Fatal(e)
	}
	for range 2 {
		if e := s.StartCheck(CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}); e != nil {
			t.Fatal(e)
		}
		if j := awaitJob(t, s); j.Status != "completed" {
			t.Fatal(j)
		}
	}
	if calls != 2 || s.GetState().Automation.NotificationProblem == "" {
		t.Fatal("notification failures not separated", calls, s.GetState())
	}
	entries, e := s.ListHistory()
	if e != nil || len(entries) != 2 || entries[0].Known == 0 || entries[0].NotificationStatus != "failed" {
		t.Fatal(entries, e)
	}
	s.ServiceShutdown()
	restart := New(context.Background(), path, Dialogs{}, client)
	defer restart.ServiceShutdown()
	if restart.GetReport().Summary == nil || restart.GetReport().Summary.HistoryID != entries[0].ID {
		t.Fatal("result not restored")
	}
}
func TestSuccessfulNotificationDeduplicatesAfterRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	calls := 0
	client := queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		return []osv.Vulnerability{{ID: "GHSA-test"}}, nil
	})
	opts := Integrations{Notify: func(context.Context, string, string, string) error { calls++; return nil }}
	for range 2 {
		s := NewWithIntegrations(context.Background(), path, Dialogs{}, client, opts)
		st := s.GetSettings()
		st.DesktopNotifications = true
		s.SaveSettings(st)
		if e := s.StartCheck(CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}); e != nil {
			t.Fatal(e)
		}
		if j := awaitJob(t, s); j.Status != "completed" {
			t.Fatal(j)
		}
		s.ServiceShutdown()
	}
	if calls != 1 {
		t.Fatal("repeat delivered notification", calls)
	}
}
func TestSchedulerSleepBusyOverdueAndShutdown(t *testing.T) {
	client := queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) { return nil, nil })
	s := newTestService(t, client)
	st := s.GetSettings()
	target, e := filepath.Abs("../../testdata/scan-project")
	if e != nil {
		t.Fatal(e)
	}
	st.DefaultTarget = target
	st.ScheduleEnabled = true
	st.ScheduleConsent = true
	st.ScheduleIntervalMinutes = 5
	if e = s.SaveSettings(st); e != nil {
		t.Fatal(e)
	}
	count := 0
	s.scanFn = func(c context.Context, o scanner.Options) (*scanner.Result, error) {
		count++
		return scanner.Scan(c, o)
	}
	s.SystemWillSleep()
	s.schedulerTick(time.Now())
	if count != 0 {
		t.Fatal("scanned during sleep")
	}
	s.SystemDidWake()
	if j := awaitJob(t, s); j.Status != "completed" || count != 1 {
		t.Fatal(j, count)
	}
	s.schedulerTick(time.Now())
	if count != 1 {
		t.Fatal("interval ignored")
	}
	s.schedulerTick(time.Now().Add(6 * time.Minute))
	if j := awaitJob(t, s); j.Status != "completed" || count != 2 {
		t.Fatal(j, count)
	}
	s.ServiceShutdown()
	s.schedulerTick(time.Now().Add(time.Hour))
	if count != 2 {
		t.Fatal("ran after close")
	}
	restart := New(context.Background(), s.settingsPath, Dialogs{}, client)
	defer restart.ServiceShutdown()
	restart.schedulerTick(time.Now())
	if restart.GetState().Job.Status != "idle" {
		t.Fatal("last successful time lost")
	}
}

func TestFailureNotificationsAndConditionMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	old := DefaultSettings()
	data, _ := json.Marshal(old)
	var fields map[string]json.RawMessage
	json.Unmarshal(data, &fields)
	delete(fields, "notificationConditions")
	data, _ = json.Marshal(fields)
	os.WriteFile(path, data, 0600)
	calls := 0
	s := NewWithIntegrations(context.Background(), path, Dialogs{}, queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) { return nil, errors.New("DO-NOT-LOG-ME") }), Integrations{Notify: func(context.Context, string, string, string) error { calls++; return nil }})
	defer s.ServiceShutdown()
	st := s.GetSettings()
	if !st.NotificationConditions.New || !st.NotificationConditions.Failure || st.NotificationConditions.Success {
		t.Fatal("migration", st)
	}
	st.DesktopNotifications = true
	s.SaveSettings(st)
	if e := s.StartCheck(CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}); e != nil {
		t.Fatal(e)
	}
	if j := awaitJob(t, s); j.Status != "failed" {
		t.Fatal(j)
	}
	if calls != 1 {
		t.Fatal("failed diagnosis did not notify")
	}
	entries, e := s.ListHistory()
	if e != nil || entries[0].Status != "failed" || entries[0].NotificationStatus != "sent" {
		t.Fatal(entries, e)
	}
}

type memorySecret struct{ value string }

func (s *memorySecret) Get(context.Context) (string, error) {
	if s.value == "" {
		return "", errors.New("secret_not_found")
	}
	return s.value, nil
}
func (s *memorySecret) Set(_ context.Context, value string) error { s.value = value; return nil }
func (s *memorySecret) Delete(context.Context) error              { s.value = ""; return nil }
func TestSMTPSecretDoesNotReturnToFrontendOrSettingsAndTestHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	secret := &memorySecret{}
	s := NewWithIntegrations(context.Background(), path, Dialogs{}, nil, Integrations{EmailSecrets: secret, Notify: func(context.Context, string, string, string) error { return nil }})
	defer s.ServiceShutdown()
	if e := s.SaveSMTPPassword("PRIVATE-SMTP-PASSWORD"); e != nil {
		t.Fatal(e)
	}
	status, e := s.GetSMTPPasswordStatus()
	if e != nil || !status.Configured || !status.Available {
		t.Fatal(status, e)
	}
	st := s.GetSettings()
	st.DesktopNotifications = true
	if e = s.SaveSettings(st); e != nil {
		t.Fatal(e)
	}
	data, _ := os.ReadFile(path)
	wire, _ := json.Marshal(status)
	if bytes.Contains(append(data, wire...), []byte("PRIVATE-SMTP-PASSWORD")) {
		t.Fatal("secret leaked")
	}
	outcomes, e := s.SendTestNotification()
	if e != nil || len(outcomes) != 1 || outcomes[0].Status != "sent" {
		t.Fatal(outcomes, e)
	}
	db, e := s.store.Read(context.Background())
	if e != nil || len(db.Records) != 1 || db.Records[0].Status != "test" || len(db.Baselines) != 0 {
		t.Fatal("test changed diagnosis baseline", e)
	}
	if s.GetReport().Summary != nil {
		t.Fatal("test changed latest diagnosis")
	}
	s.DeleteSMTPPassword()
	status, e = s.GetSMTPPasswordStatus()
	if e != nil || status.Configured {
		t.Fatal(status, e)
	}
}
