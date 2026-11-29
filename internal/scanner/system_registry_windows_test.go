// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"context"
	"errors"
	"github.com/google/osv-scalibr/extractor/standalone"
	"github.com/google/osv-scalibr/extractor/standalone/windows/ospackages"
	"testing"
)

func TestWindowsRegistryCoverage(t *testing.T) {
	path := `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`
	r := &mockReg{keys: map[string]*mockKey{"HKLM/" + path: {names: []string{"ok", "missing-version"}}, "HKLM/" + path + `\ok`: {values: map[string]string{"DisplayName": "Example", "DisplayVersion": "1.2"}}, "HKLM/" + path + `\missing-version`: {values: map[string]string{"DisplayName": "Incomplete"}}, "HKU/": {names: []string{}}}}
	cov := systemCoverage("test", SystemOptions{MaxPackages: 10})
	a := &registryAudit{ctx: context.Background(), source: mockOpener{r}, cov: &cov, maxOps: 100, maxNames: 100}
	inv, e := (&ospackages.Extractor{Opener: a}).Extract(context.Background(), &standalone.ScanInput{})
	if e != nil {
		t.Fatal(e)
	}
	if len(inv.Packages) != 1 || len(cov.Issues) == 0 {
		t.Fatalf("packages=%d issues=%+v", len(inv.Packages), cov.Issues)
	}
	r.denied = `SOFTWARE\Wow6432Node\Microsoft\Windows\CurrentVersion\Uninstall` // unreadable optional root must not erase other packages.
	a.ops = 0
	inv, e = (&ospackages.Extractor{Opener: a}).Extract(context.Background(), &standalone.ScanInput{})
	if e != nil || len(inv.Packages) != 1 {
		t.Fatalf("readable inventory lost: %d %v", len(inv.Packages), e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a.ctx = ctx
	if _, e = a.Open(); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
