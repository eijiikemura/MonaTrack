//go:build !linux

// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package platform

import "context"

func nativeAvailable(ctx context.Context) error { return ctx.Err() }
