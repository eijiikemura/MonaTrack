// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	scalibrfs "github.com/google/osv-scalibr/fs"
)

// guardedFS also applies limits to secondary files opened by extractors (e.g.
// requirements -r includes). SCALIBR may log and ignore those failures, so keep
// them as coverage issues instead of presenting an apparently complete scan.
type guardedFS struct {
	scalibrfs.FS
	ctx      context.Context
	target   string
	maxSize  int64
	maxOpens int
	opens    int
	issues   *[]Issue
	files    []fs.File
	policy   *exclusionPolicy
}

func (g *guardedFS) reject(name, reason string) (fs.File, error) {
	*g.issues = append(*g.issues, Issue{Path: name, Reason: reason})
	return nil, fmt.Errorf("scan input unavailable")
}
func (g *guardedFS) Open(name string) (fs.File, error) {
	if err := g.ctx.Err(); err != nil {
		return nil, err
	}
	g.opens++
	if g.opens > g.maxOpens {
		return g.reject(name, "file open limit exceeded")
	}
	if !fs.ValidPath(name) {
		return g.reject(name, "path outside scan root or invalid path")
	}
	if g.policy.matches(name) {
		return g.reject(name, "referenced path is excluded")
	}
	parts := strings.Split(name, "/")
	for i := range parts {
		info, err := os.Lstat(filepath.Join(g.target, filepath.FromSlash(path.Join(parts[:i+1]...))))
		if err != nil {
			return g.reject(name, "cannot access selected or referenced file")
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return g.reject(name, "referenced symlinks are excluded")
		}
		if i == len(parts)-1 && !info.IsDir() && !info.Mode().IsRegular() {
			return g.reject(name, "non-regular files are excluded")
		}
		if i == len(parts)-1 && info.Mode().IsRegular() && info.Size() > g.maxSize {
			return g.reject(name, "selected or referenced file exceeds size limit")
		}
	}
	f, err := g.FS.Open(name)
	if err != nil {
		return g.reject(name, "cannot open selected or referenced file")
	}
	g.files = append(g.files, f)
	return &contextFile{File: f, ctx: g.ctx, remaining: g.maxSize}, nil
}

// Also close optional-probe handles which upstream extractors may not close.
func (g *guardedFS) closeFiles() {
	for _, f := range g.files {
		f.Close()
	}
}

type contextFile struct {
	fs.File
	ctx       context.Context
	remaining int64
}

func (f *contextFile) Read(p []byte) (int, error) {
	if err := f.ctx.Err(); err != nil {
		return 0, err
	}
	if f.remaining < 0 {
		return 0, fmt.Errorf("scan file size limit exceeded")
	}
	if f.remaining < int64(len(p)) {
		p = p[:f.remaining+1]
	}
	n, err := f.File.Read(p)
	f.remaining -= int64(n)
	if f.remaining < 0 {
		return n, fmt.Errorf("scan file size limit exceeded")
	}
	return n, err
}

// The npm extractor probes for an optional shrinkwrap before parsing a lockfile.
// Missing optional probes are not extraction failures. Other reads (especially
// explicit requirements includes) still record missing files.
type optionalNPMProbe struct{ scalibrfs.FS }

func (f optionalNPMProbe) Open(name string) (fs.File, error) {
	if path.Base(name) == "npm-shrinkwrap.json" {
		if _, err := f.FS.Stat(name); os.IsNotExist(err) {
			return nil, err
		}
	}
	return f.FS.Open(name)
}
