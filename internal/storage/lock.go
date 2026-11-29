// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// AcquireLock holds an OS advisory lock until the returned release function runs.
// The OS also releases it on process exit, including crashes.
func AcquireLock(ctx context.Context, path string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	for {
		if err := ctx.Err(); err != nil {
			f.Close()
			return nil, err
		}
		ok, err := tryFileLock(f)
		if err != nil {
			f.Close()
			return nil, err
		}
		if ok {
			var once sync.Once
			return func() { once.Do(func() { unlockFile(f); f.Close() }) }, nil
		}
		timer := time.NewTimer(25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			f.Close()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

// WithLock serializes read-modify-write transactions across processes.
func WithLock(ctx context.Context, path string, fn func() error) error {
	release, err := AcquireLock(ctx, path)
	if err != nil {
		return err
	}
	defer release()
	return fn()
}
