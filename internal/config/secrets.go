// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
)

func (r SecretRef) Resolve(ctx context.Context) (string, error) {
	if ctx.Err() != nil || !validRef(r) {
		return "", errors.New("secret_unavailable")
	}
	var value string
	if r.Env != "" {
		value = os.Getenv(r.Env)
	} else if r.File != "" {
		info, e := os.Lstat(r.File)
		if e != nil || !info.Mode().IsRegular() || info.Size() > 16384 {
			return "", errors.New("secret_unavailable")
		}
		f, e := os.Open(r.File)
		if e != nil {
			return "", errors.New("secret_unavailable")
		}
		defer f.Close()
		opened, e := f.Stat()
		if e != nil || !os.SameFile(info, opened) || secureFile(f, r.File) != nil {
			return "", errors.New("secret_unavailable")
		}
		b, e := io.ReadAll(io.LimitReader(f, 16385))
		if e != nil || len(b) > 16384 {
			return "", errors.New("secret_unavailable")
		}
		value = strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r")
	}
	if value == "" || len(value) > 16384 || ctx.Err() != nil {
		return "", errors.New("secret_unavailable")
	}
	return value, nil
}
