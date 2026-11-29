// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"context"
	"monatrack/internal/history"
	"monatrack/internal/notification"
	"os"
	"path/filepath"
	"runtime"
)

type Integrations struct {
	DataDir                       string
	EmailSecrets                  notification.SecretStore
	Secrets                       notification.SecretStore
	Notify                        func(context.Context, string, string, string) error
	RequestNotificationPermission func(context.Context) (bool, error)
	DesktopAvailable              bool
	Platform                      string
	Slack                         *notification.Slack
}

func DataPath() (string, error) {
	var p string
	name := "MonaTrack"
	switch runtime.GOOS {
	case "windows":
		p = os.Getenv("LOCALAPPDATA")
	case "darwin":
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		p = base
	default:
		name = "monatrack"
		p = os.Getenv("XDG_DATA_HOME")
		if p == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			p = filepath.Join(home, ".local", "share")
		}
	}
	if p == "" {
		return "", os.ErrNotExist
	}
	return filepath.Join(p, name), nil
}

type AutomationState struct {
	Enabled             bool   `json:"enabled"`
	Suspended           bool   `json:"suspended"`
	NextDueAt           string `json:"nextDueAt"`
	LastSuccessAt       string `json:"lastSuccessAt"`
	LastAttemptAt       string `json:"lastAttemptAt"`
	ErrorCode           string `json:"errorCode"`
	HistoryProblem      string `json:"historyProblem"`
	NotificationProblem string `json:"notificationProblem"`
	DesktopAvailable    bool   `json:"desktopAvailable"`
	Platform            string `json:"platform"`
}
type SecretStatus struct {
	Configured bool `json:"configured"`
	Available  bool `json:"available"`
}
type HistorySummary struct {
	ID                 string `json:"id"`
	Source             string `json:"source"`
	CompletedAt        string `json:"completedAt"`
	Status             string `json:"status"`
	Scheduled          bool   `json:"scheduled"`
	ErrorCode          string `json:"errorCode"`
	Partial            bool   `json:"partial"`
	Findings           int    `json:"findings"`
	New                int    `json:"new"`
	Known              int    `json:"known"`
	Resolved           int    `json:"resolved"`
	Unverified         int    `json:"unverified"`
	NotificationStatus string `json:"notificationStatus"`
}
type HistoryDetail struct {
	Entry         HistorySummary     `json:"entry"`
	Report        CheckReport        `json:"report"`
	Changes       []history.Change   `json:"changes"`
	Notifications []history.Delivery `json:"notifications"`
}
