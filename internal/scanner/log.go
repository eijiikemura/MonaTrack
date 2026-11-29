// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import scalibrlog "github.com/google/osv-scalibr/log"

// SCALIBR's logger is process-wide. Install once (never mutate per scan) so raw
// parser messages/source lines cannot leak to stderr. Structured coverage and
// CLI errors provide the diagnostics, including for concurrent GUI scans later.
func init() { scalibrlog.SetLogger(quietLogger{}) }

type quietLogger struct{}

func (quietLogger) Errorf(string, ...any) {}
func (quietLogger) Error(...any)          {}
func (quietLogger) Warnf(string, ...any)  {}
func (quietLogger) Warn(...any)           {}
func (quietLogger) Infof(string, ...any)  {}
func (quietLogger) Info(...any)           {}
func (quietLogger) Debugf(string, ...any) {}
func (quietLogger) Debug(...any)          {}
