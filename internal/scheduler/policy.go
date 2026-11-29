// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
// Package scheduler implements a wall-clock schedule, not OS background jobs.
package scheduler

import "time"

const RetryDelay = 5 * time.Minute

// Due uses wall time so deadlines include time spent asleep. Sleep events pause
// the loop and cancel in-flight work; waking evaluates the overdue deadline once.
func Due(now, lastSuccess, lastAttempt time.Time, interval time.Duration) time.Time {
	due := lastSuccess.Add(interval)
	if lastSuccess.IsZero() {
		due = now
	}
	if !lastAttempt.IsZero() && lastAttempt.Add(RetryDelay).After(due) {
		due = lastAttempt.Add(RetryDelay)
	}
	return due
}
