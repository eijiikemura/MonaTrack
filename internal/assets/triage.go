// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package assets

import (
	"context"
	"errors"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/triage"
)

func (s Store) SetFindingStatus(ctx context.Context, r triage.Request) (triage.Decision, error) {
	var saved triage.Decision
	e := s.exclusive(ctx, func() error {
		c, e := s.Read(ctx)
		if e != nil {
			return e
		}
		found := false
		for _, a := range c.Assets {
			if a.ID == r.AssetID {
				found = true
			}
		}
		if !found {
			return errors.New("asset_not_found")
		}
		rules, e := (triage.Store{Dir: s.Dir}).Read(ctx)
		if e != nil {
			return e
		}
		packageInfo := sbom.Package{Ecosystem: r.Ecosystem, QueryName: r.Package, Version: r.Version}
		existing := rules.Lookup(r.AssetID, packageInfo, osv.Vulnerability{ID: r.VulnerabilityID})
		aliases := []string{}
		found = existing.Key != ""
		if found {
			aliases = existing.Aliases
		}
		rr, e := s.Results(ctx, r.AssetID)
		if e != nil {
			return e
		}
		historical, e := s.History(ctx, r.AssetID)
		if e != nil {
			return e
		}
		rr = append(rr, historical...)
		for _, record := range rr {
			if record.Report == nil {
				continue
			}
			for _, p := range record.Report.Results {
				if history.PackageIdentity(p.Package) != history.PackageIdentity(packageInfo) || p.Package.Version != r.Version {
					continue
				}
				for _, v := range p.Vulnerabilities {
					if v.ID == r.VulnerabilityID {
						found = true
						aliases = append(aliases, v.Aliases...)
					}
				}
			}
		}
		if !found {
			return errors.New("finding_not_found")
		}
		saved, e = (triage.Store{Dir: s.Dir}).Set(ctx, r, aliases)
		return e
	})
	return saved, e
}
