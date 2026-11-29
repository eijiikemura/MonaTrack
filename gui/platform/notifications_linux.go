// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package platform

import (
	"context"
	"errors"
	"github.com/godbus/dbus/v5"
)

func nativeAvailable(ctx context.Context) error {
	conn, e := dbus.ConnectSessionBus()
	if e != nil {
		return errors.New("notification_unavailable")
	}
	defer conn.Close()
	var owner bool
	if e = conn.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.NameHasOwner", 0, "org.freedesktop.Notifications").Store(&owner); e != nil || !owner {
		return errors.New("notification_unavailable")
	}
	return nil
}
