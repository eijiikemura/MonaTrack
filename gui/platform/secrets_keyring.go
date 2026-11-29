//go:build !darwin

// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package platform

import (
	"context"
	"errors"
	"github.com/zalando/go-keyring"
)

func (s *Secrets) get(_ context.Context) (string, error) {
	v, e := keyring.Get(s.service, s.account)
	if errors.Is(e, keyring.ErrNotFound) {
		return "", errors.New("secret_not_found")
	}
	if e != nil {
		return "", errors.New("secret_unavailable")
	}
	return v, nil
}
func (s *Secrets) set(_ context.Context, v string) error {
	if keyring.Set(s.service, s.account, v) != nil {
		return errors.New("secret_unavailable")
	}
	return nil
}
func (s *Secrets) remove(_ context.Context) error {
	e := keyring.Delete(s.service, s.account)
	if e != nil && !errors.Is(e, keyring.ErrNotFound) {
		return errors.New("secret_unavailable")
	}
	return nil
}
