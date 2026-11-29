// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package triage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/storage"
	"monatrack/internal/vulnerability"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

const maxFile = 8 << 20
const maxEntries = 10000

type Decision struct {
	Key             string    `json:"key"`
	AssetID         string    `json:"assetId"`
	Ecosystem       string    `json:"ecosystem"`
	Package         string    `json:"package"`
	Version         string    `json:"version"`
	VulnerabilityID string    `json:"vulnerabilityId"`
	Aliases         []string  `json:"aliases"`
	Status          string    `json:"status"`
	Reason          string    `json:"reason"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
type Change struct {
	Decision       Decision `json:"decision"`
	PreviousStatus string   `json:"previousStatus"`
}
type Database struct {
	SchemaVersion int        `json:"schemaVersion"`
	Decisions     []Decision `json:"decisions"`
	History       []Change   `json:"history"`
}
type Request struct {
	AssetID         string `json:"assetId"`
	Ecosystem       string `json:"ecosystem"`
	Package         string `json:"package"`
	Version         string `json:"version"`
	VulnerabilityID string `json:"vulnerabilityId"`
	Status          string `json:"status"`
	Reason          string `json:"reason"`
}
type Store struct{ Dir string }

func validText(s string, n int) bool {
	return strings.TrimSpace(s) != "" && len(s) <= n && !strings.ContainsFunc(s, unicode.IsControl)
}
func suppressed(status string) bool { return status == "deferred" || status == "accepted_risk" }
func validStatus(status string) bool {
	return slices.Contains([]string{"open", "in_progress", "deferred", "accepted_risk"}, status)
}
func identity(ecosystem, name string) string {
	return history.PackageIdentity(sbom.Package{Ecosystem: ecosystem, QueryName: name})
}
func key(asset, ecosystem, name, version, id string) string {
	data, _ := json.Marshal([]string{asset, identity(ecosystem, name), version, id})
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
func (s Store) read() (Database, error) {
	empty := Database{1, []Decision{}, []Change{}}
	data, e := storage.ReadRegular(filepath.Join(s.Dir, "triage.json"), maxFile)
	if os.IsNotExist(e) {
		return empty, nil
	}
	if e != nil {
		return empty, errors.New("triage_load_failed")
	}
	var db Database
	if json.Unmarshal(data, &db) != nil || db.SchemaVersion != 1 || len(db.Decisions) > maxEntries || len(db.History) > 20000 {
		return empty, errors.New("triage_load_failed")
	}
	seen := map[string]bool{}
	for _, d := range db.Decisions {
		if !validStatus(d.Status) || !validText(d.AssetID, 256) || !validText(d.Ecosystem, 64) || !validText(d.Package, 4096) || !validText(d.Version, 1024) || !validText(d.VulnerabilityID, 256) || len(d.Aliases) > 100 || len(d.Reason) > 4096 || d.Key != key(d.AssetID, d.Ecosystem, d.Package, d.Version, d.VulnerabilityID) || seen[d.Key] || (suppressed(d.Status) && strings.TrimSpace(d.Reason) == "") {
			return empty, errors.New("triage_load_failed")
		}
		seen[d.Key] = true
	}
	if db.Decisions == nil {
		db.Decisions = []Decision{}
	}
	if db.History == nil {
		db.History = []Change{}
	}
	return db, nil
}
func (s Store) Read(ctx context.Context) (Database, error) {
	if _, e := os.Lstat(filepath.Join(s.Dir, "triage.json")); os.IsNotExist(e) {
		return Database{1, []Decision{}, []Change{}}, nil
	}
	var db Database
	e := storage.WithLock(ctx, filepath.Join(s.Dir, "triage.lock"), func() error { var e error; db, e = s.read(); return e })
	return db, e
}
func overlaps(d Decision, id string, aliases []string) bool {
	return d.VulnerabilityID == id || slices.Contains(d.Aliases, id) || slices.Contains(aliases, d.VulnerabilityID) || slices.ContainsFunc(d.Aliases, func(a string) bool { return slices.Contains(aliases, a) })
}
func (db Database) Lookup(asset string, p sbom.Package, v osv.Vulnerability) Decision {
	if asset == "" {
		asset = "local"
	}
	for _, d := range db.Decisions {
		if d.AssetID == asset && identity(d.Ecosystem, d.Package) == identity(p.Ecosystem, p.QueryName) && d.Version == p.Version && overlaps(d, v.ID, v.Aliases) {
			return d
		}
	}
	return Decision{Status: "open"}
}
func (s Store) Set(ctx context.Context, r Request, aliases []string) (Decision, error) {
	var result Decision
	if !validText(r.AssetID, 256) || !validText(r.Package, 4096) || !validText(r.Ecosystem, 64) || !validText(r.Version, 1024) || !validText(r.VulnerabilityID, 256) || !validStatus(r.Status) || len(r.Reason) > 4096 || strings.ContainsAny(r.Reason, "\x00\x1b") || (suppressed(r.Status) && strings.TrimSpace(r.Reason) == "") || len(aliases) > 100 {
		return result, errors.New("triage_invalid")
	}
	e := storage.WithLock(ctx, filepath.Join(s.Dir, "triage.lock"), func() error {
		db, e := s.read()
		if e != nil {
			return e
		}
		if len(db.History) >= 20000 {
			return errors.New("triage_full")
		}
		result = Decision{AssetID: r.AssetID, Ecosystem: r.Ecosystem, Package: r.Package, Version: r.Version, VulnerabilityID: r.VulnerabilityID, Aliases: append([]string{}, aliases...), Status: r.Status, Reason: r.Reason, UpdatedAt: time.Now().UTC()}
		previous := "open"
		at := -1
		for i, d := range db.Decisions {
			if d.AssetID == r.AssetID && identity(d.Ecosystem, d.Package) == identity(r.Ecosystem, r.Package) && d.Version == r.Version && overlaps(d, r.VulnerabilityID, aliases) {
				at = i
				previous = d.Status
				result.VulnerabilityID = d.VulnerabilityID
				result.Aliases = append(result.Aliases, d.Aliases...)
				result.Aliases = append(result.Aliases, r.VulnerabilityID)
				break
			}
		}
		slices.Sort(result.Aliases)
		result.Aliases = slices.Compact(result.Aliases)
		if len(result.Aliases) > 100 {
			return errors.New("triage_full")
		}
		result.Key = key(result.AssetID, result.Ecosystem, result.Package, result.Version, result.VulnerabilityID)
		if at < 0 {
			if len(db.Decisions) >= maxEntries {
				return errors.New("triage_full")
			}
			db.Decisions = append(db.Decisions, result)
		} else {
			db.Decisions[at] = result
		}
		db.History = append(db.History, Change{result, previous})
		data, e := json.MarshalIndent(db, "", "  ")
		if e != nil || len(data) > maxFile {
			return errors.New("triage_full")
		}
		if e = storage.Replace(ctx, filepath.Join(s.Dir, "triage.json"), func(w io.Writer) error { _, e := w.Write(data); return e }); e != nil {
			return errors.New("triage_save_failed")
		}
		return nil
	})
	return result, e
}

// Annotate copies the report; raw detection evidence and historical baselines stay intact.
func (db Database) Annotate(asset string, report vulnerability.Report) vulnerability.Report {
	report.Results = append([]vulnerability.Result{}, report.Results...)
	for i, row := range report.Results {
		row.Handling = map[string]vulnerability.Handling{}
		for _, v := range row.Vulnerabilities {
			d := db.Lookup(asset, row.Package, v)
			row.Handling[v.ID] = vulnerability.Handling{Status: d.Status, Reason: d.Reason, Suppressed: suppressed(d.Status)}
		}
		report.Results[i] = row
	}
	return report
}
func (db Database) Record(r history.Record) history.Record {
	if r.Report != nil {
		report := db.Annotate(r.AssetID, *r.Report)
		r.Report = &report
	}
	return r
}

// NotificationChanges removes held versions without resolving or deleting findings.
func (db Database) NotificationChanges(r history.Record) []history.Change {
	result := []history.Change{}
	asset := r.AssetID
	if asset == "" {
		asset = "local"
	}
	for _, c := range r.Changes {
		if c.Identity == "" {
			result = append(result, c)
			continue
		}
		ecosystem, _, _ := strings.Cut(c.Identity, ":")
		vv := []string{}
		familyHeld := false
		for _, d := range db.Decisions {
			if d.AssetID == asset && identity(d.Ecosystem, d.Package) == c.Identity && overlaps(d, c.ID, c.Aliases) && suppressed(d.Status) {
				familyHeld = true
			}
		}
		for _, version := range c.Versions {
			d := db.Lookup(asset, sbom.Package{Ecosystem: ecosystem, QueryName: c.Package, Version: version}, osv.Vulnerability{ID: c.ID, Aliases: c.Aliases})
			if !suppressed(d.Status) {
				vv = append(vv, version)
			}
		}
		if len(vv) == 0 {
			continue
		}
		c.Versions = vv
		if familyHeld && (c.State == "new" || c.State == "known") {
			// A different, unheld version still needs its own deduplicated notification.
			data, _ := json.Marshal([]any{c.EventID, vv})
			h := sha256.Sum256(data)
			c.EventID = hex.EncodeToString(h[:])
			c.RelatedEvents = nil
			c.State = "new"
		}
		result = append(result, c)
	}
	return result
}
