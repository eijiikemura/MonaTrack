// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"go.yaml.in/yaml/v3"
	"io"
	"monatrack/internal/notification"
	"monatrack/internal/storage"
	"path/filepath"
)

type SecretRef struct {
	Env  string `json:"env,omitempty" yaml:"env,omitempty"`
	File string `json:"file,omitempty" yaml:"file,omitempty"`
}
type Slack struct {
	Severity notification.SeverityFilter `json:"severity" yaml:"severity"`
	Enabled  bool                        `json:"enabled" yaml:"enabled"`
	Webhook  SecretRef                   `json:"webhook" yaml:"webhook"`
}
type Email struct {
	Severity notification.SeverityFilter `json:"severity" yaml:"severity"`
	Enabled  bool                        `json:"enabled" yaml:"enabled"`
	SMTP     notification.SMTPConfig     `json:"smtp" yaml:"smtp"`
	Password SecretRef                   `json:"password" yaml:"password"`
}
type Notifications struct {
	Conditions notification.Conditions `json:"conditions" yaml:"conditions"`
	Slack      Slack                   `json:"slack" yaml:"slack"`
	Email      Email                   `json:"email" yaml:"email"`
}
type Config struct {
	SchemaVersion int           `json:"schemaVersion" yaml:"schema_version"`
	Language      string        `json:"language" yaml:"language"`
	DataDir       string        `json:"dataDir" yaml:"data_dir"`
	HistoryLimit  int           `json:"historyLimit" yaml:"history_limit"`
	Notifications Notifications `json:"notifications" yaml:"notifications"`
}

func Defaults() Config {
	return Config{SchemaVersion: 1, Language: "ja", HistoryLimit: 100, Notifications: Notifications{Conditions: notification.DefaultConditions(), Slack: Slack{Severity: notification.DefaultSeverityFilter()}, Email: Email{Severity: notification.DefaultSeverityFilter()}}}
}
func Load(path string) (Config, error) {
	c := Defaults()
	b, e := storage.ReadRegular(path, 65536)
	if e != nil {
		return c, errors.New("config_invalid")
	}

	trimmed := bytes.TrimSpace(b)
	var document yaml.Node
	if len(trimmed) == 0 || yaml.Unmarshal(b, &document) != nil || len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
		return c, errors.New("config_invalid")
	}
	if trimmed[0] == '{' {
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if dec.Decode(&c) != nil {
			return c, errors.New("config_invalid")
		}
		var extra any
		if dec.Decode(&extra) != io.EOF {
			return c, errors.New("config_invalid")
		}
	} else {
		dec := yaml.NewDecoder(bytes.NewReader(b))
		dec.KnownFields(true)
		if dec.Decode(&c) != nil {
			return c, errors.New("config_invalid")
		}
		var extra any
		if dec.Decode(&extra) != io.EOF {
			return c, errors.New("config_invalid")
		}
	}
	if c.SchemaVersion != 1 || (c.Language != "ja" && c.Language != "en") || c.HistoryLimit < 1 || c.HistoryLimit > 200 || !validRef(c.Notifications.Slack.Webhook) || !validRef(c.Notifications.Email.Password) {
		return c, errors.New("config_invalid")
	}
	if c.Notifications.Slack.Severity.Validate() != nil || c.Notifications.Email.Severity.Validate() != nil {
		return c, errors.New("config_invalid")
	}
	if c.Notifications.Email.Enabled && c.Notifications.Email.SMTP.Validate() != nil {
		return c, errors.New("smtp_invalid")
	}
	base, _ := filepath.Abs(filepath.Dir(path))
	if c.DataDir == "" {
		c.DataDir = filepath.Base(path) + ".data"
	}
	if !filepath.IsAbs(c.DataDir) {
		c.DataDir = filepath.Join(base, c.DataDir)
	}
	for _, ref := range []*SecretRef{&c.Notifications.Slack.Webhook, &c.Notifications.Email.Password} {
		if ref.File != "" && !filepath.IsAbs(ref.File) {
			ref.File = filepath.Join(base, ref.File)
		}
	}
	return c, nil
}
func validRef(r SecretRef) bool { return !(r.Env != "" && r.File != "") }
