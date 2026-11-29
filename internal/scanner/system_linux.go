// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
)

func scanSystemNative(ctx context.Context, o SystemOptions) (*Result, error) {
	return scanLinuxRoot(ctx, "/", o, queryRPM)
}

const rpmQueryFormat = "%{NAME}\t%{VERSION}\t%{RELEASE}\t%{EPOCH}\t%{ARCH}\t%{SOURCERPM}\t%{VENDOR}\n"

func queryRPM(ctx context.Context) ([]byte, error) {
	path := ""
	for _, p := range []string{"/usr/bin/rpm", "/bin/rpm"} {
		if i, e := os.Stat(p); e == nil && i.Mode().IsRegular() {
			path = p
			break
		}
	}
	if path == "" {
		return nil, errors.New("rpm_unavailable")
	}
	command := exec.CommandContext(ctx, path, "--query", "--all", "--queryformat", rpmQueryFormat)
	command.Env = []string{"PATH=/usr/bin:/bin", "LANG=C", "LC_ALL=C", "HOME=/nonexistent"}
	command.WaitDelay = time.Second
	out := &boundedOutput{max: MaxSystemInput}
	command.Stdout = out
	command.Stderr = &boundedOutput{max: 65536}
	if e := command.Run(); e != nil {
		return nil, errors.New("rpm_query_failed")
	}
	return out.data, nil
}
