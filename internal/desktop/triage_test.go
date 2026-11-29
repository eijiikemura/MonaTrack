// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"context"
	"monatrack/internal/osv"
	"monatrack/internal/triage"
	"testing"
)

func TestHandlingUpdatesCurrentReportAndSurvivesRestart(t *testing.T) {
	client := queryFunc(func(context.Context, osv.Query) ([]osv.Vulnerability, error) {
		return []osv.Vulnerability{{ID: "V"}}, nil
	})
	s := newTestService(t, client)
	if e := s.StartCheck(CheckRequest{SBOM: "../../sample.spdx.json", AllowNetwork: true}); e != nil {
		t.Fatal(e)
	}
	if j := awaitJob(t, s); j.Status != "completed" {
		t.Fatal(j)
	}
	request := triage.Request{AssetID: "local", Ecosystem: "npm", Package: "lodash", Version: "4.17.20", VulnerabilityID: "V", Status: "deferred", Reason: "Alternative controls"}
	if _, e := s.SaveFindingStatus(request); e != nil {
		t.Fatal(e)
	}
	r := s.GetReport()
	if r.Summary.Findings != 0 || r.Summary.Suppressed != 1 || r.Summary.HandlingRevision == "" || s.GetState().Check.Findings != 0 {
		t.Fatal(r)
	}
	s.ServiceShutdown()
	restart := New(context.Background(), s.settingsPath, Dialogs{}, client)
	defer restart.ServiceShutdown()
	if r = restart.GetReport(); r.Summary.Findings != 0 || r.Summary.Suppressed != 1 {
		t.Fatal(r)
	}
	request.Status = "open"
	if _, e := restart.SaveFindingStatus(request); e != nil {
		t.Fatal(e)
	}
	if r = restart.GetReport(); r.Summary.Findings != 1 || r.Summary.Suppressed != 0 {
		t.Fatal(r)
	}
}
