// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/google/osv-scalibr/common/windows/registry"
)

// Audit the official registry extractor without duplicating its extraction logic.
type registryAudit struct {
	ctx                   context.Context
	source                registry.Opener
	cov                   *Coverage
	maxOps, ops, maxNames int
	missing               func(error) bool
}

func (a *registryAudit) issue(path, reason string) {
	if len(path) > 256 {
		path = path[:256] + "..."
	}
	if len(a.cov.Issues) == 99 {
		a.cov.Issues = append(a.cov.Issues, Issue{Path: "registry", Plugin: "windows/ospackages", Reason: "additional registry issues omitted"})
		return
	}
	if len(a.cov.Issues) < 99 {
		a.cov.Issues = append(a.cov.Issues, Issue{Path: path, Plugin: "windows/ospackages", Reason: reason})
	}
}
func (a *registryAudit) step() error {
	if e := a.ctx.Err(); e != nil {
		return e
	}
	a.ops++
	if a.ops > a.maxOps {
		a.issue("registry", "registry access budget exceeded")
		return errors.New("registry_limit")
	}
	return nil
}
func (a *registryAudit) Open() (registry.Registry, error) {
	if e := a.step(); e != nil {
		return nil, e
	}
	r, e := a.source.Open()
	if e != nil {
		return nil, e
	}
	return &auditedRegistry{Registry: r, a: a}, nil
}

type auditedRegistry struct {
	registry.Registry
	a *registryAudit
}

func (r *auditedRegistry) OpenKey(hive, path string) (registry.Key, error) {
	if e := r.a.step(); e != nil {
		return nil, e
	}
	key, e := r.Registry.OpenKey(hive, path)
	if e != nil {
		missing := os.IsNotExist(e)
		if r.a.missing != nil {
			missing = r.a.missing(e)
		}
		if missing && strings.HasSuffix(strings.ToLower(path), `\uninstall`) {
			return &auditedKey{a: r.a, path: hive + "/" + path, empty: true}, nil
		}
		r.a.issue(hive+"/"+path, "registry key unavailable (permission denied or missing)")
		if path == "" || strings.HasSuffix(strings.ToLower(path), `\uninstall`) {
			return &auditedKey{a: r.a, path: hive + "/" + path, empty: true}, nil
		}
		return nil, errors.New("registry_unavailable")
	}
	return &auditedKey{Key: key, a: r.a, path: hive + "/" + path}, nil
}

type auditedKey struct {
	registry.Key
	a     *registryAudit
	path  string
	empty bool
}

func (k *auditedKey) Close() error {
	if k.empty {
		return nil
	}
	return k.Key.Close()
}
func (k *auditedKey) SubkeyNames() ([]string, error) {
	if e := k.a.step(); e != nil {
		return nil, e
	}
	if k.empty {
		return []string{}, nil
	}
	names, e := k.Key.SubkeyNames()
	if e != nil {
		k.a.issue(k.path, "cannot enumerate registry subkeys")
		return []string{}, nil
	}
	if len(names) > k.a.maxNames {
		k.a.issue(k.path, "registry subkey limit exceeded")
		names = names[:k.a.maxNames]
	}
	return names, nil
}
func (k *auditedKey) ValueString(name string) (string, error) {
	if e := k.a.step(); e != nil {
		return "", e
	}
	if k.empty {
		return "", errors.New("registry_missing")
	}
	s, e := k.Key.ValueString(name)
	if e != nil || strings.TrimSpace(s) == "" || len(s) > 4096 {
		k.a.issue(k.path, "software entry has unavailable or invalid name/version")
		return "", errors.New("registry_value_unavailable")
	}
	return s, nil
}
