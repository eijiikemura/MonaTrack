// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
//go:build !windows

package storage

import (
	"golang.org/x/sys/unix"
	"os"
)

func openRegular(path string) (*os.File, error) {
	fd, e := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if e != nil {
		return nil, e
	}
	return os.NewFile(uintptr(fd), path), nil
}
