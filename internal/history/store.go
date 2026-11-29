// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package history

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"monatrack/internal/storage"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const maxDatabase = 64 << 20

type Store struct{ Dir string }

func empty() Database { return Database{1, []Record{}, map[string]Baseline{}, map[string]Delivery{}} }
func (s Store) read() (Database, error) {
	path := filepath.Join(s.Dir, "history.json")
	data, err := storage.ReadRegular(path, maxDatabase)
	if os.IsNotExist(err) {
		return empty(), nil
	}
	if err != nil {
		return Database{}, errors.New("history_load_failed")
	}

	var db Database
	decoder := json.NewDecoder(bytes.NewReader(data))
	if decoder.Decode(&db) != nil {
		return Database{}, errors.New("history_load_failed")
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF || db.SchemaVersion != 1 || db.Baselines == nil || db.Deliveries == nil {
		return Database{}, errors.New("history_load_failed")
	}
	return db, nil
}
func (s Store) transaction(ctx context.Context, change func(*Database) error) error {
	return storage.WithLock(ctx, filepath.Join(s.Dir, "history.lock"), func() error {
		db, err := s.read()
		if err != nil {
			return err
		}
		if err = change(&db); err != nil {
			return err
		}
		data, err := json.MarshalIndent(db, "", "  ")
		if err != nil || len(data) > maxDatabase {
			return errors.New("history_full")
		}
		if err = storage.Replace(ctx, filepath.Join(s.Dir, "history.json"), func(w io.Writer) error { _, err := w.Write(data); return err }); err != nil {
			return errors.New("history_save_failed")
		}
		return nil
	})
}
func (s Store) Read(ctx context.Context) (Database, error) {
	var db Database
	err := storage.WithLock(ctx, filepath.Join(s.Dir, "history.lock"), func() error { var err error; db, err = s.read(); return err })
	return db, err
}
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("system randomness unavailable")
	}
	return hex.EncodeToString(b[:])
}
func (s Store) Commit(ctx context.Context, record Record, sbom []byte, limit int) (Record, error) {
	if limit < 1 || limit > 200 {
		return Record{}, errors.New("history_limit_invalid")
	}
	record.ID = NewID()
	record.Changes = []Change{}
	record.Notifications = []Delivery{}
	err := s.transaction(ctx, func(db *Database) error {
		if record.Status == "completed" && record.Report != nil {
			if _, ok := db.Baselines[record.Scope]; !ok && len(db.Baselines) >= 256 {
				return errors.New("history_full")
			}
			changes, baseline := Compare(db.Baselines[record.Scope].Findings, *record.Report, !record.Partial, record.CompletedAt)
			record.Changes = changes
			if len(sbom) > 0 {
				sum := sha256.Sum256(sbom)
				record.SBOMHash = hex.EncodeToString(sum[:])
				directory := filepath.Join(s.Dir, "sboms")
				if err := os.MkdirAll(directory, 0700); err != nil {
					return errors.New("history_save_failed")
				}
				path := filepath.Join(directory, record.SBOMHash+".spdx.json")
				if old, err := os.ReadFile(path); err == nil {
					if sha256.Sum256(old) != sum {
						return errors.New("history_load_failed")
					}
				} else if os.IsNotExist(err) {
					if err := storage.Create(ctx, path, func(w io.Writer) error { _, err := w.Write(sbom); return err }); err != nil {
						return errors.New("history_save_failed")
					}
				} else {
					return errors.New("history_save_failed")
				}
			}
			db.Baselines[record.Scope] = Baseline{record.CompletedAt, baseline, record.SBOMHash}
		}
		db.Records = append([]Record{record}, db.Records...)
		if len(db.Records) > limit {
			db.Records = db.Records[:limit]
		}
		return nil
	})
	return record, err
}

// Claim persists a reservation before side effects. A crashed/ambiguous sending
// attempt is never automatically replayed: incoming webhooks have no idempotency key.
func (s Store) Claim(ctx context.Context, recordID, scope, channel string, candidates []Change) ([]Change, error) {
	claimed := []Change{}
	err := s.transaction(ctx, func(db *Database) error {
		for _, c := range candidates {
			if c.State != "new" && c.State != "known" {
				continue
			}
			blocked := false
			for _, event := range append([]string{c.EventID}, c.RelatedEvents...) {
				d, ok := db.Deliveries[scope+":"+channel+":"+event]
				if ok && d.Status != "failed" {
					blocked = true
					break
				}
			}
			if blocked {
				continue
			}
			d := Delivery{channel, c.EventID, "sending", time.Now().UTC(), ""}
			db.Deliveries[scope+":"+channel+":"+c.EventID] = d
			claimed = append(claimed, c)
			for i := range db.Records {
				if db.Records[i].ID == recordID {
					db.Records[i].Notifications = append(db.Records[i].Notifications, d)
				}
			}
		}
		return nil
	})
	return claimed, err
}
func (s Store) FinishDelivery(ctx context.Context, recordID, scope, channel, status, code string, changes []Change) error {
	return s.transaction(ctx, func(db *Database) error {
		for _, c := range changes {
			d := Delivery{channel, c.EventID, status, time.Now().UTC(), code}
			db.Deliveries[scope+":"+channel+":"+c.EventID] = d
			for i := range db.Records {
				if db.Records[i].ID == recordID {
					for j, old := range db.Records[i].Notifications {
						if old.Channel == channel && old.EventID == c.EventID {
							db.Records[i].Notifications[j] = d
						}
					}
				}
			}
		}
		return nil
	})
}

var hashFile = regexp.MustCompile(`^[0-9a-f]{64}\.spdx\.json$`)

// Prune only app-owned immutable snapshots, under the same writer lock as Commit.
func (s Store) Prune(ctx context.Context) error {
	return storage.WithLock(ctx, filepath.Join(s.Dir, "history.lock"), func() error {
		db, err := s.read()
		if err != nil {
			return err
		}
		keep := map[string]bool{}
		for _, r := range db.Records {
			keep[r.SBOMHash+".spdx.json"] = true
		}
		for _, b := range db.Baselines {
			keep[b.SBOMHash+".spdx.json"] = true
		}
		files, err := os.ReadDir(filepath.Join(s.Dir, "sboms"))
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, f := range files {
			if hashFile.MatchString(f.Name()) && !keep[f.Name()] {
				if err := os.Remove(filepath.Join(s.Dir, "sboms", f.Name())); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
