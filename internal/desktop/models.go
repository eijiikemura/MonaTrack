// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import "monatrack/internal/severity"

type Job struct {
	ID          int    `json:"id"`
	Kind        string `json:"kind"`
	Status      string `json:"status"`
	StartedAt   string `json:"startedAt"`
	CompletedAt string `json:"completedAt"`
	ErrorCode   string `json:"errorCode"`
	Done        int    `json:"done"`
	Total       int    `json:"total"`
}
type Issue struct {
	Path   string `json:"path"`
	Plugin string `json:"plugin"`
	Reason string `json:"reason"`
}
type Target struct {
	Path      string `json:"path"`
	Extractor string `json:"extractor"`
	Packages  int    `json:"packages"`
	Unique    int    `json:"unique"`
	Issues    int    `json:"issues"`
	Status    string `json:"status"`
}
type ScanSummary struct {
	Target      string   `json:"target"`
	CompletedAt string   `json:"completedAt"`
	Status      string   `json:"status"`
	Packages    int      `json:"packages"`
	Unique      int      `json:"unique"`
	Excluded    []string `json:"excluded"`
	Targets     []Target `json:"targets"`
	Issues      []Issue  `json:"issues"`
}
type CheckSummary struct {
	AssetID               string `json:"assetId,omitempty"`
	SBOMID                string `json:"sbomId,omitempty"`
	HandlingRevision      string `json:"handlingRevision,omitempty"`
	Suppressed            int    `json:"suppressed,omitempty"`
	HistoryID             string `json:"historyId"`
	NewFindings           int    `json:"newFindings"`
	KnownFindings         int    `json:"knownFindings"`
	ResolvedFindings      int    `json:"resolvedFindings"`
	UnverifiedFindings    int    `json:"unverifiedFindings"`
	Source                string `json:"source"`
	CompletedAt           string `json:"completedAt"`
	Packages              int    `json:"packages"`
	Matched               int    `json:"matched"`
	Unmatched             int    `json:"unmatched"`
	Findings              int    `json:"findings"`
	UniqueVulnerabilities int    `json:"uniqueVulnerabilities"`
}
type Finding struct {
	CVSS       severity.Assessment `json:"cvss"`
	Status     string              `json:"status,omitempty"`
	Reason     string              `json:"reason,omitempty"`
	Suppressed bool                `json:"suppressed,omitempty"`
	ID         string              `json:"id"`
	Summary    string              `json:"summary"`
	Aliases    []string            `json:"aliases"`
}
type PackageResult struct {
	Suppressed int       `json:"suppressed,omitempty"`
	Name       string    `json:"name"`
	Version    string    `json:"version"`
	Ecosystem  string    `json:"ecosystem"`
	SkipReason string    `json:"skipReason"`
	Findings   []Finding `json:"findings"`
}
type CheckReport struct {
	Summary  *CheckSummary   `json:"summary"`
	Packages []PackageResult `json:"packages"`
}
type State struct {
	Job             Job             `json:"job"`
	Scan            *ScanSummary    `json:"scan"`
	Check           *CheckSummary   `json:"check"`
	SettingsProblem string          `json:"settingsProblem"`
	Automation      AutomationState `json:"automation"`
}
type ScanRequest struct {
	System              bool     `json:"system"`
	Target              string   `json:"target"`
	ExcludedDirectories []string `json:"excludedDirectories"`
}

// Empty SBOM means the latest successful scan, not an implicit filesystem scan.
type CheckRequest struct {
	SBOM         string `json:"sbom"`
	AllowNetwork bool   `json:"allowNetwork"`
}
