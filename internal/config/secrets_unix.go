//go:build !windows

// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"errors"
	"os"
	"syscall"
)

func secureFile(f *os.File, _ string) error {
	i, e := f.Stat()
	if e != nil {
		return e
	}
	st, ok := i.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(os.Geteuid()) || i.Mode().Perm()&0077 != 0 {
		return errors.New("secret_unavailable")
	}
	return nil
}
