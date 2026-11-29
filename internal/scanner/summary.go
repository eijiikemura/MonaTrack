// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"path/filepath"
	"sort"

	"github.com/google/osv-scalibr/extractor"
	"github.com/google/osv-scalibr/stats"
)

// TargetSummary describes one input file/extractor, including failed or skipped
// inputs. Counts refer to extracted inventory, not vulnerability findings.
type TargetSummary struct {
	Path           string `json:"path"`
	Extractor      string `json:"extractor,omitempty"`
	Runs           int    `json:"extractor_runs"`
	Packages       int    `json:"packages"`
	UniquePackages int    `json:"unique_packages"`
	Issues         int    `json:"issues"`
	Status         string `json:"status"`
}
type sourceKey struct{ path, extractor string }
type sourceStats struct {
	runs     int
	packages []*extractor.Package
}

func (c *collector) AfterExtractorRun(name string, s *stats.AfterExtractorStats) {
	c.runs++
	key := sourceKey{filepath.ToSlash(s.Path), name}
	if c.sources == nil {
		c.sources = map[sourceKey]*sourceStats{}
	}
	group := c.sources[key]
	if group == nil {
		group = &sourceStats{}
		c.sources[key] = group
	}
	group.runs++
	if s.Inventory != nil {
		group.packages = append(group.packages, s.Inventory.Packages...)
	}
}
func summarize(c *collector, issues []Issue) ([]TargetSummary, int) {
	groups := map[sourceKey]*TargetSummary{}
	all := map[string]bool{}
	for key, s := range c.sources {
		unique := map[string]bool{}
		for _, p := range s.packages {
			if p != nil && p.PURL() != nil {
				identity := p.PURL().String()
				unique[identity] = true
				all[identity] = true
			}
		}
		groups[key] = &TargetSummary{Path: key.path, Extractor: key.extractor, Runs: s.runs, Packages: len(s.packages), UniquePackages: len(unique), Status: "complete"}
	}
	for _, issue := range issues {
		key := sourceKey{filepath.ToSlash(issue.Path), issue.Plugin}
		// File-access guards may report an issue without knowing the active plugin.
		// Attach it to the input group if that path has one unambiguous extractor.
		if key.extractor == "" {
			var candidates []sourceKey
			for k := range groups {
				if k.path == key.path && k.extractor != "" {
					candidates = append(candidates, k)
				}
			}
			if len(candidates) == 1 {
				key = candidates[0]
			}
		}
		group := groups[key]
		if group == nil {
			group = &TargetSummary{Path: key.path, Extractor: key.extractor}
			groups[key] = group
		}
		group.Issues++
		group.Status = "partial"
	}
	result := make([]TargetSummary, 0, len(groups))
	for _, g := range groups {
		result = append(result, *g)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Path != result[j].Path {
			return result[i].Path < result[j].Path
		}
		return result[i].Extractor < result[j].Extractor
	})
	return result, len(all)
}
