// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Create publishes a complete file without replacing any existing destination.
// The temporary file and final hard link share a directory/filesystem. On a
// filesystem without hard links this fails safely, leaving no partial output.
func Create(ctx context.Context, path string, write func(io.Writer) error) (err error) {
	if err = ctx.Err(); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".monatrack-*.tmp")
	if err != nil {
		return err
	}
	defer func() { f.Close(); os.Remove(f.Name()) }()
	if err = write(f); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = os.Link(f.Name(), path); err != nil {
		return fmt.Errorf("publish output (destination must be new; filesystem must support hard links): %w", err)
	}
	return nil
}
