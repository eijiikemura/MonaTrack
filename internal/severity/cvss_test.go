// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package severity

import (
	"encoding/json"
	"math"
	"monatrack/internal/osv"
	"strings"
	"testing"
)

const critical31 = "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"
const critical40 = "CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:H/VI:H/VA:H/SC:H/SI:H/SA:H"

func TestKnownBaseScores(t *testing.T) {
	tests := []struct {
		kind, vector string
		score        float64
		version      string
	}{
		{"CVSS_V2", "AV:N/AC:L/Au:N/C:C/I:C/A:C", 10, "2.0"},
		{"CVSS_V3", strings.Replace(critical31, "3.1", "3.0", 1), 9.8, "3.0"},
		{"CVSS_V3", critical31, 9.8, "3.1"},
		{"CVSS_V3", "CVSS:3.1/AV:N/AC:L/PR:L/UI:R/S:C/C:L/I:L/A:N", 5.4, "3.1"},
		{"CVSS_V3", "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:N", 0, "3.1"},
		{"CVSS_V4", critical40, 10, "4.0"},
		{"CVSS_V4", critical40 + "/E:U/MVC:N/MVI:N/MVA:N/MSC:N/MSI:N/MSA:N", 10, "4.0"},
		{"CVSS_V4", "CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:N/VI:N/VA:N/SC:N/SI:N/SA:N", 0, "4.0"},
	}
	for _, tt := range tests {
		t.Run(tt.kind+tt.vector, func(t *testing.T) {
			a := Evaluate(osv.Vulnerability{ID: "CVE-test", Severity: []osv.Severity{{Type: tt.kind, Score: tt.vector}}}, osv.Package{})
			if a.Score == nil || *a.Score != tt.score || a.Version != tt.version || a.Vector != tt.vector || a.Source != "CVE-test" {
				t.Fatalf("unexpected assessment %+v", a)
			}
		})
	}
}
func TestSeverityBoundaries(t *testing.T) {
	for _, tt := range []struct {
		score float64
		level string
	}{{0, "none"}, {0.1, "low"}, {3.9, "low"}, {4, "medium"}, {6.9, "medium"}, {7, "high"}, {8.9, "high"}, {9, "critical"}, {10, "critical"}, {-1, "unknown"}, {10.1, "unknown"}, {math.NaN(), "unknown"}, {math.Inf(1), "unknown"}} {
		if got := Level(tt.score); got != tt.level {
			t.Fatalf("%v: %s", tt.score, got)
		}
	}
}
func TestUnknownDoesNotBecomeZero(t *testing.T) {
	for _, items := range [][]osv.Severity{nil, {{Type: "Ubuntu", Score: "high"}}, {{Type: "CVSS_V3", Score: "9.8"}}, {{Type: "CVSS_V3", Score: "CVSS:3.1/"}}, {{Type: "CVSS_V4", Score: critical31}}, {{Type: "UNKNOWN", Score: critical31}}, {{Type: "CVSS_V3", Score: strings.Repeat("a", 3000)}}} {
		a := Evaluate(osv.Vulnerability{Severity: items}, osv.Package{})
		if a.Score != nil || a.Level != "unknown" {
			t.Fatalf("bad assessment %+v", a)
		}
		b, err := json.Marshal(a)
		if err != nil || !strings.Contains(string(b), `"score":null`) {
			t.Fatal(string(b), err)
		}
	}
	a := Evaluate(osv.Vulnerability{Severity: []osv.Severity{{Type: "CVSS_V3", Score: critical31}, {Type: "CVSS_V3", Score: "invalid"}}}, osv.Package{})
	if a.Score == nil || *a.Score != 9.8 || len(a.Metrics) != 2 || a.Metrics[1].Reason == "" {
		t.Fatal(a)
	}
}
func TestPackageScopeSourcesAndVersionSelection(t *testing.T) {
	pkg := osv.Package{Name: "demo", Ecosystem: "npm"}
	v := osv.Vulnerability{ID: "GHSA-example", Severity: []osv.Severity{{Type: "CVSS_V3", Score: critical31, Source: "NVD"}}, Affected: []osv.Affected{
		{Package: osv.Package{Name: "different", Ecosystem: "npm"}, Severity: []osv.Severity{{Type: "CVSS_V4", Score: critical40}}},
		{Package: osv.Package{Name: "demo", Ecosystem: "PyPI"}, Severity: []osv.Severity{{Type: "CVSS_V4", Score: critical40}}},
	}}
	if a := Evaluate(v, pkg); a.Version != "3.1" || a.Source != "NVD" {
		t.Fatal(a)
	}
	v.Affected = append(v.Affected, osv.Affected{Package: pkg, Severity: []osv.Severity{{Type: "CVSS_V3", Score: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:N", Source: "CNA"}}})
	a := Evaluate(v, pkg)
	if a.Score == nil || *a.Score != 0 || a.Source != "CNA" {
		t.Fatal(a)
	}
	v.Severity = []osv.Severity{{Type: "CVSS_V3", Score: critical31, Source: "NVD"}, {Type: "CVSS_V4", Score: "CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:N/VI:N/VA:N/SC:N/SI:N/SA:N", Source: "CNA"}}
	v.Affected = nil
	a = Evaluate(v, pkg)
	if a.Score == nil || *a.Score != 0 || a.Version != "4.0" || len(a.Metrics) != 2 {
		t.Fatal(a)
	}
	v.Severity = append(v.Severity, osv.Severity{Type: "CVSS_V4", Score: critical40, Source: "SELF"})
	a = Evaluate(v, pkg)
	if a.Score == nil || *a.Score != 10 || a.Source != "SELF" {
		t.Fatal(a)
	}
}
func FuzzEvaluate(f *testing.F) {
	for _, s := range []string{"", critical31, critical40, "CVSS:3.1/AV:", "AV:N/AC:L/Au:N/C:C/I:C/A:C"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, kind := range []string{"CVSS_V2", "CVSS_V3", "CVSS_V4"} {
			a := Evaluate(osv.Vulnerability{Severity: []osv.Severity{{Type: kind, Score: s}}}, osv.Package{})
			if a.Score != nil && Level(*a.Score) == "unknown" {
				t.Fatal(a)
			}
		}
	})
}
