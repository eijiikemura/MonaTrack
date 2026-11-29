// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import app "monatrack"

type AppInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	License     string `json:"license"`
	Copyright   string `json:"copyright"`
	LicenseText string `json:"licenseText"`
}

// GetAppInfo reads only metadata compiled into this executable.
func (s *Service) GetAppInfo() AppInfo {
	return AppInfo{Name: "MonaTrack", Version: app.Version, License: app.License, Copyright: app.Copyright, LicenseText: app.LicenseText}
}
