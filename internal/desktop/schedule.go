// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"monatrack/internal/scheduler"
	"time"
)

func (s *Service) automationState(now time.Time) AutomationState {
	scope := scheduleScope(s.settings)
	if s.lastSuccess["assets-all"].After(s.lastSuccess[scope]) {
		scope = "assets-all"
	}
	last, attempt := s.lastSuccess[scope], s.lastAttempt[scope]
	result := AutomationState{Enabled: s.settings.ScheduleEnabled, Suspended: s.suspended, ErrorCode: s.scheduleError, HistoryProblem: s.historyProblem, NotificationProblem: s.notificationProblem, DesktopAvailable: s.integrations.DesktopAvailable, Platform: s.integrations.Platform}
	if !last.IsZero() {
		result.LastSuccessAt = last.UTC().Format(time.RFC3339)
	}
	if !attempt.IsZero() {
		result.LastAttemptAt = attempt.UTC().Format(time.RFC3339)
	}
	if s.settings.ScheduleEnabled {
		result.NextDueAt = scheduler.Due(now, last, attempt, time.Duration(s.settings.ScheduleIntervalMinutes)*time.Minute).UTC().Format(time.RFC3339)
	}
	return result
}

//wails:ignore
func (s *Service) StartScheduler() {
	s.mu.Lock()
	if s.schedulerStarted || s.closed {
		s.mu.Unlock()
		return
	}
	s.schedulerStarted = true
	s.wg.Add(1)
	s.mu.Unlock()
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		s.schedulerTick(time.Now())
		for {
			select {
			case <-s.ctx.Done():
				return
			case now := <-ticker.C:
				s.schedulerTick(now)
			}
		}
	}()
}
func (s *Service) schedulerTick(now time.Time) {
	s.mu.Lock()
	settings := cloneSettings(s.settings)
	if s.closed || s.suspended || s.busy() || s.dialogOpen || !settings.ScheduleEnabled || !settings.ScheduleConsent || s.historyProblem != "" {
		s.mu.Unlock()
		return
	}
	scope := scheduleScope(settings)
	if s.lastSuccess["assets-all"].After(s.lastSuccess[scope]) {
		scope = "assets-all"
	}
	due := scheduler.Due(now, s.lastSuccess[scope], s.lastAttempt[scope], time.Duration(settings.ScheduleIntervalMinutes)*time.Minute)
	if now.Before(due) {
		s.mu.Unlock()
		return
	}
	s.lastAttempt[scope] = now
	s.mu.Unlock()
	var err error
	if s.managedSchedule() {
		err = s.startManagedScheduled(settings)
	} else {
		err = s.startScheduled(settings)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scheduleError = ""
	if err != nil {
		s.scheduleError = err.Error()
	}
}

//wails:ignore
func (s *Service) SystemWillSleep() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.suspended = true
	if s.jobCancel != nil && s.busy() {
		s.job.Status = "cancelling"
		s.jobCancel()
	}
}

//wails:ignore
func (s *Service) SystemDidWake() {
	s.mu.Lock()
	s.suspended = false
	s.mu.Unlock()
	s.schedulerTick(time.Now())
}
