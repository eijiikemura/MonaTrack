// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
// Package severity derives CVSS base scores without external network access.
package severity

import (
	"fmt"
	"math"
	"strings"

	cvss20 "github.com/pandatix/go-cvss/20"
	cvss30 "github.com/pandatix/go-cvss/30"
	cvss31 "github.com/pandatix/go-cvss/31"
	cvss40 "github.com/pandatix/go-cvss/40"
	"monatrack/internal/osv"
)

type Metric struct {
	Type    string   `json:"type,omitempty"`
	Version string   `json:"version"`
	Score   *float64 `json:"score"`
	Level   string   `json:"level"`
	Vector  string   `json:"vector"`
	Source  string   `json:"source"`
	Reason  string   `json:"reason,omitempty"`
}

type Assessment struct {
	Score   *float64 `json:"score"`
	Level   string   `json:"level"`
	Version string   `json:"version"`
	Vector  string   `json:"vector"`
	Source  string   `json:"source"`
	Metrics []Metric `json:"metrics"`
}

// Level deliberately keeps missing/invalid data distinct from a real zero.
func Level(score float64) string {
	switch {
	case math.IsNaN(score) || math.IsInf(score, 0) || score < 0 || score > 10:
		return "unknown"
	case score >= 9:
		return "critical"
	case score >= 7:
		return "high"
	case score >= 4:
		return "medium"
	case score > 0:
		return "low"
	default:
		return "none"
	}
}

// Evaluate uses package-specific severities only for the queried package.
// Newer CVSS versions take precedence; within the same version use the maximum.
func Evaluate(v osv.Vulnerability, pkg osv.Package) Assessment {
	items := v.Severity
	var specific []osv.Severity
	for _, a := range v.Affected {
		if a.Package.Name == pkg.Name && a.Package.Ecosystem == pkg.Ecosystem {
			specific = append(specific, a.Severity...)
		}
	}
	if len(specific) > 0 {
		items = specific
	}
	result := Assessment{Level: "unknown", Metrics: []Metric{}}
	for _, item := range items {
		source := item.Source
		if source == "" {
			source = v.ID
		}
		m := Metric{Type: item.Type, Vector: item.Score, Source: source, Level: "unknown", Reason: "invalid_vector"}
		// Bound untrusted input and display payloads before passing them to a parser.
		if len(item.Score) > 2048 {
			m.Vector = ""
			m.Reason = "vector_too_long"
		} else {
			version, score, ok := baseScore(item.Type, item.Score)
			m.Version = version
			if item.Type != "CVSS_V2" && item.Type != "CVSS_V3" && item.Type != "CVSS_V4" {
				m.Reason = "unsupported_type"
			}
			if ok && Level(score) != "unknown" {
				m.Score, m.Level, m.Reason = &score, Level(score), ""
			}
		}
		result.Metrics = append(result.Metrics, m)
		if m.Score != nil && (result.Score == nil || m.Version > result.Version || m.Version == result.Version && *m.Score > *result.Score) {
			result.Score, result.Level, result.Version, result.Vector, result.Source = m.Score, m.Level, m.Version, m.Vector, m.Source
		}
	}
	return result
}

func baseScore(kind, vector string) (string, float64, bool) {
	switch {
	case kind == "CVSS_V2":
		v, err := cvss20.ParseVector(vector)
		if err != nil {
			return "2.0", 0, false
		}
		return "2.0", v.BaseScore(), true
	case kind == "CVSS_V3" && strings.HasPrefix(vector, "CVSS:3.0/"):
		v, err := cvss30.ParseVector(vector)
		if err != nil {
			return "3.0", 0, false
		}
		return "3.0", v.BaseScore(), true
	case kind == "CVSS_V3" && strings.HasPrefix(vector, "CVSS:3.1/"):
		v, err := cvss31.ParseVector(vector)
		if err != nil {
			return "3.1", 0, false
		}
		return "3.1", v.BaseScore(), true
	case kind == "CVSS_V4" && strings.HasPrefix(vector, "CVSS:4.0/"):
		if _, err := cvss40.ParseVector(vector); err != nil {
			return "4.0", 0, false
		}
		base := []string{"CVSS:4.0"}
		for _, part := range strings.Split(vector, "/")[1:] {
			key, _, _ := strings.Cut(part, ":")
			switch key {
			case "AV", "AC", "AT", "PR", "UI", "VC", "VI", "VA", "SC", "SI", "SA":
				base = append(base, part)
			}
		}
		v, err := cvss40.ParseVector(strings.Join(base, "/"))
		if err != nil {
			return "4.0", 0, false
		}
		return "4.0", v.Score(), true
	default:
		return "", 0, false
	}
}

// Text is suitable for plain-text CLI and notification output; no raw untrusted vector.
func Text(a Assessment) string {
	if a.Score == nil {
		return "CVSS: unavailable"
	}
	label := map[string]string{"critical": "Critical", "high": "High", "medium": "Medium", "low": "Low", "none": "None"}[a.Level]
	return fmt.Sprintf("CVSS %s base %.1f (%s)", a.Version, *a.Score, label)
}
