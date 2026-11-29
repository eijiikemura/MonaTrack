// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"context"
	"encoding/json"
	"errors"

	"runtime"
	"sort"
	"time"

	converter "github.com/google/osv-scalibr/converter/spdx"
	"github.com/google/osv-scalibr/extractor"
	"github.com/google/osv-scalibr/inventory"
	common "github.com/spdx/tools-golang/spdx/v2/common"
)

const DefaultMaxSystemPackages = 4000
const MaxSystemInput = int64(32 << 20)

type SystemOptions struct{ MaxPackages int }
type SystemCapabilities struct {
	OS           string   `json:"os"`
	Architecture string   `json:"architecture"`
	Supported    bool     `json:"supported"`
	Collectors   []string `json:"collectors"`
	Limitations  []string `json:"limitations"`
}

func SystemSupport() SystemCapabilities {
	c := SystemCapabilities{OS: runtime.GOOS, Architecture: runtime.GOARCH, Collectors: []string{}, Limitations: []string{"Registered/package-manager inventory only; embedded libraries and unmanaged applications may be absent.", "Collection does not imply OSV matching or safety.", "Uses current user permissions; unavailable inventory is reported."}}
	switch runtime.GOOS {
	case "windows":
		c.Supported = true
		c.Collectors = []string{"windows/ospackages"}
		c.Limitations = append(c.Limitations, "Windows support is experimental. Unloaded user hives, Store/MSIX inventory and Windows updates are not collected.")
	case "linux":
		c.Supported = true
		c.Collectors = []string{"os/dpkg", "os/apk", "os/rpm (native read-only query)"}
	default:
		c.Limitations = append(c.Limitations, "System inventory is supported on Windows/Linux only.")
	}
	return c
}
func ScanSystem(ctx context.Context, o SystemOptions) (*Result, error) {
	if o.MaxPackages == 0 {
		o.MaxPackages = DefaultMaxSystemPackages
	}
	if o.MaxPackages < 1 || o.MaxPackages > 4999 {
		return nil, errors.New("system_package_limit_invalid")
	}
	if !SystemSupport().Supported {
		return nil, errors.New("system_scan_unsupported")
	}
	return scanSystemNative(ctx, o)
}
func systemCoverage(target string, o SystemOptions) Coverage {
	return Coverage{Kind: "system", SchemaVersion: 3, Target: target, OS: runtime.GOOS, StartedAt: time.Now().UTC(), Status: "complete", ScannerVersion: SCALIBRVersion, MaxPackages: o.MaxPackages, MaxFileSize: MaxSystemInput, Plugins: []Plugin{}, Targets: []TargetSummary{}, Issues: []Issue{}, Exclusions: SystemSupport().Limitations, ExcludedDirectories: []string{}}
}
func systemDocument(ctx context.Context, cov Coverage, packages []*extractor.Package, o SystemOptions) (*Result, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if len(packages) > o.MaxPackages {
		packages = packages[:o.MaxPackages]
		cov.Issues = append(cov.Issues, Issue{Path: cov.Target, Reason: "package limit exceeded; inventory is partial"})
	}
	unique := map[string]*extractor.Package{}
	for _, p := range packages {
		if p == nil || p.Name == "" {
			continue
		}
		if p.PURL() == nil {
			return nil, errors.New("system_package_invalid")
		}
		key := p.PURL().String()
		if _, ok := unique[key]; !ok {
			unique[key] = p
		}
	}
	pp := []*extractor.Package{}
	for _, p := range unique {
		if _, e := p.GetIDOrGenerate(); e != nil {
			return nil, errors.New("system_package_invalid")
		}
		pp = append(pp, p)
	}
	sort.Slice(pp, func(i, j int) bool { return pp[i].PURL().String() < pp[j].PURL().String() })
	doc := converter.ToSPDX23(inventory.Inventory{Packages: pp}, converter.Config{DocumentName: "MonaTrack system inventory", Creators: []common.Creator{{CreatorType: "Tool", Creator: "MonaTrack"}}})
	cov.Packages = len(packages)
	cov.UniquePackages = len(pp)
	cov.CompletedAt = time.Now().UTC()
	if len(cov.Issues) > 0 || len(pp) == 0 {
		cov.Status = "partial"
		if len(pp) == 0 {
			cov.Issues = append(cov.Issues, Issue{Path: cov.Target, Reason: "no installed packages could be collected"})
		}
	}
	b, e := json.Marshal(struct {
		Scan Coverage `json:"monatrack_scan"`
	}{cov})
	if e != nil {
		return nil, e
	}
	doc.DocumentComment = string(b)
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	return &Result{doc, cov}, nil
}
