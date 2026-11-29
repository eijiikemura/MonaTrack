// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package platform

import (
	"context"
	"encoding/base64"
	"errors"
	"os/exec"
	"strings"
)

// Use stdin rather than argv for secrets. Service/account/base64 contain no shell
// metacharacters, and security -i is invoked directly without a shell.
func (s *Secrets) get(ctx context.Context) (string, error) {
	out, e := exec.CommandContext(ctx, "/usr/bin/security", "find-generic-password", "-s", s.service, "-wa", s.account).Output()
	if e != nil {
		var exit *exec.ExitError
		if errors.As(e, &exit) && exit.ExitCode() == 44 {
			return "", errors.New("secret_not_found")
		}
		return "", errors.New("secret_unavailable")
	}
	value := strings.TrimSpace(string(out))
	if strings.HasPrefix(value, "go-keyring-base64:") {
		b, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(value, "go-keyring-base64:"))
		if e != nil {
			return "", errors.New("secret_unavailable")
		}
		return string(b), nil
	}
	return value, nil
}
func (s *Secrets) set(ctx context.Context, value string) error {
	cmd := exec.CommandContext(ctx, "/usr/bin/security", "-i")
	cmd.Stdin = strings.NewReader("add-generic-password -U -s " + s.service + " -a " + s.account + " -w go-keyring-base64:" + base64.StdEncoding.EncodeToString([]byte(value)) + "\n")
	if cmd.Run() != nil {
		return errors.New("secret_unavailable")
	}
	return nil
}
func (s *Secrets) remove(ctx context.Context) error {
	e := exec.CommandContext(ctx, "/usr/bin/security", "delete-generic-password", "-s", s.service, "-a", s.account).Run()
	if e != nil {
		var exit *exec.ExitError
		if errors.As(e, &exit) && exit.ExitCode() == 44 {
			return nil
		}
		return errors.New("secret_unavailable")
	}
	return nil
}
