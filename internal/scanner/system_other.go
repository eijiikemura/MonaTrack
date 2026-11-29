//go:build !windows && !linux

// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"context"
	"errors"
)

func scanSystemNative(context.Context, SystemOptions) (*Result, error) {
	return nil, errors.New("system_scan_unsupported")
}
