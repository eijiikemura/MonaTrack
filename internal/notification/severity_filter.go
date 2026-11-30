// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"errors"
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/severity"
	"slices"
)

type SeverityFilter struct {
	// A nil slice means default; an explicitly empty slice disables scored findings.
	Levels         []string `json:"levels" yaml:"levels"`
	IncludeUnknown bool     `json:"includeUnknown" yaml:"include_unknown"`
}
type ChannelFilters struct {
	Slack SeverityFilter `json:"slack"`
	Email SeverityFilter `json:"email"`
}

func DefaultSeverityFilter() SeverityFilter {
	return SeverityFilter{Levels: []string{"critical", "high", "medium", "low"}}
}
func DefaultChannelFilters() ChannelFilters {
	return ChannelFilters{Slack: DefaultSeverityFilter(), Email: DefaultSeverityFilter()}
}
func (f SeverityFilter) Clone() SeverityFilter {
	if f.Levels == nil {
		f.Levels = DefaultSeverityFilter().Levels
	} else {
		f.Levels = append([]string{}, f.Levels...)
	}
	return f
}
func (f ChannelFilters) Clone() ChannelFilters {
	return ChannelFilters{Slack: f.Slack.Clone(), Email: f.Email.Clone()}
}
func (f SeverityFilter) Validate() error {
	seen := map[string]bool{}
	for _, level := range f.Levels {
		if !slices.Contains([]string{"critical", "high", "medium", "low", "none"}, level) || seen[level] {
			return errors.New("notification_filter_invalid")
		}
		seen[level] = true
	}
	return nil
}
func (f ChannelFilters) Validate() error {
	if err := f.Slack.Validate(); err != nil {
		return err
	}
	return f.Email.Validate()
}
func (f SeverityFilter) Allows(a severity.Assessment) bool {
	if a.Score == nil {
		return f.IncludeUnknown
	}
	level := severity.Level(*a.Score)
	if level == "unknown" {
		return f.IncludeUnknown
	}
	levels := f.Levels
	if levels == nil {
		levels = DefaultSeverityFilter().Levels
	}
	return slices.Contains(levels, level)
}

type assessmentLookup func(history.Change) severity.Assessment

// Build one index rather than scanning the whole report for each notification.
func newAssessmentLookup(r history.Record) assessmentLookup {
	type key struct{ identity, id string }
	index := map[key]map[string]severity.Assessment{}
	if r.Report != nil {
		for _, row := range r.Report.Results {
			identity := history.PackageIdentity(row.Package)
			for _, v := range row.Vulnerabilities {
				k := key{identity, v.ID}
				if index[k] == nil {
					index[k] = map[string]severity.Assessment{}
				}
				a := severity.Evaluate(v, osv.Package{Name: row.Package.QueryName, Ecosystem: row.Package.Ecosystem})
				if old, ok := index[k][row.Package.Version]; !ok || betterAssessment(a, old) {
					index[k][row.Package.Version] = a
				}
			}
		}
	}
	return func(c history.Change) severity.Assessment {
		best := severity.Assessment{Level: "unknown", Metrics: []severity.Metric{}}
		// History merges aliases and installed versions. Assess every member of
		// that same finding family rather than depending on record order.
		for _, id := range append([]string{c.ID}, c.Aliases...) {
			versions := index[key{c.Identity, id}]
			keys := c.Versions
			if len(keys) == 0 {
				keys = []string{}
				for v := range versions {
					keys = append(keys, v)
				}
				slices.Sort(keys)
			}
			for _, v := range keys {
				a, ok := versions[v]
				if ok && betterAssessment(a, best) {
					best = a
				}
			}
		}
		return best
	}
}
func betterAssessment(a, b severity.Assessment) bool {
	return a.Score != nil && (b.Score == nil || a.Version > b.Version || a.Version == b.Version && *a.Score > *b.Score)
}
func (m Manager) filterCandidates(get assessmentLookup, cc []history.Change, channel string) ([]history.Change, error) {
	var filter SeverityFilter
	switch channel {
	case "slack":
		filter = m.Filters.Slack
	case "email":
		filter = m.Filters.Email
	default:
		return cc, nil
	}
	if err := filter.Validate(); err != nil {
		return nil, err
	}
	out := []history.Change{}
	for _, c := range cc {
		if c.Identity == "" && c.ID == "" || filter.Allows(get(c)) {
			out = append(out, c)
		}
	}
	return out, nil
}
