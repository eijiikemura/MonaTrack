// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestCreateNeverPublishesPartialOrReplaces(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "sbom.json")
	failure := errors.New("writer failed")
	if err := Create(context.Background(), dest, func(w io.Writer) error { io.WriteString(w, "partial"); return failure }); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("partial output visible")
	}
	if err := Create(context.Background(), dest, func(w io.Writer) error { _, err := io.WriteString(w, "complete"); return err }); err != nil {
		t.Fatal(err)
	}
	if err := Create(context.Background(), dest, func(w io.Writer) error { _, err := io.WriteString(w, "replacement"); return err }); err == nil {
		t.Fatal("existing file replaced")
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != "complete" {
		t.Fatalf("%s %v", data, err)
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Fatal("temporary files leaked")
	}
}
func TestCanceledExport(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	err := Create(ctx, filepath.Join(dir, "output"), func(w io.Writer) error { cancel(); _, err := io.WriteString(w, "partial"); return err })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 0 {
		t.Fatal("canceled output visible")
	}
}
func TestConcurrentCreate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output")
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- Create(context.Background(), path, func(w io.Writer) error { _, err := io.WriteString(w, "complete"); return err })
		}()
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("successes=%d", successes)
	}
}

func TestSettingsReplacePreservesOldOnFailure(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "settings.json")
	if err := Replace(context.Background(), dest, func(w io.Writer) error { _, err := io.WriteString(w, "old"); return err }); err != nil {
		t.Fatal(err)
	}
	if err := Replace(context.Background(), dest, func(w io.Writer) error { io.WriteString(w, "partial"); return errors.New("write failed") }); err == nil {
		t.Fatal("failure ignored")
	}
	data, _ := os.ReadFile(dest)
	if string(data) != "old" {
		t.Fatal("old settings lost")
	}
	if err := Replace(context.Background(), dest, func(w io.Writer) error { _, err := io.WriteString(w, "new"); return err }); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(dest)
	if string(data) != "new" {
		t.Fatal("replacement failed")
	}
}
