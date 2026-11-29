// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package platform

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCredentialProfilesAndCancellation(t *testing.T) {
	a, b := NewSecrets("/tmp/a.json"), NewSecrets("/tmp/b.json")
	if a.account == b.account || len(a.account) != 64 {
		t.Fatal("profiles not separated")
	}
	ctx, cancel := context.WithCancel(context.Background())
	started, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, e := a.operation(ctx, func() (string, error) { close(started); <-release; return "", nil })
		done <- e
	}()
	<-started
	cancel()
	select {
	case e := <-done:
		if e == nil {
			t.Fatal("cancel ignored")
		}
	case <-time.After(time.Second):
		t.Fatal("credential bridge hung")
	}
	close(release)
}
func TestNotificationBridgeCancellation(t *testing.T) {
	n := &NativeNotifications{}
	ctx, cancel := context.WithCancel(context.Background())
	started, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, e := n.call(ctx, func() (bool, error) { close(started); <-release; return true, nil })
		done <- e
	}()
	<-started
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("SDK blocked bridge")
	}
	close(release)
}
