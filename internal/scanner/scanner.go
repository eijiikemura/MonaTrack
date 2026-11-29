// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
// Package scanner adapts SCALIBR's offline filesystem runner without importing
// its all-plugin registry, detectors, or network enrichers.
package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	cpb "github.com/google/osv-scalibr/binary/proto/config_go_proto"
	converter "github.com/google/osv-scalibr/converter/spdx"
	"github.com/google/osv-scalibr/extractor/filesystem"
	"github.com/google/osv-scalibr/extractor/filesystem/language/golang/gomod"
	"github.com/google/osv-scalibr/extractor/filesystem/language/javascript/packagelockjson"
	"github.com/google/osv-scalibr/extractor/filesystem/language/python/requirements"
	scalibrfs "github.com/google/osv-scalibr/fs"
	"github.com/google/osv-scalibr/inventory"
	"github.com/google/osv-scalibr/plugin"
	"github.com/google/osv-scalibr/stats"
	common "github.com/spdx/tools-golang/spdx/v2/common"
	spdx "github.com/spdx/tools-golang/spdx/v2/v2_3"
)

const SCALIBRVersion = "v0.5.4"
const DefaultExtractors = "go/gomod,javascript/packagelockjson,python/requirements"
const DefaultMaxFileSize = int64(16 << 20)
const DefaultMaxInodes = 100000

// Options requires an explicitly selected folder. No running-system extraction.
type Options struct {
	Target      string
	Exclude     []string
	Extractors  []string
	MaxFileSize int64
	MaxInodes   int
}
type Issue struct {
	Path   string `json:"path"`
	Plugin string `json:"plugin,omitempty"`
	Reason string `json:"reason"`
}
type Plugin struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
}

// Coverage is embedded in the standard SPDX document comment as JSON.
// Complete only describes the selected extractor scope, never all software.
type Coverage struct {
	Kind                string          `json:"kind,omitempty"`
	MaxPackages         int             `json:"max_packages,omitempty"`
	ExcludedDirectories []string        `json:"excluded_directories"`
	Targets             []TargetSummary `json:"targets"`
	UniquePackages      int             `json:"unique_packages"`
	SchemaVersion       int             `json:"schema_version"`
	ScannerVersion      string          `json:"scalibr_version"`
	Target              string          `json:"target"`
	OS                  string          `json:"os"`
	StartedAt           time.Time       `json:"started_at"`
	CompletedAt         time.Time       `json:"completed_at"`
	Status              string          `json:"status"`
	Plugins             []Plugin        `json:"plugins"`
	Exclusions          []string        `json:"exclusions"`
	Issues              []Issue         `json:"issues"`
	Visited             int             `json:"visited_inodes"`
	ExtractedFiles      int             `json:"extractor_runs"`
	Packages            int             `json:"packages"`
	MaxFileSize         int64           `json:"max_file_size"`
	MaxInodes           int             `json:"max_inodes"`
}
type Result struct {
	Document *spdx.Document
	Coverage Coverage
}

type collector struct {
	stats.NoopCollector
	visited, runs int
	sources       map[sourceKey]*sourceStats
}

func (c *collector) AfterInodeVisited(string) { c.visited++ }

// limitedExtractor makes runner-level size skips visible in the exported scope.
type limitedExtractor struct {
	filesystem.Extractor
	max    int64
	issues *[]Issue
}

func (e limitedExtractor) Extract(ctx context.Context, input *filesystem.ScanInput) (inventory.Inventory, error) {
	copy := *input
	if e.Name() == packagelockjson.Name {
		copy.FS = optionalNPMProbe{input.FS}
	}
	return e.Extractor.Extract(ctx, &copy)
}

func (e limitedExtractor) FileRequired(api filesystem.FileAPI) bool {
	if !e.Extractor.FileRequired(api) {
		return false
	}
	info, err := api.Stat()
	if err != nil {
		*e.issues = append(*e.issues, Issue{api.Path(), e.Name(), "cannot stat selected file"})
		return false
	}
	if info.Size() > e.max {
		*e.issues = append(*e.issues, Issue{api.Path(), e.Name(), "selected file exceeds size limit"})
		return false
	}
	return true
}

func Scan(ctx context.Context, opts Options) (result *Result, err error) {
	defer func() {
		if recover() != nil {
			result = nil
			err = fmt.Errorf("SCALIBR could not process scan input")
		}
	}()
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	if opts.Target == "" {
		return nil, fmt.Errorf("scan target is required")
	}
	if opts.MaxFileSize <= 0 || opts.MaxInodes <= 0 {
		return nil, fmt.Errorf("scan limits must be positive")
	}
	target, err := filepath.Abs(opts.Target)
	if err != nil {
		return nil, err
	}
	target, err = filepath.EvalSymlinks(target)
	if err != nil {
		return nil, fmt.Errorf("resolve target: %w", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("scan target must be a directory")
	}
	policy, err := newExclusionPolicy(target, opts.Exclude)
	if err != nil {
		return nil, err
	}
	cov := Coverage{SchemaVersion: 2, ExcludedDirectories: policy.directories, ScannerVersion: SCALIBRVersion, Target: target, OS: runtime.GOOS, StartedAt: time.Now().UTC(), Status: "complete", MaxFileSize: opts.MaxFileSize, MaxInodes: opts.MaxInodes,
		Issues: []Issue{}, Plugins: []Plugin{}, Exclusions: []string{"directories named .git or node_modules", "symlinks and non-regular files", "formats outside selected extractors", "host registry and system package databases"}}
	exts, err := extractors(opts.Extractors)
	if err != nil {
		return nil, err
	}
	capabs := &plugin.Capabilities{OS: hostOS(), Network: plugin.NetworkOffline, DirectFS: true, RunningSystem: false}
	for i, e := range exts {
		if err := plugin.ValidateRequirements(e, capabs); err != nil {
			return nil, err
		}
		cov.Plugins = append(cov.Plugins, Plugin{e.Name(), e.Version()})
		exts[i] = limitedExtractor{e, opts.MaxFileSize, &cov.Issues}
	}
	fs := scalibrfs.DirFS(target)
	if closer, ok := fs.(io.Closer); ok {
		defer closer.Close()
	}
	guarded := &guardedFS{FS: fs, ctx: ctx, target: target, maxSize: opts.MaxFileSize, maxOpens: opts.MaxInodes, issues: &cov.Issues, policy: policy}
	defer guarded.closeFiles()
	metrics := &collector{}
	inv, statuses, err := filesystem.Run(ctx, &filesystem.Config{Extractors: exts, ScanRoots: []*scalibrfs.ScanRoot{{Path: target, FS: guarded}}, Stats: metrics,
		ReadSymlinks: false, ErrorOnFSErrors: true, MaxInodes: opts.MaxInodes, SkipDirRegex: policy.skip})
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("scan stopped before completing filesystem traversal: %w", err)
	}
	for _, s := range statuses {
		if s == nil || s.Status == nil {
			return nil, fmt.Errorf("SCALIBR returned no plugin status")
		}
		if s.Status.Status != plugin.ScanStatusSucceeded {
			// Raw parser messages may contain source text/secrets, so retain paths and
			// structured failure state, but never persist those messages.
			if len(s.Status.FileErrors) == 0 {
				cov.Issues = append(cov.Issues, Issue{Plugin: s.Name, Reason: "extractor did not complete successfully"})
			}
			for _, e := range s.Status.FileErrors {
				if e != nil {
					cov.Issues = append(cov.Issues, Issue{e.FilePath, s.Name, "extractor failed to parse or read file"})
				}
			}
		}
	}
	if len(statuses) != len(exts) {
		return nil, fmt.Errorf("SCALIBR plugin status count mismatch")
	}
	cov.Visited = metrics.visited
	cov.ExtractedFiles = metrics.runs
	cov.Packages = len(inv.Packages)
	for _, p := range inv.Packages {
		if p != nil {
			// Source URLs are optional provenance. Never export embedded login
			// credentials or query tokens from lockfile repository URLs.
			if p.SourceCode != nil && p.SourceCode.Repo != "" {
				u, parseErr := url.Parse(p.SourceCode.Repo)
				if parseErr != nil || u.Host == "" {
					p.SourceCode.Repo = ""
				} else {
					u.User = nil
					u.RawQuery = ""
					u.Fragment = ""
					p.SourceCode.Repo = u.String()
				}
			}
			if m, ok := p.Metadata.(*requirements.Metadata); ok && (m.VersionComparator != "==" || strings.Contains(p.Version, "*")) {
				p.Version = ""
				file := ""
				if p.Location.Descriptor != nil && p.Location.Descriptor.File != nil {
					file = p.Location.Descriptor.File.Path
				}
				cov.Issues = append(cov.Issues, Issue{file, requirements.Name, "requirement does not specify an exact pinned version"})
			}
		}
		if p == nil || p.PURL() == nil || p.PURL().Name == "" {
			return nil, fmt.Errorf("extracted package cannot be represented in SPDX")
		}
		if _, err := p.GetIDOrGenerate(); err != nil {
			return nil, fmt.Errorf("cannot generate package identifier")
		}
	}
	// Stable package order; SCALIBR uses maps internally. SPDX UUIDs remain unique.
	sort.SliceStable(inv.Packages, func(i, j int) bool { return inv.Packages[i].PURL().String() < inv.Packages[j].PURL().String() })
	doc := converter.ToSPDX23(inv, converter.Config{DocumentName: "MonaTrack folder scan", Creators: []common.Creator{{CreatorType: "Tool", Creator: "MonaTrack"}}})
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	cov.Targets, cov.UniquePackages = summarize(metrics, cov.Issues)
	cov.CompletedAt = time.Now().UTC()
	if len(cov.Issues) > 0 {
		cov.Status = "partial"
	}
	metadata, err := json.Marshal(struct {
		Scan Coverage `json:"monatrack_scan"`
	}{cov})
	if err != nil {
		return nil, err
	}
	doc.DocumentComment = string(metadata)
	return &Result{doc, cov}, nil
}

func extractors(names []string) ([]filesystem.Extractor, error) {
	if len(names) == 0 {
		return nil, fmt.Errorf("at least one extractor must be selected")
	}
	factories := map[string]func(*cpb.PluginConfig) (filesystem.Extractor, error){gomod.Name: gomod.New, packagelockjson.Name: packagelockjson.New, requirements.Name: requirements.New}
	seen := map[string]bool{}
	var result []filesystem.Extractor
	for _, name := range names {
		name = strings.TrimSpace(name)
		factory, ok := factories[name]
		if !ok {
			return nil, fmt.Errorf("unsupported folder extractor %q (supported: %s)", name, DefaultExtractors)
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		// Leave per-plugin size limits unset: limitedExtractor records oversized files.
		e, err := factory(&cpb.PluginConfig{})
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}
