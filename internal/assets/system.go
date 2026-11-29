// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package assets

import (
	"crypto/sha256"
	"encoding/hex"
)

// Independent of working directory: cron and GUI share the same system slot.
func SystemCollection(os string) string { return "system:" + os }
func SystemScope(assetID, os string) string {
	s := sha256.Sum256([]byte("monatrack:system:v1\x00" + assetID + "\x00" + os))
	return hex.EncodeToString(s[:])
}
