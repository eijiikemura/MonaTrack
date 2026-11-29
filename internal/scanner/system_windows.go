// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"context"
	"errors"
	"github.com/google/osv-scalibr/common/windows/registry"
	"github.com/google/osv-scalibr/extractor/standalone"
	"github.com/google/osv-scalibr/extractor/standalone/windows/ospackages"
	"golang.org/x/sys/windows"
)

func scanSystemNative(ctx context.Context, o SystemOptions) (*Result, error) {
	cov := systemCoverage("this-pc", o)
	a := &registryAudit{ctx: ctx, source: registry.NewLiveOpener(), cov: &cov, maxOps: o.MaxPackages * 16, maxNames: o.MaxPackages * 2, missing: func(e error) bool {
		return errors.Is(e, windows.ERROR_FILE_NOT_FOUND) || errors.Is(e, windows.ERROR_PATH_NOT_FOUND)
	}}
	ex := &ospackages.Extractor{Opener: a}
	inv, e := ex.Extract(ctx, &standalone.ScanInput{})
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if e != nil {
		cov.Issues = append(cov.Issues, Issue{Path: "registry", Plugin: ospackages.Name, Reason: "Windows registered software collection did not complete"})
	}
	for _, p := range inv.Packages {
		p.Plugins = []string{ospackages.Name}
	}
	cov.Plugins = []Plugin{{Name: ospackages.Name, Version: ex.Version()}}
	cov.ExtractedFiles = 1
	status := "complete"
	if e != nil || len(cov.Issues) > 0 {
		status = "partial"
	}
	cov.Targets = []TargetSummary{{Path: "HKLM x64/x86 and readable loaded HKU Uninstall keys", Extractor: ospackages.Name, Runs: 1, Packages: len(inv.Packages), UniquePackages: len(inv.Packages), Issues: len(cov.Issues), Status: status}}
	return systemDocument(ctx, cov, inv.Packages, o)
}
