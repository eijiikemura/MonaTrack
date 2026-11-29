// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package platform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
)

// Each explicitly selected settings profile has an independent OS credential.
type Secrets struct {
	account string
	service string
	gate    chan struct{}
}

func NewSecrets(profile string) *Secrets {
	path, _ := filepath.Abs(profile)
	sum := sha256.Sum256([]byte(path))
	return &Secrets{service: credentialService, account: hex.EncodeToString(sum[:]), gate: make(chan struct{}, 1)}
}

const credentialService = "org.monatrack.app.slack"

func (s *Secrets) operation(ctx context.Context, fn func() (string, error)) (string, error) {
	select {
	case s.gate <- struct{}{}:
	case <-ctx.Done():
		return "", errors.New("secret_unavailable")
	}
	type result struct {
		value string
		err   error
	}
	done := make(chan result, 1)
	go func() { defer func() { <-s.gate }(); v, e := fn(); done <- result{v, e} }()
	select {
	case r := <-done:
		return r.value, r.err
	case <-ctx.Done():
		return "", errors.New("secret_unavailable")
	}
}
func (s *Secrets) Get(ctx context.Context) (string, error) {
	return s.operation(ctx, func() (string, error) { return s.get(ctx) })
}
func (s *Secrets) Set(ctx context.Context, value string) error {
	_, err := s.operation(ctx, func() (string, error) { return "", s.set(ctx, value) })
	return err
}
func (s *Secrets) Delete(ctx context.Context) error {
	_, err := s.operation(ctx, func() (string, error) { return "", s.remove(ctx) })
	return err
}

func NewSMTPSecrets(profile string) *Secrets {
	s := NewSecrets(profile)
	s.service = "org.monatrack.app.smtp"
	return s
}
