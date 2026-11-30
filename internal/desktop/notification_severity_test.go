// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNotificationSeveritySettingsPersistenceAndLegacy(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	legacy := DefaultSettings()
	raw, _ := json.Marshal(legacy)
	var obj map[string]any
	json.Unmarshal(raw, &obj)
	delete(obj, "notificationSeverity")
	raw, _ = json.Marshal(obj)
	if e := os.WriteFile(p, raw, 0600); e != nil {
		t.Fatal(e)
	}
	s, e := loadSettings(p)
	if e != nil || len(s.NotificationSeverity.Slack.Levels) != 4 || s.NotificationSeverity.Email.IncludeUnknown {
		t.Fatal(s, e)
	}
	s.NotificationSeverity.Slack.Levels = []string{"critical"}
	s.NotificationSeverity.Email.Levels = []string{}
	s.NotificationSeverity.Email.IncludeUnknown = true
	if e = saveSettings(context.Background(), p, s); e != nil {
		t.Fatal(e)
	}
	read, e := loadSettings(p)
	if e != nil || len(read.NotificationSeverity.Slack.Levels) != 1 || read.NotificationSeverity.Email.Levels == nil || len(read.NotificationSeverity.Email.Levels) != 0 || !read.NotificationSeverity.Email.IncludeUnknown {
		t.Fatal(read, e)
	}
	copy := cloneSettings(read)
	copy.NotificationSeverity.Slack.Levels[0] = "low"
	if read.NotificationSeverity.Slack.Levels[0] != "critical" {
		t.Fatal("mutable returned settings")
	}
	read.NotificationSeverity.Slack.Levels = []string{"unknown"}
	if saveSettings(context.Background(), p, read) == nil {
		t.Fatal("invalid saved")
	}
	read, e = loadSettings(p)
	if e != nil || read.NotificationSeverity.Slack.Levels[0] != "critical" {
		t.Fatal("invalid replaced prior settings", e)
	}
}
