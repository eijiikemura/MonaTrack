// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package desktop

import (
	"context"
	"errors"
	"monatrack/internal/history"
	"monatrack/internal/notification"
	"time"
)

func (s *Service) GetSlackStatus() (SecretStatus, error) {
	if s.integrations.Secrets == nil {
		return SecretStatus{Available: false}, nil
	}
	ctx, cancel := context.WithTimeout(s.ctx, 15*time.Second)
	defer cancel()
	value, err := s.integrations.Secrets.Get(ctx)
	if err != nil {
		if err.Error() == "secret_not_found" {
			return SecretStatus{Available: true}, nil
		}
		return SecretStatus{Available: false}, errors.New("secret_unavailable")
	}
	return SecretStatus{Configured: value != "", Available: true}, nil
}
func (s *Service) SaveSlackWebhook(value string) error {
	if notification.ValidateWebhook(value) != nil {
		return errors.New("webhook_invalid")
	}
	if s.integrations.Secrets == nil {
		return errors.New("secret_unavailable")
	}
	ctx, cancel := context.WithTimeout(s.ctx, 15*time.Second)
	defer cancel()
	if err := s.integrations.Secrets.Set(ctx, value); err != nil {
		return errors.New("secret_unavailable")
	}
	return nil
}
func (s *Service) DeleteSlackWebhook() error {
	if s.integrations.Secrets == nil {
		return errors.New("secret_unavailable")
	}
	ctx, cancel := context.WithTimeout(s.ctx, 15*time.Second)
	defer cancel()
	if err := s.integrations.Secrets.Delete(ctx); err != nil {
		return errors.New("secret_unavailable")
	}
	return nil
}
func (s *Service) RequestDesktopPermission() (bool, error) {
	if !s.integrations.DesktopAvailable || s.integrations.RequestNotificationPermission == nil {
		return false, errors.New("notification_unavailable")
	}
	ctx, cancel := context.WithTimeout(s.ctx, 15*time.Second)
	defer cancel()
	granted, err := s.integrations.RequestNotificationPermission(ctx)
	if err != nil {
		return false, errors.New("notification_unavailable")
	}
	return granted, nil
}
func (s *Service) notifiers(settings Settings) []notification.Notifier {
	list := []notification.Notifier{}
	if settings.SlackEnabled {
		var get notification.SecretGetter
		if s.integrations.Secrets != nil {
			get = s.integrations.Secrets.Get
		}
		list = append(list, notification.SlackNotifier{Client: s.integrations.Slack, Secret: get})
	}
	if settings.EmailEnabled {
		var get notification.SecretGetter
		if s.integrations.EmailSecrets != nil {
			get = s.integrations.EmailSecrets.Get
		}
		list = append(list, notification.EmailNotifier{Config: settings.SMTP, Password: get})
	}
	if settings.DesktopNotifications {
		send := s.integrations.Notify
		if s.integrations.Platform != "" && s.integrations.Platform != "windows" {
			send = nil
		}
		list = append(list, notification.DesktopNotifier{Send: send})
	}
	return list
}
func (s *Service) notifyRecord(ctx context.Context, record history.Record) {
	settings := s.GetSettings()
	manager := notification.Manager{Store: s.store, Notifiers: s.notifiers(settings), Conditions: settings.NotificationConditions, Filters: settings.NotificationSeverity, Language: settings.Language}
	for _, o := range manager.Deliver(ctx, record) {
		if o.Status != "sent" {
			s.setNotificationProblem(o.ErrorCode)
		}
	}
}
func (s *Service) GetSMTPPasswordStatus() (SecretStatus, error) {
	return s.secretStatus(s.integrations.EmailSecrets)
}
func (s *Service) secretStatus(store notification.SecretStore) (SecretStatus, error) {
	if store == nil {
		return SecretStatus{}, nil
	}
	ctx, stop := context.WithTimeout(s.ctx, 15*time.Second)
	defer stop()
	v, e := store.Get(ctx)
	if e != nil {
		if e.Error() == "secret_not_found" {
			return SecretStatus{Available: true}, nil
		}
		return SecretStatus{}, errors.New("secret_unavailable")
	}
	return SecretStatus{Available: true, Configured: v != ""}, nil
}
func (s *Service) SaveSMTPPassword(value string) error {
	if value == "" || len(value) > 16384 {
		return errors.New("smtp_invalid")
	}
	if s.integrations.EmailSecrets == nil {
		return errors.New("secret_unavailable")
	}
	ctx, stop := context.WithTimeout(s.ctx, 15*time.Second)
	defer stop()
	if s.integrations.EmailSecrets.Set(ctx, value) != nil {
		return errors.New("secret_unavailable")
	}
	return nil
}
func (s *Service) DeleteSMTPPassword() error {
	if s.integrations.EmailSecrets == nil {
		return errors.New("secret_unavailable")
	}
	ctx, stop := context.WithTimeout(s.ctx, 15*time.Second)
	defer stop()
	if s.integrations.EmailSecrets.Delete(ctx) != nil {
		return errors.New("secret_unavailable")
	}
	return nil
}

// Explicit user action only. Tests inject adapters and never use real recipients.
func (s *Service) SendTestNotification() ([]notification.Outcome, error) {
	settings := s.GetSettings()
	list := s.notifiers(settings)
	if len(list) == 0 {
		return []notification.Outcome{}, errors.New("notification_not_configured")
	}
	s.mu.Lock()
	if s.closed || s.busy() || s.dialogOpen {
		s.mu.Unlock()
		return nil, errors.New("busy")
	}
	s.dialogOpen = true
	s.wg.Add(1)
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.dialogOpen = false; s.mu.Unlock(); s.wg.Done() }()
	ctx, stop := context.WithTimeout(s.ctx, 90*time.Second)
	defer stop()
	now := time.Now().UTC()
	r, e := s.store.Commit(ctx, history.Record{Scope: "notification-test", Source: "MonaTrack", Status: "test", StartedAt: now, CompletedAt: now}, nil, settings.HistoryLimit)
	if e != nil {
		return nil, errors.New("notification_history_failed")
	}
	m := notification.Manager{Store: s.store, Notifiers: list, Conditions: settings.NotificationConditions, Filters: settings.NotificationSeverity, Language: settings.Language}
	return m.Deliver(ctx, r), nil
}
func (s *Service) setNotificationProblem(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notificationProblem = code
}
