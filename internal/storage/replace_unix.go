//go:build !windows

// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package storage

import "os"

func replaceFile(source, destination string) error { return os.Rename(source, destination) }
