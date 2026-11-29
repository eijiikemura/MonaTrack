// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package assets

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"monatrack/internal/history"
	"monatrack/internal/sbom"
	"monatrack/internal/storage"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

const maxCatalog = 16 << 20

var digest = regexp.MustCompile(`^[a-f0-9]{64}$`)

type Store struct{ Dir string }

func (s Store) exclusive(ctx context.Context, fn func() error) error {
	return storage.WithLock(ctx, filepath.Join(s.Dir, "assets-execution.lock"), fn)
}
func (s Store) path() string { return filepath.Join(s.Dir, "assets.json") }
func (s Store) read() (Catalog, error) {
	b, e := storage.ReadRegular(s.path(), maxCatalog)
	if e != nil {
		return Catalog{}, errors.New("assets_load_failed")
	}
	var c Catalog
	if json.Unmarshal(b, &c) != nil || c.SchemaVersion != 1 || c.StaleDays < 1 || c.StaleDays > 3650 || len(c.Assets) > 128 || len(c.SBOMs) > 512 {
		return c, errors.New("assets_invalid")
	}
	seen := map[string]bool{}
	ids := map[string]bool{}
	active := map[string]bool{}
	for _, a := range c.Assets {
		if a.ID == "" || seen[a.ID] || !validInput(AssetInput{a.ID, a.Name, a.Type, a.Description, a.Enabled}) {
			return c, errors.New("assets_invalid")
		}
		seen[a.ID] = true
	}
	if !seen[LocalID] {
		return c, errors.New("assets_invalid")
	}
	for _, b := range c.SBOMs {
		if b.ID == "" || ids[b.ID] || !seen[b.AssetID] || !digest.MatchString(b.Hash) || b.Format != "SPDX-2.3" || b.Scope == "" || !validText(b.Collection, 256) {
			return c, errors.New("assets_invalid")
		}
		ids[b.ID] = true
		key := b.AssetID + "\x00" + b.Collection
		if b.Active && active[key] {
			return c, errors.New("assets_invalid")
		}
		if b.Active {
			active[key] = true
		}
	}
	if c.Assets == nil {
		c.Assets = []Asset{}
	}
	if c.SBOMs == nil {
		c.SBOMs = []SBOM{}
	}
	return c, nil
}
func (s Store) write(ctx context.Context, c Catalog) error {
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil || len(b) > maxCatalog {
		return errors.New("assets_full")
	}
	if e = storage.Replace(ctx, s.path(), func(w io.Writer) error { _, e := w.Write(b); return e }); e != nil {
		return errors.New("assets_save_failed")
	}
	return nil
}

// Ensure migrates without rewriting the legacy files. The catalog is published last.
func (s Store) Ensure(ctx context.Context) error {
	return s.exclusive(ctx, func() error {
		return storage.WithLock(ctx, filepath.Join(s.Dir, "assets.lock"), func() error {
			if _, e := os.Lstat(s.path()); e == nil {
				_, e = s.read()
				return e
			} else if !os.IsNotExist(e) {
				return errors.New("assets_load_failed")
			}
			h := history.Store{Dir: s.Dir}
			db, e := h.Read(ctx)
			if e != nil {
				return e
			}
			if e = s.Backup(ctx, filepath.Join(s.Dir, "history.json"), "history.json"); e != nil {
				return e
			}
			now := time.Now().UTC()
			c := Catalog{SchemaVersion: 1, Assets: []Asset{{ID: LocalID, Name: "Local PC", Type: "local-pc", Enabled: true, CreatedAt: now, UpdatedAt: now}}, SBOMs: []SBOM{}, StaleDays: 30}
			// Oldest first so the latest generation is active. Baselines retained outside
			// the visible history are also migrated; their comparison scope is unchanged.
			seen := map[string]string{}
			migrate := func(scope, source, hash string, at time.Time) error {
				if hash == "" || seen[scope] == hash {
					return nil
				}
				if !digest.MatchString(hash) {
					return errors.New("migration_failed")
				}
				b, e := storage.ReadRegular(filepath.Join(s.Dir, "sboms", hash+".spdx.json"), sbom.MaxSize)
				if e != nil {
					return errors.New("migration_failed")
				}
				if sum(b) != hash {
					return errors.New("migration_failed")
				}
				item, e := s.addData(ctx, &c, ImportRequest{AssetID: LocalID, Collection: "legacy:" + scope, Name: source}, b, scope, at)
				if e != nil {
					return errors.New("migration_failed")
				}
				_ = item
				seen[scope] = hash
				return nil
			}
			for i := len(db.Records) - 1; i >= 0; i-- {
				r := db.Records[i]
				if e = migrate(r.Scope, r.Source, r.SBOMHash, r.CompletedAt); e != nil {
					return e
				}
			}
			for scope, b := range db.Baselines {
				if e = migrate(scope, "Imported history", b.SBOMHash, b.At); e != nil {
					return e
				}
			}
			for _, b := range c.SBOMs {
				for _, r := range db.Records {
					if r.Scope == b.Scope && r.SBOMHash == b.Hash {
						if e := s.saveResult(ctx, b, r); e != nil {
							return e
						}
						break
					}
				}
			}
			return s.write(ctx, c)
		})
	})
}
func (s Store) Backup(ctx context.Context, path, name string) error {
	b, e := storage.ReadRegular(path, 64<<20)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return errors.New("migration_backup_failed")
	}
	dir := filepath.Join(s.Dir, "assets-migration-backup")
	if os.MkdirAll(dir, 0700) != nil {
		return errors.New("migration_backup_failed")
	}
	dest := filepath.Join(dir, name)
	if old, e := storage.ReadRegular(dest, 64<<20); e == nil {
		if string(old) == string(b) {
			return nil
		}
		return errors.New("migration_backup_exists")
	} else if !os.IsNotExist(e) {
		return errors.New("migration_backup_failed")
	}
	if storage.Create(ctx, dest, func(w io.Writer) error { _, e := w.Write(b); return e }) != nil {
		return errors.New("migration_backup_failed")
	}
	return nil
}
func (s Store) Read(ctx context.Context) (Catalog, error) {
	var c Catalog
	e := storage.WithLock(ctx, filepath.Join(s.Dir, "assets.lock"), func() error { var e error; c, e = s.read(); return e })
	return c, e
}
func (s Store) mutate(ctx context.Context, fn func(*Catalog) error) error {
	return s.exclusive(ctx, func() error { return s.update(ctx, fn) })
}
func (s Store) update(ctx context.Context, fn func(*Catalog) error) error {
	return storage.WithLock(ctx, filepath.Join(s.Dir, "assets.lock"), func() error {
		c, e := s.read()
		if e != nil {
			return e
		}
		if e = fn(&c); e != nil {
			return e
		}
		return s.write(ctx, c)
	})
}
func validText(v string, n int) bool {
	return strings.TrimSpace(v) != "" && len(v) <= n && !strings.ContainsFunc(v, unicode.IsControl)
}
func validInput(a AssetInput) bool {
	switch a.Type {
	case "local-pc", "windows-server", "linux-server", "application", "other":
	default:
		return false
	}
	return validText(a.Name, 256) && len(a.Description) <= 4096
}
func (s Store) Save(ctx context.Context, a AssetInput) (Asset, error) {
	var saved Asset
	if !validInput(a) {
		return saved, errors.New("asset_invalid")
	}
	e := s.mutate(ctx, func(c *Catalog) error {
		now := time.Now().UTC()
		if a.ID == "" {
			if len(c.Assets) >= 128 {
				return errors.New("assets_full")
			}
			saved = Asset{history.NewID(), a.Name, a.Type, a.Description, a.Enabled, now, now}
			c.Assets = append(c.Assets, saved)
			return nil
		}
		for i, old := range c.Assets {
			if old.ID == a.ID {
				if old.ID == LocalID && a.Type != "local-pc" {
					return errors.New("asset_invalid")
				}
				saved = Asset{old.ID, a.Name, a.Type, a.Description, a.Enabled, old.CreatedAt, now}
				c.Assets[i] = saved
				return nil
			}
		}
		return errors.New("asset_not_found")
	})
	return saved, e
}
func (s Store) Delete(ctx context.Context, id string) error {
	if id == LocalID {
		return errors.New("local_asset_required")
	}
	return s.mutate(ctx, func(c *Catalog) error {
		found := false
		aa := []Asset{}
		bb := []SBOM{}
		for _, a := range c.Assets {
			if a.ID == id {
				found = true
			} else {
				aa = append(aa, a)
			}
		}
		if !found {
			return errors.New("asset_not_found")
		}
		for _, b := range c.SBOMs {
			if b.AssetID != id {
				bb = append(bb, b)
			}
		}
		c.Assets = aa
		c.SBOMs = bb
		return nil
	})
}
func sum(b []byte) string { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
func (s Store) addData(ctx context.Context, c *Catalog, r ImportRequest, data []byte, scope string, registered time.Time) (SBOM, error) {
	var item SBOM
	if len(c.SBOMs) >= 512 {
		return item, errors.New("assets_full")
	}
	found := false
	for _, a := range c.Assets {
		if a.ID == r.AssetID {
			found = true
		}
	}
	if !found {
		return item, errors.New("asset_not_found")
	}
	if !validText(r.Collection, 256) || !validText(r.Name, 4096) {
		return item, errors.New("sbom_metadata_invalid")
	}
	packages, e := sbom.ReadSPDX(bytes.NewReader(data))
	if e != nil {
		return item, errors.New("sbom_invalid")
	}
	var header struct {
		CreationInfo struct {
			Created  string   `json:"created"`
			Creators []string `json:"creators"`
		} `json:"creationInfo"`
	}
	if json.Unmarshal(data, &header) != nil {
		return item, errors.New("sbom_invalid")
	}
	var generated *time.Time
	if at, e := time.Parse(time.RFC3339, header.CreationInfo.Created); e == nil {
		at = at.UTC()
		generated = &at
	}
	tools := []string{}
	for _, v := range header.CreationInfo.Creators {
		if strings.HasPrefix(v, "Tool:") {
			tools = append(tools, strings.TrimSpace(strings.TrimPrefix(v, "Tool:")))
		}
	}
	if scope == "" {
		scope = history.Scope("asset", r.AssetID+"\x00"+r.Collection, nil, 0, 0)
	}
	// Keep a comparison slot for each collection, including inactive generations.
	scopes := map[string]bool{scope: true}
	for _, b := range c.SBOMs {
		scopes[b.Scope] = true
	}
	if len(scopes) > 256 {
		return item, errors.New("assets_full")
	}
	hash := sum(data)
	dir := filepath.Join(s.Dir, "asset-sboms")
	if os.MkdirAll(dir, 0700) != nil {
		return item, errors.New("assets_save_failed")
	}
	path := filepath.Join(dir, hash+".spdx.json")
	if old, e := storage.ReadRegular(path, sbom.MaxSize); e == nil {
		if sum(old) != hash {
			return item, errors.New("sbom_corrupt")
		}
	} else if os.IsNotExist(e) {
		if storage.Create(ctx, path, func(w io.Writer) error { _, e := w.Write(data); return e }) != nil {
			return item, errors.New("assets_save_failed")
		}
	} else {
		return item, errors.New("assets_save_failed")
	}
	for i, b := range c.SBOMs {
		if b.AssetID == r.AssetID && b.Collection == r.Collection {
			c.SBOMs[i].Active = false
			scope = b.Scope
		}
	}
	item = SBOM{history.NewID(), r.AssetID, r.Collection, r.Name, "SPDX-2.3", hash, generated, registered, len(packages), strings.Join(tools, ", "), true, scope}
	c.SBOMs = append(c.SBOMs, item)
	for i, a := range c.Assets {
		if a.ID == r.AssetID {
			c.Assets[i].UpdatedAt = time.Now().UTC()
		}
	}
	return item, nil
}
func (s Store) Import(ctx context.Context, r ImportRequest) (SBOM, error) {
	b, e := storage.ReadRegular(r.File, sbom.MaxSize)
	if e != nil {
		return SBOM{}, errors.New("sbom_invalid")
	}
	return s.Register(ctx, r, b, "")
}

// Register also accepts trusted, locally generated scan bytes; both use the parser.
func (s Store) Register(ctx context.Context, r ImportRequest, data []byte, legacyScope string) (SBOM, error) {
	var item SBOM
	e := s.mutate(ctx, func(c *Catalog) error {
		var e error
		item, e = s.addData(ctx, c, r, data, legacyScope, time.Now().UTC())
		return e
	})
	return item, e
}
func (s Store) Bytes(item SBOM) ([]byte, error) {
	if !digest.MatchString(item.Hash) {
		return nil, errors.New("sbom_invalid")
	}
	b, e := storage.ReadRegular(filepath.Join(s.Dir, "asset-sboms", item.Hash+".spdx.json"), sbom.MaxSize)
	if e != nil || sum(b) != item.Hash {
		return nil, errors.New("sbom_corrupt")
	}
	return b, nil
}
func (s Store) Get(ctx context.Context, id string) (SBOM, []byte, error) {
	c, e := s.Read(ctx)
	if e != nil {
		return SBOM{}, nil, e
	}
	for _, b := range c.SBOMs {
		if b.ID == id {
			data, e := s.Bytes(b)
			return b, data, e
		}
	}
	return SBOM{}, nil, errors.New("sbom_not_found")
}
func (s Store) SetStaleDays(ctx context.Context, days int) error {
	if days < 1 || days > 3650 {
		return errors.New("stale_days_invalid")
	}
	return s.mutate(ctx, func(c *Catalog) error { c.StaleDays = days; return nil })
}

// RegisterCurrent avoids creating a generation for every repeated diagnosis of
// unchanged local data, while explicit Import always records a new generation.
func (s Store) RegisterCurrent(ctx context.Context, r ImportRequest, data []byte, scope string) (SBOM, error) {
	item, release, e := s.PrepareCurrent(ctx, r, data, scope)
	if e != nil {
		return item, e
	}
	release()
	return item, nil
}

// PrepareCurrent registers a local snapshot and holds the execution lock through
// diagnosis, preventing a concurrent import from changing its comparison scope.
func (s Store) PrepareCurrent(ctx context.Context, r ImportRequest, data []byte, scope string) (SBOM, func(), error) {
	var item SBOM
	release, e := s.AcquireExecution(ctx)
	if e != nil {
		return item, nil, e
	}
	e = s.update(ctx, func(c *Catalog) error {
		for _, b := range c.SBOMs {
			if b.AssetID == r.AssetID && b.Scope == scope && b.Active && b.Hash == sum(data) {
				if _, e := s.Bytes(b); e != nil {
					return e
				}
				item = b
				return nil
			}
		}
		var e error
		item, e = s.addData(ctx, c, r, data, scope, time.Now().UTC())
		return e
	})
	if e != nil {
		release()
		return item, nil, e
	}
	return item, release, nil
}
