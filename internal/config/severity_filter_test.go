// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNotificationSeverityConfig(t *testing.T) {
	for _, tc := range []struct {
		name, body   string
		invalid      bool
		slack, email int
		unknown      bool
	}{
		{"legacy.yaml", "schema_version: 1", false, 4, 4, false},
		{"critical.yaml", "notifications:\n  slack:\n    severity:\n      levels: [critical]\n  email:\n    severity:\n      levels: []\n      include_unknown: true", false, 1, 0, true},
		{"filters.json", `{"notifications":{"slack":{"severity":{"levels":["critical"]}},"email":{"severity":{"levels":[],"includeUnknown":true}}}}`, false, 1, 0, true},
		{"null.json", `{"notifications":{"slack":{"severity":{"levels":null}}}}`, false, 0, 4, false},
		{"bad.yaml", "notifications:\n  email:\n    severity:\n      levels: [unknown]", true, 0, 0, false},
		{"duplicate.json", `{"notifications":{"slack":{"severity":{"levels":["critical","critical"]}}}}`, true, 0, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), tc.name)
			if e := os.WriteFile(p, []byte(tc.body), 0600); e != nil {
				t.Fatal(e)
			}
			c, e := Load(p)
			if tc.invalid {
				if e == nil {
					t.Fatal("invalid accepted")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if len(c.Notifications.Slack.Severity.Levels) != tc.slack || len(c.Notifications.Email.Severity.Levels) != tc.email || c.Notifications.Email.Severity.IncludeUnknown != tc.unknown {
				t.Fatal(c.Notifications)
			}
		})
	}
}
