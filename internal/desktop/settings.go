// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"monatrack/internal/notification"
	"monatrack/internal/storage"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

type Settings struct {
	NotificationConditions  notification.Conditions `json:"notificationConditions"`
	EmailEnabled            bool                    `json:"emailEnabled"`
	SMTP                    notification.SMTPConfig `json:"smtp"`
	ScheduleEnabled         bool                    `json:"scheduleEnabled"`
	ScheduleIntervalMinutes int                     `json:"scheduleIntervalMinutes"`
	ScheduleConsent         bool                    `json:"scheduleConsent"`
	SlackEnabled            bool                    `json:"slackEnabled"`
	DesktopNotifications    bool                    `json:"desktopNotifications"`
	HistoryLimit            int                     `json:"historyLimit"`
	SchemaVersion           int                     `json:"schemaVersion"`
	Language                string                  `json:"language"`
	Theme                   string                  `json:"theme"`
	DefaultTarget           string                  `json:"defaultTarget"`
	ExcludedDirectories     []string                `json:"excludedDirectories"`
	ScanTimeoutSeconds      int                     `json:"scanTimeoutSeconds"`
	CheckTimeoutSeconds     int                     `json:"checkTimeoutSeconds"`
	MaxFileSizeMB           int                     `json:"maxFileSizeMB"`
	MaxInodes               int                     `json:"maxInodes"`
}

func DefaultSettings() Settings {
	return Settings{NotificationConditions: notification.DefaultConditions(), SMTP: notification.SMTPConfig{Port: 587, Encryption: "starttls", Auth: "none", To: []string{}}, SchemaVersion: 1, Language: "ja", Theme: "system", ExcludedDirectories: []string{}, ScanTimeoutSeconds: 300, CheckTimeoutSeconds: 600, MaxFileSizeMB: 16, MaxInodes: 100000, ScheduleIntervalMinutes: 60, HistoryLimit: 100}
}
func SettingsPath() (string, error) {
	p, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	name := "MonaTrack"
	if runtime.GOOS == "linux" {
		name = "monatrack"
	}
	return filepath.Join(p, name, "settings.json"), nil
}
func validateSettings(s Settings) error {
	if s.EmailEnabled && s.SMTP.Validate() != nil {
		return errors.New("smtp_invalid")
	}
	if s.ScheduleIntervalMinutes < 5 || s.ScheduleIntervalMinutes > 10080 || s.HistoryLimit < 1 || s.HistoryLimit > 200 {
		return errors.New("settings_invalid")
	}
	if s.ScheduleEnabled && (!s.ScheduleConsent || (s.DefaultTarget != "" && !filepath.IsAbs(s.DefaultTarget))) {
		return errors.New("schedule_consent_required")
	}

	if s.SchemaVersion != 1 || !slices.Contains([]string{"ja", "en"}, s.Language) || !slices.Contains([]string{"system", "light", "dark"}, s.Theme) || s.ScanTimeoutSeconds < 1 || s.ScanTimeoutSeconds > 3600 || s.CheckTimeoutSeconds < 1 || s.CheckTimeoutSeconds > 3600 || s.MaxFileSizeMB < 1 || s.MaxFileSizeMB > 64 || s.MaxInodes < 1 || s.MaxInodes > 1000000 || len(s.DefaultTarget) > 4096 || len(s.ExcludedDirectories) > 100 {
		return errors.New("settings_invalid")
	}
	for _, p := range s.ExcludedDirectories {
		if strings.TrimSpace(p) == "" || len(p) > 4096 {
			return errors.New("settings_invalid")
		}
	}
	return nil
}
func loadSettings(path string) (Settings, error) {
	data, err := storage.ReadRegular(path, 65536)
	if os.IsNotExist(err) {
		return DefaultSettings(), nil
	}
	if err != nil {
		return Settings{}, errors.New("settings_invalid")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	s := DefaultSettings()
	if err = dec.Decode(&s); err != nil {
		return Settings{}, err
	}
	var extra any
	if err = dec.Decode(&extra); err != io.EOF {
		return Settings{}, errors.New("settings_invalid")
	}
	// Phase 3 files have neither new field. Preserve old preferences.
	if s.ScheduleIntervalMinutes == 0 {
		s.ScheduleIntervalMinutes = 60
	}
	if s.HistoryLimit == 0 {
		s.HistoryLimit = 100
	}
	if err = validateSettings(s); err != nil {
		return Settings{}, err
	}
	return s, nil
}
func saveSettings(ctx context.Context, path string, s Settings) error {
	if err := validateSettings(s); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return storage.Replace(ctx, path, func(w io.Writer) error { e := json.NewEncoder(w); e.SetIndent("", "  "); return e.Encode(s) })
}
func cloneSettings(s Settings) Settings {
	s.SMTP.To = append([]string{}, s.SMTP.To...)
	s.ExcludedDirectories = append([]string{}, s.ExcludedDirectories...)
	return s
}
