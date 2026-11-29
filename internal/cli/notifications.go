// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"monatrack/internal/config"
	"monatrack/internal/notification"
	"os"
	"path/filepath"
	"runtime"
)

func cliDataPath() (string, error) {
	if runtime.GOOS == "windows" {
		p := os.Getenv("LOCALAPPDATA")
		if p == "" {
			return "", os.ErrNotExist
		}
		return filepath.Join(p, "MonaTrack"), nil
	}
	if runtime.GOOS == "darwin" {
		p, e := os.UserConfigDir()
		return filepath.Join(p, "MonaTrack"), e
	}
	if p := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(p) {
		return filepath.Join(p, "monatrack"), nil
	}
	p, e := os.UserHomeDir()
	return filepath.Join(p, ".local", "share", "monatrack"), e
}
func cliNotifiers(c config.Config) []notification.Notifier {
	n := []notification.Notifier{}
	if c.Notifications.Slack.Enabled {
		n = append(n, notification.SlackNotifier{Secret: c.Notifications.Slack.Webhook.Resolve})
	}
	if c.Notifications.Email.Enabled {
		n = append(n, notification.EmailNotifier{Config: c.Notifications.Email.SMTP, Password: c.Notifications.Email.Password.Resolve})
	}
	return n
}
