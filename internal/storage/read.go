// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"errors"
	"io"
	"os"
)

// ReadRegular bounds input and rejects devices, directories and symlinks.
func ReadRegular(path string, limit int64) ([]byte, error) {
	f, err := openRegular(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("input_invalid")
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, errors.New("input_invalid")
	}
	return b, nil
}

func regularBeforeOpen(path string) error {
	i, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !i.Mode().IsRegular() {
		return errors.New("input_invalid")
	}
	return nil
}
