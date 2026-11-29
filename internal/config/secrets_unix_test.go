//go:build !windows

// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPrivateSecretFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "secret")
	os.WriteFile(path, []byte("file-secret\n"), 0600)
	ref := SecretRef{File: path}
	v, e := ref.Resolve(context.Background())
	if e != nil || v != "file-secret" {
		t.Fatal("private file", e)
	}
	os.Chmod(path, 0644)
	if _, e = ref.Resolve(context.Background()); e == nil {
		t.Fatal("world readable accepted")
	}
	os.Chmod(path, 0600)
	link := filepath.Join(dir, "link")
	os.Symlink(path, link)
	if _, e = (SecretRef{File: link}).Resolve(context.Background()); e == nil {
		t.Fatal("symlink accepted")
	}
}
