// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"github.com/google/osv-scalibr/plugin"
	"runtime"
)

// Keep platform capabilities separate from the folder scanning policy.
// No host registry or OS package extractor is selected by folder scans.
func hostOS() plugin.OS {
	switch runtime.GOOS {
	case "linux":
		return plugin.OSLinux
	case "windows":
		return plugin.OSWindows
	case "darwin":
		return plugin.OSMac
	default:
		return plugin.OSUnknown
	}
}
