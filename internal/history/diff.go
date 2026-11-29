// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package history

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"monatrack/internal/sbom"
	"monatrack/internal/vulnerability"
	pathpkg "path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

func Scope(kind, path string, excluded []string, size int64, inodes int) string {
	absolute, err := filepath.Abs(path)
	if err == nil {
		path = absolute
	}
	dirs := []string{}
	for _, dir := range excluded {
		dir = pathpkg.Clean(strings.ReplaceAll(dir, `\`, "/"))
		if runtime.GOOS == "windows" {
			dir = strings.ToLower(dir)
		}
		dirs = append(dirs, dir)
	}
	dirs = uniq(dirs)
	if runtime.GOOS == "windows" {
		path = strings.ToLower(path)
	}
	sort.Strings(dirs)
	b, _ := json.Marshal([]any{kind, filepath.Clean(path), dirs, size, inodes})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

var pySeparators = regexp.MustCompile(`[-_.]+`)

func packageKey(p sbom.Package) string {
	name := p.QueryName
	switch p.Ecosystem {
	case "PyPI":
		name = pySeparators.ReplaceAllString(strings.ToLower(name), "-")
	case "NuGet":
		name = strings.ToLower(name)
	case "crates.io":
		name = strings.ReplaceAll(strings.ToLower(name), "-", "_")
	}
	return p.Ecosystem + ":" + name
}
func family(c Change) []string { return append([]string{c.ID}, c.Aliases...) }
func overlaps(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}
func uniq(values []string) []string {
	m := map[string]bool{}
	for _, v := range values {
		if v != "" {
			m[v] = true
		}
	}
	r := []string{}
	for v := range m {
		r = append(r, v)
	}
	sort.Strings(r)
	return r
}

// Compare only resolves an observed, successfully matched package. Partial scans,
// unmatched copies and disappearing packages leave prior findings unverified.
func Compare(old []Change, report vulnerability.Report, complete bool, now time.Time) ([]Change, []Change) {
	current := []Change{}
	observed := map[string]bool{}
	blockedNames := map[string]bool{}
	unknownName := false
	for _, row := range report.Results {
		p := row.Package
		if p.SkipReason != "" {
			if p.Name == "" {
				unknownName = true
			} else {
				blockedNames[blockedName(p.Name)] = true
			}
			continue
		}
		key := packageKey(p)
		observed[key] = true
		for _, v := range row.Vulnerabilities {
			c := Change{Package: p.QueryName, Identity: key, Versions: []string{p.Version}, ID: v.ID, Aliases: uniq(v.Aliases)}
			// Merge overlapping aliases, including multiple installed versions.
			for i := 0; i < len(current); {
				if current[i].Identity == key && overlaps(family(current[i]), family(c)) {
					prior := current[i]
					c.Versions = uniq(append(c.Versions, prior.Versions...))
					c.Aliases = uniq(append(append(c.Aliases, prior.Aliases...), prior.ID))
					current = append(current[:i], current[i+1:]...)
					i = 0
				} else {
					i++
				}
			}
			current = append(current, c)
		}
	}
	sort.Slice(current, func(i, j int) bool {
		if current[i].Identity != current[j].Identity {
			return current[i].Identity < current[j].Identity
		}
		return current[i].ID < current[j].ID
	})
	touched := map[int]bool{}
	changes := []Change{}
	baseline := []Change{}
	for _, c := range current {
		c.State = "new"
		c.FirstSeen = now
		for i, prior := range old {
			if prior.Identity == c.Identity && overlaps(family(prior), family(c)) {
				touched[i] = true
				c.State = "known"
				c.Aliases = uniq(append(append(c.Aliases, prior.Aliases...), prior.ID))
				c.RelatedEvents = append(c.RelatedEvents, append([]string{prior.EventID}, prior.RelatedEvents...)...)
				if c.EventID == "" {
					c.EventID = prior.EventID
					c.FirstSeen = prior.FirstSeen
				}
			}
		}
		if c.EventID == "" {
			b, _ := json.Marshal([]any{c.Identity, c.ID, now.UnixNano()})
			sum := sha256.Sum256(b)
			c.EventID = hex.EncodeToString(sum[:])
		}
		c.RelatedEvents = uniq(c.RelatedEvents)
		changes = append(changes, c)
		baseline = append(baseline, c)
	}
	for i, c := range old {
		if touched[i] {
			continue
		}
		bare := c.Package
		if pos := strings.LastIndexAny(bare, "/:"); pos >= 0 {
			bare = bare[pos+1:]
		}
		if complete && observed[c.Identity] && !unknownName && !blockedNames[blockedName(c.Package)] && !blockedNames[blockedName(bare)] {
			c.State = "resolved"
		} else {
			c.State = "unverified"
			baseline = append(baseline, c)
		}
		changes = append(changes, c)
	}
	return changes, baseline
}

// Conservative normalization also catches unmatched copies with case variants.
func blockedName(name string) string {
	return pySeparators.ReplaceAllString(strings.ToLower(name), "-")
}

// PackageIdentity is shared by user handling decisions and diagnosis baselines.
func PackageIdentity(p sbom.Package) string { return packageKey(p) }
