// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package platform

import (
	"context"
	"errors"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"sync"
	"sync/atomic"
	"time"
)

// Initialise native notification integration only after an explicit opt-in.
type NativeNotifications struct {
	mu      sync.Mutex
	closed  atomic.Bool
	service *notifications.NotificationService
}

func (n *NativeNotifications) init(ctx context.Context) error {
	if n.closed.Load() {
		return errors.New("notification_unavailable")
	}
	if e := nativeAvailable(ctx); e != nil {
		return e
	}
	if n.service != nil {
		return nil
	}
	s := notifications.New()
	if s.ServiceStartup(ctx, application.ServiceOptions{Name: "MonaTrack"}) != nil {
		return errors.New("notification_unavailable")
	}
	n.service = s
	return nil
}
func (n *NativeNotifications) Request(ctx context.Context) (bool, error) {
	return n.call(ctx, func() (bool, error) { return n.request(ctx) })
}
func (n *NativeNotifications) request(ctx context.Context) (bool, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if e := n.init(ctx); e != nil {
		return false, e
	}
	return n.service.RequestNotificationAuthorization()
}
func (n *NativeNotifications) Send(ctx context.Context, title, body, id string) error {
	_, err := n.call(ctx, func() (bool, error) { return false, n.send(ctx, title, body, id) })
	return err
}
func (n *NativeNotifications) send(ctx context.Context, title, body, id string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if e := n.init(ctx); e != nil {
		return e
	}
	ok, e := n.service.CheckNotificationAuthorization()
	if e != nil || !ok {
		return errors.New("notification_permission_required")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return n.service.SendNotification(notifications.NotificationOptions{ID: id, Title: title, Body: body})
}
func (n *NativeNotifications) Close() {
	n.closed.Store(true)
	done := make(chan struct{})
	go func() { defer close(done); n.close() }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
}
func (n *NativeNotifications) close() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.service != nil {
		n.service.ServiceShutdown()
		n.service = nil
	}
}

// The SDK permission API has no context parameter. Bound the bridge wait and
// serialize native work; a cancelled operation checks context before sending.
func (n *NativeNotifications) call(ctx context.Context, fn func() (bool, error)) (bool, error) {
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	type result struct {
		ok  bool
		err error
	}
	done := make(chan result, 1)
	go func() { ok, err := fn(); done <- result{ok, err} }()
	select {
	case r := <-done:
		return r.ok, r.err
	case <-ctx.Done():
		return false, ctx.Err()
	}
}
