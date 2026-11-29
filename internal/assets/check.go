// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package assets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/triage"
	"monatrack/internal/vulnerability"
	"time"
)

type cacheClient struct {
	client vulnerability.Querier
	values map[osv.Query][]osv.Vulnerability
}

func (c *cacheClient) Query(ctx context.Context, q osv.Query) ([]osv.Vulnerability, error) {
	if v, ok := c.values[q]; ok {
		return v, nil
	}
	v, e := c.client.Query(ctx, q)
	if e == nil && len(c.values) < 10000 {
		c.values[q] = v
	}
	return v, e
}
func MergeCode(a, b int) int {
	bit := (a | b) & 4
	a &= 3
	b &= 3
	if a == 2 || b == 2 {
		return 2 | bit
	}
	if a == 1 || b == 1 {
		return 1 | bit
	}
	if a == 3 || b == 3 {
		return 3 | bit
	}
	return bit
}
func Partial(data []byte) bool {
	var head struct {
		Comment string `json:"comment"`
	}
	var meta struct {
		Scan struct {
			Status string `json:"status"`
		} `json:"monatrack_scan"`
	}
	return json.Unmarshal(data, &head) == nil && json.Unmarshal([]byte(head.Comment), &meta) == nil && meta.Scan.Status != "" && meta.Scan.Status != "complete"
}

// Check serializes whole batches and catalog edits across processes. onRecord runs
// after durable diagnosis storage and may deliver notifications using its own lock.
func (s Store) Check(ctx context.Context, r CheckRequest, client vulnerability.Querier, limit int, onRecord func(history.Record) int) (Batch, error) {
	result := Batch{Items: []CheckItem{}}
	selectors := 0
	if r.All {
		selectors++
	}
	if r.AssetID != "" {
		selectors++
	}
	if r.SBOMID != "" {
		selectors++
	}
	if selectors != 1 || !r.AllowNetwork || client == nil {
		return result, errors.New("check_request_invalid")
	}
	e := s.exclusive(ctx, func() error {
		c, e := s.Read(ctx)
		if e != nil {
			return e
		}
		if _, e := (history.Store{Dir: s.Dir}).Read(ctx); e != nil {
			return e
		}
		aa := map[string]Asset{}
		for _, a := range c.Assets {
			aa[a.ID] = a
		}
		if r.AssetID != "" {
			if _, ok := aa[r.AssetID]; !ok {
				return errors.New("asset_not_found")
			}
		}
		selected := []SBOM{}
		for _, b := range c.SBOMs {
			if r.SBOMID != "" {
				if b.ID == r.SBOMID {
					selected = append(selected, b)
				}
				continue
			}
			if b.Active && aa[b.AssetID].Enabled && (r.All || b.AssetID == r.AssetID) {
				selected = append(selected, b)
			}
		}
		if r.SBOMID != "" && len(selected) == 0 {
			return errors.New("sbom_not_found")
		}
		if len(selected) == 0 {
			result.Code = 3
			return nil
		}
		rules, err := (triage.Store{Dir: s.Dir}).Read(ctx)
		if err != nil {
			return err
		}
		cache := &cacheClient{client: client, values: map[osv.Query][]osv.Vulnerability{}}
		success := true
		for _, b := range selected {
			if ctx.Err() != nil {
				result.Code = MergeCode(result.Code, 2)
				return ctx.Err()
			}
			a := aa[b.AssetID]
			now := time.Now().UTC()
			scope := b.Scope
			if !b.Active {
				scope = history.Scope("archived-sbom", b.ID, nil, 0, 0)
			}
			record := history.Record{AssetID: a.ID, AssetName: a.Name, SBOMID: b.ID, Scheduled: r.Scheduled, Scope: scope, Source: a.Name + " / " + b.Name, StartedAt: now, Status: "failed", ErrorCode: "check_failed"}
			data, e := s.Bytes(b)
			code := 2
			if e == nil {
				var pp []sbom.Package
				pp, e = sbom.ReadSPDX(bytes.NewReader(data))
				if e == nil {
					report, checkErr := vulnerability.Check(ctx, pp, cache)
					e = checkErr
					if e == nil {
						report = rules.Annotate(a.ID, report)
						record.Status = "completed"
						record.ErrorCode = ""
						record.Report = &report
						record.Partial = Partial(data)
						code = 0
						matched := 0
						for _, v := range report.Results {
							if v.Package.SkipReason != "" {
								if code == 0 {
									code = 3
								}
							} else {
								matched++
							}
							actionable, _ := vulnerability.Count(v)
							if actionable > 0 {
								code = 1
							}
						}
						if (matched == 0 || record.Partial) && code == 0 {
							code = 3
						}
					}
				}
			}
			if e != nil {
				success = false
				data = nil
				if ctx.Err() != nil {
					record.Status = "cancelled"
					record.ErrorCode = "cancelled"
				}
			}
			record.CompletedAt = time.Now().UTC()
			save, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			saved, err := (history.Store{Dir: s.Dir}).Commit(save, record, data, limit)
			stop()
			if err != nil {
				return err
			}
			if err := s.saveResult(context.WithoutCancel(ctx), b, saved); err != nil {
				return err
			}
			if onRecord != nil {
				code |= onRecord(saved) & 4
			}
			// Keep latest delivery state even when the visible history later rotates.
			if latest, err := (history.Store{Dir: s.Dir}).Read(context.WithoutCancel(ctx)); err == nil {
				for _, r := range latest.Records {
					if r.ID == saved.ID {
						saved = r
						break
					}
				}
			}
			if err := s.saveResult(context.WithoutCancel(ctx), b, saved); err != nil {
				return err
			}

			result.Items = append(result.Items, CheckItem{a, b, saved, code})
			result.Code = MergeCode(result.Code, code)
		}
		if r.All && success && ctx.Err() == nil {
			now := time.Now().UTC()
			return s.update(ctx, func(c *Catalog) error { c.LastBatchAt = &now; return nil })
		}
		return nil
	})
	if e != nil {
		result.Code = MergeCode(result.Code, 2)
	}
	return result, e
}

func Freshness(b SBOM, days int, now time.Time) string {
	if b.GeneratedAt == nil {
		return "unknown"
	}
	if now.Sub(*b.GeneratedAt) > time.Duration(days)*24*time.Hour {
		return "stale"
	}
	return "fresh"
}
func later(dst **time.Time, t time.Time) {
	if !t.IsZero() && (*dst == nil || t.After(**dst)) {
		v := t
		*dst = &v
	}
}
func (s Store) Overview(ctx context.Context) (Overview, error) {
	c, e := s.Read(ctx)
	if e != nil {
		return Overview{}, e
	}
	db, e := (history.Store{Dir: s.Dir}).Read(ctx)
	if e != nil {
		return Overview{}, e
	}
	rules, err := (triage.Store{Dir: s.Dir}).Read(ctx)
	if err != nil {
		return Overview{}, err
	}
	o := Overview{Catalog: c, Summaries: []Summary{}}
	ids := map[string]bool{}
	for _, a := range c.Assets {
		row := Summary{Asset: a, Status: "no_sbom", Freshness: "unknown"}
		fresh := true
		unknown := false
		stale := false
		allChecked := true
		failed := false
		partial := false
		findings := map[string]bool{}
		suppressed := map[string]bool{}
		for _, r := range db.Records {
			if r.AssetID == a.ID {
				later(&row.LastCheckAt, r.CompletedAt)
			}
		}
		for _, b := range c.SBOMs {
			if b.AssetID != a.ID {
				continue
			}
			row.SBOMs++
			for _, r := range db.Records {
				if r.AssetID == "" && r.Scope == b.Scope {
					later(&row.LastCheckAt, r.CompletedAt)
				}
			}
			if !b.Active {
				continue
			}
			row.ActiveSBOMs++
			o.ActiveSBOMs++
			later(&row.LastRegisteredAt, b.RegisteredAt)
			if b.GeneratedAt != nil {
				later(&row.LastGeneratedAt, *b.GeneratedAt)
			}
			switch Freshness(b, c.StaleDays, time.Now()) {
			case "unknown":
				unknown = true
				fresh = false
			case "stale":
				stale = true
				fresh = false
			}
			latest, err := s.latest(b, db)
			if err != nil {
				return Overview{}, err
			}
			if latest == nil {
				allChecked = false
				continue
			}
			later(&row.LastCheckAt, latest.CompletedAt)
			if latest.Status != "completed" || latest.Report == nil {
				failed = true
				continue
			}
			if latest.Partial {
				partial = true
			}
			current := rules.Annotate(a.ID, *latest.Report)
			for _, p := range current.Results {
				if p.Package.SkipReason != "" {
					partial = true
				}
				for _, v := range p.Vulnerabilities {
					if !vulnerability.Actionable(p, v) {
						suppressed[p.Package.Ecosystem+"\x00"+p.Package.QueryName+"\x00"+p.Package.Version+"\x00"+v.ID] = true
						continue
					}
					ids[v.ID] = true
					findings[p.Package.Ecosystem+"\x00"+p.Package.QueryName+"\x00"+p.Package.Version+"\x00"+v.ID] = true
				}
			}
			if len(latest.Report.Results) == 0 {
				partial = true
			}
		}
		if row.ActiveSBOMs > 0 {
			if fresh {
				row.Freshness = "fresh"
			}
			if unknown {
				row.Freshness = "unknown"
			}
			if stale {
				row.Freshness = "stale"
				o.StaleAssets++
			}
			switch {
			case failed:
				row.Status = "failed"
			case !allChecked:
				row.Status = "not_checked"
			case partial:
				row.Status = "partial"
			default:
				row.Status = "completed"
			}
		}
		row.Findings = len(findings)
		row.Suppressed = len(suppressed)
		o.Suppressed += row.Suppressed
		o.Findings += row.Findings
		if row.Findings > 0 {
			o.AffectedAssets++
		}
		o.Summaries = append(o.Summaries, row)
	}
	o.UniqueVulnerabilities = len(ids)
	return o, nil
}
func (s Store) History(ctx context.Context, assetID string) ([]history.Record, error) {
	c, e := s.Read(ctx)
	if e != nil {
		return nil, e
	}
	db, e := (history.Store{Dir: s.Dir}).Read(ctx)
	if e != nil {
		return nil, e
	}
	scopes := map[string]bool{}
	for _, b := range c.SBOMs {
		if b.AssetID == assetID {
			scopes[b.Scope] = true
		}
	}
	rr := []history.Record{}
	for _, r := range db.Records {
		if r.AssetID == assetID || (r.AssetID == "" && scopes[r.Scope]) {
			rr = append(rr, r)
		}
	}
	return rr, nil
}
