// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package assets

import (
	"context"
	"encoding/json"
	"errors"
	"monatrack/internal/history"
	"monatrack/internal/notification"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/vulnerability"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type queryFunc func(context.Context, osv.Query) ([]osv.Vulnerability, error)

func (f queryFunc) Query(c context.Context, q osv.Query) ([]osv.Vulnerability, error) { return f(c, q) }

type capture struct{ messages []notification.Message }

func (*capture) Name() string { return "capture" }
func (n *capture) Notify(_ context.Context, m notification.Message) notification.Result {
	n.messages = append(n.messages, m)
	return notification.Result{Status: "sent"}
}
func fixture(t *testing.T) []byte {
	t.Helper()
	b, e := os.ReadFile("../../sample.spdx.json")
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func setup(t *testing.T) Store {
	t.Helper()
	s := Store{Dir: t.TempDir()}
	if e := s.Ensure(context.Background()); e != nil {
		t.Fatal(e)
	}
	return s
}
func add(t *testing.T, s Store, name string) Asset {
	t.Helper()
	a, e := s.Save(context.Background(), AssetInput{Name: name, Type: "linux-server", Enabled: true})
	if e != nil {
		t.Fatal(e)
	}
	return a
}
func register(t *testing.T, s Store, a Asset, key string, data []byte) SBOM {
	t.Helper()
	b, e := s.Register(context.Background(), ImportRequest{AssetID: a.ID, Collection: key, Name: key}, data, "")
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestAssetsGenerationsBatchCacheAndNotifications(t *testing.T) {
	ctx := context.Background()
	s := setup(t)
	a := add(t, s, "Web Server A")
	b := add(t, s, "Batch Server")
	data := fixture(t)
	old := register(t, s, a, "OS", data)
	newer := register(t, s, a, "OS", data)
	register(t, s, a, "Application", data)
	register(t, s, b, "OS", data)
	c, e := s.Read(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if c.SBOMs[0].Active || !c.SBOMs[1].Active || old.ID == newer.ID || len(c.Assets) != 3 {
		t.Fatal(c)
	}
	calls := 0
	client := queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		calls++
		return []osv.Vulnerability{{ID: "GHSA-fixture"}}, nil
	})
	n := &capture{}
	manager := notification.Manager{Store: history.Store{Dir: s.Dir}, Notifiers: []notification.Notifier{n}, Conditions: notification.DefaultConditions(), Language: "en"}
	run := func() {
		batch, e := s.Check(ctx, CheckRequest{All: true, AllowNetwork: true}, client, 100, func(r history.Record) int { manager.Deliver(ctx, r); return 0 })
		if e != nil || len(batch.Items) != 3 || batch.Code != 1 {
			t.Fatal(batch, e)
		}
	}
	run()
	if calls != 1 || len(n.messages) != 3 {
		t.Fatal("cache or per-scope notifications", calls, len(n.messages))
	}
	names := map[string]bool{}
	for _, m := range n.messages {
		names[m.AssetName] = true
		_, text := m.Render(false)
		if !strings.Contains(text, m.AssetName) {
			t.Fatal("asset missing from compact notification")
		}
	}
	if !names[a.Name] || !names[b.Name] {
		t.Fatal(names)
	}
	run()
	if calls != 2 || len(n.messages) != 3 {
		t.Fatal("known findings resent", calls, len(n.messages))
	}
	o, e := s.Overview(ctx)
	if e != nil || o.UniqueVulnerabilities != 1 || o.AffectedAssets != 2 || o.Findings != 2 || o.ActiveSBOMs != 3 || o.Catalog.LastBatchAt == nil {
		t.Fatal(o, e)
	}
	// A third asset must have a new event even for the same known vulnerability.
	third := add(t, s, "Third server")
	register(t, s, third, "OS", data)
	batch, e := s.Check(ctx, CheckRequest{AssetID: third.ID, AllowNetwork: true}, client, 100, func(r history.Record) int { manager.Deliver(ctx, r); return 0 })
	if e != nil || batch.Items[0].Record.Changes[0].State != "new" || len(n.messages) != 4 {
		t.Fatal(batch, e)
	}
}
func TestMigrationPreservesHistoryBaselineAndDelivery(t *testing.T) {
	ctx := context.Background()
	s := Store{Dir: t.TempDir()}
	data := fixture(t)
	pp, e := sbom.ReadSPDX(strings.NewReader(string(data)))
	if e != nil {
		t.Fatal(e)
	}
	report, e := vulnerability.Check(ctx, pp, queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		return []osv.Vulnerability{{ID: "GHSA-fixture"}}, nil
	}))
	if e != nil {
		t.Fatal(e)
	}
	hs := history.Store{Dir: s.Dir}
	r, e := hs.Commit(ctx, history.Record{Scope: "legacy-scope", Source: "old folder", Status: "completed", StartedAt: time.Now(), CompletedAt: time.Now(), Report: &report}, data, 100)
	if e != nil {
		t.Fatal(e)
	}
	claimed, e := hs.Claim(ctx, r.ID, r.Scope, "capture", r.Changes)
	if e != nil {
		t.Fatal(e)
	}
	if e = hs.FinishDelivery(ctx, r.ID, r.Scope, "capture", "sent", "", claimed); e != nil {
		t.Fatal(e)
	}
	before, _ := os.ReadFile(filepath.Join(s.Dir, "history.json"))
	if e = s.Ensure(ctx); e != nil {
		t.Fatal(e)
	}
	if e = s.Ensure(ctx); e != nil {
		t.Fatal(e)
	}
	c, e := s.Read(ctx)
	if e != nil || len(c.Assets) != 1 || len(c.SBOMs) != 1 || c.SBOMs[0].Scope != "legacy-scope" {
		t.Fatal(c, e)
	}
	after, _ := os.ReadFile(filepath.Join(s.Dir, "history.json"))
	backup, _ := os.ReadFile(filepath.Join(s.Dir, "assets-migration-backup", "history.json"))
	if string(before) != string(after) || string(backup) != string(before) {
		t.Fatal("legacy history changed or not backed up")
	}
	n := &capture{}
	manager := notification.Manager{Store: hs, Notifiers: []notification.Notifier{n}, Conditions: notification.DefaultConditions()}
	batch, e := s.Check(ctx, CheckRequest{All: true, AllowNetwork: true}, queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		return []osv.Vulnerability{{ID: "GHSA-fixture"}}, nil
	}), 100, func(r history.Record) int { manager.Deliver(ctx, r); return 0 })
	if e != nil || len(n.messages) != 0 || batch.Items[0].Record.Changes[0].State != "known" {
		t.Fatal(batch, e, len(n.messages))
	}
}
func TestMigrationFailsWithoutLosingOriginals(t *testing.T) {
	ctx := context.Background()
	s := Store{Dir: t.TempDir()}
	hs := history.Store{Dir: s.Dir}
	data := fixture(t)
	r := vulnerability.Report{CompletedAt: time.Now()}
	record, e := hs.Commit(ctx, history.Record{Scope: "old", Status: "completed", CompletedAt: time.Now(), Report: &r}, data, 100)
	if e != nil {
		t.Fatal(e)
	}
	original, _ := os.ReadFile(filepath.Join(s.Dir, "history.json"))
	os.WriteFile(filepath.Join(s.Dir, "sboms", record.SBOMHash+".spdx.json"), []byte("broken"), 0600)
	if s.Ensure(ctx) == nil {
		t.Fatal("corrupt snapshot accepted")
	}
	if _, e = os.Stat(s.path()); !os.IsNotExist(e) {
		t.Fatal("partial catalog published")
	}
	after, _ := os.ReadFile(filepath.Join(s.Dir, "history.json"))
	if string(original) != string(after) {
		t.Fatal("history lost")
	}
}
func TestFreshnessUnknownGenerationAndRetention(t *testing.T) {
	ctx := context.Background()
	s := setup(t)
	a := add(t, s, "Unknown")
	var doc map[string]any
	json.Unmarshal(fixture(t), &doc)
	ci := doc["creationInfo"].(map[string]any)
	delete(ci, "created")
	data, _ := json.Marshal(doc)
	b := register(t, s, a, "OS", data)
	if b.GeneratedAt != nil || Freshness(b, 30, time.Now()) != "unknown" {
		t.Fatal(b)
	}
	old := time.Now().Add(-31 * 24 * time.Hour)
	b.GeneratedAt = &old
	if Freshness(b, 30, time.Now()) != "stale" {
		t.Fatal("age ignored")
	}
	register(t, s, a, "App", data)
	batch, e := s.Check(ctx, CheckRequest{All: true, AllowNetwork: true}, queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		return []osv.Vulnerability{{ID: "X"}}, nil
	}), 1, nil)
	if e != nil || batch.Code != 1 {
		t.Fatal(batch, e)
	}
	o, e := s.Overview(ctx)
	if e != nil || o.Findings != 1 || o.ActiveSBOMs != 2 {
		t.Fatal("latest result lost to retention", o, e)
	}
	rr, e := s.Results(ctx, a.ID)
	if e != nil || len(rr) != 2 {
		t.Fatal(rr, e)
	}
}
func TestBatchFailureContinuesAndEditsCannotRace(t *testing.T) {
	ctx := context.Background()
	s := setup(t)
	a := add(t, s, "A")
	b := add(t, s, "B")
	register(t, s, a, "OS", fixture(t))
	register(t, s, b, "OS", fixture(t))
	calls := 0
	batch, e := s.Check(ctx, CheckRequest{All: true, AllowNetwork: true}, queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("DO NOT LEAK")
		}
		return nil, nil
	}), 100, nil)
	if e != nil || batch.Code != 2 || len(batch.Items) != 2 || batch.Items[1].Record.Status != "completed" {
		t.Fatal(batch, e)
	}
	c, _ := s.Read(ctx)
	if c.LastBatchAt != nil {
		t.Fatal("failed batch marked successful")
	}
	entered := make(chan struct{})
	done := make(chan struct{})
	running, cancel := context.WithCancel(ctx)
	go func() {
		defer close(done)
		s.Check(running, CheckRequest{All: true, AllowNetwork: true}, queryFunc(func(ctx context.Context, _ osv.Query) ([]osv.Vulnerability, error) {
			close(entered)
			<-ctx.Done()
			return nil, ctx.Err()
		}), 100, nil)
	}()
	<-entered
	short, stop := context.WithTimeout(ctx, 30*time.Millisecond)
	defer stop()
	if e = s.Delete(short, a.ID); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal("edit raced batch", e)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("cancel hung")
	}
	if e = s.Delete(ctx, a.ID); e != nil {
		t.Fatal(e)
	}
	if s.Delete(ctx, LocalID) == nil {
		t.Fatal("deleted Local PC")
	}
}
func TestCorruptCatalogAndSnapshotAreNotSilentlyReset(t *testing.T) {
	ctx := context.Background()
	s := setup(t)
	a := add(t, s, "A")
	b := register(t, s, a, "OS", fixture(t))
	os.WriteFile(filepath.Join(s.Dir, "asset-sboms", b.Hash+".spdx.json"), []byte("broken"), 0600)
	if _, _, e := s.Get(ctx, b.ID); e == nil {
		t.Fatal("snapshot corruption ignored")
	}
	os.WriteFile(s.path(), []byte("broken"), 0600)
	if s.Ensure(ctx) == nil {
		t.Fatal("catalog reset")
	}
}

func TestBatchNotificationsGroupAssetsAndKeepDeduplication(t *testing.T) {
	ctx := context.Background()
	s := setup(t)
	for _, name := range []string{"Web", "Batch"} {
		a := add(t, s, name)
		register(t, s, a, "OS", fixture(t))
	}
	n := &capture{}
	m := notification.Manager{Store: history.Store{Dir: s.Dir}, Notifiers: []notification.Notifier{n}, Conditions: notification.DefaultConditions(), Language: "en"}
	q := queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		return []osv.Vulnerability{{ID: "GHSA-fixture"}}, nil
	})
	for range 2 {
		rr := []history.Record{}
		_, e := s.Check(ctx, CheckRequest{All: true, AllowNetwork: true}, q, 100, func(r history.Record) int { rr = append(rr, r); return 0 })
		if e != nil {
			t.Fatal(e)
		}
		for _, o := range m.DeliverBatch(ctx, rr) {
			if o.Status != "sent" {
				t.Fatal(o)
			}
		}
	}
	if len(n.messages) != 1 || len(n.messages[0].Groups) != 2 {
		t.Fatal(n.messages)
	}
	_, body := n.messages[0].Render(true)
	if !strings.Contains(body, "Affected assets: 2") || !strings.Contains(body, "Web") || !strings.Contains(body, "Batch") {
		t.Fatal(body)
	}
}
func TestArchivedDiagnosisDoesNotReplaceCurrentBaseline(t *testing.T) {
	ctx := context.Background()
	s := setup(t)
	a := add(t, s, "A")
	old := register(t, s, a, "OS", fixture(t))
	current := register(t, s, a, "OS", fixture(t))
	q := queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		return []osv.Vulnerability{{ID: "X"}}, nil
	})
	if _, e := s.Check(ctx, CheckRequest{SBOMID: current.ID, AllowNetwork: true}, q, 100, nil); e != nil {
		t.Fatal(e)
	}
	q = queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) { return nil, nil })
	if _, e := s.Check(ctx, CheckRequest{SBOMID: old.ID, AllowNetwork: true}, q, 100, nil); e != nil {
		t.Fatal(e)
	}
	db, e := (history.Store{Dir: s.Dir}).Read(ctx)
	if e != nil || len(db.Baselines[current.Scope].Findings) != 1 {
		t.Fatal(db, e)
	}
}
