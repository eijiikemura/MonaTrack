// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

// SystemWillSleep cancels active manual work; waking never starts a diagnosis.
//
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
	defer s.mu.Unlock()
	s.suspended = false
}
