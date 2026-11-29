// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scheduler

import (
	"testing"
	"time"
)

func TestDueAfterSleepAndRetry(t *testing.T) {
	now := time.Now()
	if !Due(now, time.Time{}, time.Time{}, time.Hour).Equal(now) {
		t.Fatal("first launch not due")
	}
	last := now.Add(-2 * time.Hour)
	if !Due(now, last, time.Time{}, time.Hour).Before(now) {
		t.Fatal("sleep overdue not caught up")
	}
	attempt := now.Add(-time.Minute)
	if !Due(now, last, attempt, time.Hour).Equal(attempt.Add(RetryDelay)) {
		t.Fatal("failure retries too quickly")
	}
	if !Due(now, now, time.Time{}, time.Hour).Equal(now.Add(time.Hour)) {
		t.Fatal("success interval")
	}
}
