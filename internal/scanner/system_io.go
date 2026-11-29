// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"errors"
	"io"
)

func readSmall(r io.Reader, max int64) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, max+1))
	if e != nil || int64(len(b)) > max {
		return nil, errors.New("input_limit")
	}
	return b, nil
}

type boundedOutput struct {
	data []byte
	max  int64
}

func (b *boundedOutput) Write(p []byte) (int, error) {
	if int64(len(b.data)+len(p)) > b.max {
		return 0, errors.New("command_output_limit")
	}
	b.data = append(b.data, p...)
	return len(p), nil
}
