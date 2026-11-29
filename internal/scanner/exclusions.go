// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

// exclusionPolicy uses root-relative directory paths, not globs or basenames.
// One shared matcher controls both traversal and extractor secondary reads.
type exclusionPolicy struct {
	directories []string
	skip        *regexp.Regexp
}

func newExclusionPolicy(target string, raw []string) (*exclusionPolicy, error) {
	seen := map[string]bool{}
	dirs := []string{}
	for _, name := range raw {
		// Accept either separator so stored relative paths are portable.
		name = strings.ReplaceAll(name, `\`, "/")
		if name == "" || path.IsAbs(name) || strings.ContainsAny(name, ":*?[]\x00") {
			return nil, fmt.Errorf("exclude must be a literal directory path relative to target: %q", name)
		}
		name = path.Clean(name)
		if name == "." || name == ".." || strings.HasPrefix(name, "../") {
			return nil, fmt.Errorf("exclude must be below target: %q", name)
		}
		parts := strings.Split(name, "/")
		for i := range parts {
			info, err := os.Lstat(filepath.Join(target, filepath.FromSlash(path.Join(parts[:i+1]...))))
			if err != nil {
				return nil, fmt.Errorf("invalid exclude %q: %w", name, err)
			}
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return nil, fmt.Errorf("exclude must identify a directory without symlinks: %q", name)
			}
		}
		key := name
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if !seen[key] {
			seen[key] = true
			dirs = append(dirs, name)
		}
	}
	sort.Strings(dirs)
	patterns := []string{`(^|[\\/])(\.git|node_modules)($|[\\/])`}
	for _, dir := range dirs {
		patterns = append(patterns, `^`+regexp.QuoteMeta(dir)+`(/|$)`)
	}
	expression := strings.Join(patterns, "|")
	if runtime.GOOS == "windows" {
		expression = "(?i)" + expression
	}
	return &exclusionPolicy{directories: dirs, skip: regexp.MustCompile(expression)}, nil
}
func (p *exclusionPolicy) matches(name string) bool {
	return p.skip.MatchString(filepath.ToSlash(name))
}
