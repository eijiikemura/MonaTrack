// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"monatrack/internal/history"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/vulnerability"
	"testing"
)

func TestReportViewDerivesCVSSFromStoredRawAssessment(t *testing.T) {
	raw := osv.Vulnerability{ID: "CVE-fixture", Severity: []osv.Severity{{Type: "CVSS_V3", Score: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H", Source: "NVD"}}}
	report := vulnerability.Report{Results: []vulnerability.Result{{Package: sbom.Package{Name: "demo", QueryName: "demo", Version: "1", Ecosystem: "npm"}, Vulnerabilities: []osv.Vulnerability{raw, {ID: "CVE-no-score"}}}}}
	view := reportView(report, history.Record{})
	findings := view.Packages[0].Findings
	if findings[0].CVSS.Score == nil || *findings[0].CVSS.Score != 9.8 || findings[0].CVSS.Source != "NVD" || findings[1].CVSS.Score != nil {
		t.Fatal(findings)
	}
}
