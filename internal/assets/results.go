// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package assets

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"monatrack/internal/history"
	"monatrack/internal/storage"
	"monatrack/internal/triage"
	"os"
	"path/filepath"
	"regexp"
)

var idPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

func (s Store) resultPath(id string) string { return filepath.Join(s.Dir, "asset-results", id+".json") }
func (s Store) saveResult(ctx context.Context, b SBOM, r history.Record) error {
	if !idPattern.MatchString(b.ID) {
		return errors.New("sbom_invalid")
	}
	if os.MkdirAll(filepath.Join(s.Dir, "asset-results"), 0700) != nil {
		return errors.New("assets_save_failed")
	}
	return storage.WithLock(ctx, s.resultPath(b.ID)+".lock", func() error {
		old, e := storage.ReadRegular(s.resultPath(b.ID), 64<<20)
		if e == nil {
			var previous history.Record
			if json.Unmarshal(old, &previous) != nil {
				return errors.New("assets_load_failed")
			}
			if previous.CompletedAt.After(r.CompletedAt) {
				return nil
			}
		} else if !os.IsNotExist(e) {
			return errors.New("assets_load_failed")
		}
		return storage.Replace(ctx, s.resultPath(b.ID), func(w io.Writer) error { return json.NewEncoder(w).Encode(r) })
	})
}
func (s Store) latest(b SBOM, db history.Database) (*history.Record, error) {
	var latest *history.Record
	// Retained records include updated delivery states, which are authoritative.
	for i := range db.Records {
		r := &db.Records[i]
		if r.SBOMID == b.ID || (r.Scope == b.Scope && r.SBOMID == "" && r.SBOMHash == b.Hash) {
			latest = r
			break
		}
	}
	if !idPattern.MatchString(b.ID) {
		return nil, errors.New("assets_invalid")
	}
	data, e := storage.ReadRegular(s.resultPath(b.ID), 64<<20)
	if e == nil {
		var r history.Record
		if json.Unmarshal(data, &r) != nil || (r.SBOMID != "" && r.SBOMID != b.ID) || (r.SBOMID == "" && r.Scope != b.Scope) {
			return nil, errors.New("assets_load_failed")
		}
		if latest == nil || r.CompletedAt.After(latest.CompletedAt) {
			latest = &r
		}
	} else if !os.IsNotExist(e) {
		return nil, errors.New("assets_load_failed")
	}
	return latest, nil
}
func (s Store) Results(ctx context.Context, assetID string) ([]history.Record, error) {
	c, e := s.Read(ctx)
	if e != nil {
		return nil, e
	}
	db, e := (history.Store{Dir: s.Dir}).Read(ctx)
	if e != nil {
		return nil, e
	}
	rules, err := (triage.Store{Dir: s.Dir}).Read(ctx)
	if err != nil {
		return nil, err
	}
	rr := []history.Record{}
	for _, b := range c.SBOMs {
		if b.AssetID == assetID && b.Active {
			r, e := s.latest(b, db)
			if e != nil {
				return nil, e
			}
			if r != nil {
				rr = append(rr, rules.Record(*r))
			}
		}
	}
	return rr, nil
}

// AcquireExecution coordinates legacy single-SBOM checks with managed batches.
func (s Store) AcquireExecution(ctx context.Context) (func(), error) {
	return storage.AcquireLock(ctx, filepath.Join(s.Dir, "assets-execution.lock"))
}

// Remember keeps the latest result independent of visible history retention.
// Result writes are timestamp-ordered under a separate lock to preserve later checks.
func (s Store) Remember(ctx context.Context, r history.Record) error {
	c, e := s.Read(ctx)
	if e != nil {
		return e
	}
	for _, b := range c.SBOMs {
		if b.ID == r.SBOMID {
			return s.saveResult(ctx, b, r)
		}
	}
	return errors.New("sbom_not_found")
}
