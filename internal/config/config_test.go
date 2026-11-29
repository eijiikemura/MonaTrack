// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStrictConfigDefaultsAndSecretReferences(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := `schema_version: 1
notifications:
  conditions:
    success: true
  email:
    enabled: true
    smtp:
      host: smtp.example.test
      port: 587
      encryption: starttls
      auth: plain
      username: user
      from: sender@example.test
      to: [one@example.test, two@example.test]
    password: {file: smtp.secret}
`
	if e := os.WriteFile(path, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
	c, e := Load(path)
	if e != nil || !c.Notifications.Conditions.New || !c.Notifications.Conditions.Failure || !c.Notifications.Conditions.Success || c.DataDir != path+".data" || c.Notifications.Email.Password.File != filepath.Join(dir, "smtp.secret") {
		t.Fatal(c, e)
	}
	t.Setenv("MONATRACK_TEST_SECRET", "sensitive-value")
	v, e := (SecretRef{Env: "MONATRACK_TEST_SECRET"}).Resolve(context.Background())
	if e != nil || v != "sensitive-value" {
		t.Fatal("env resolver", e)
	}
	for _, bad := range []string{"password: sensitive-value\n", "notifications:\n  slack:\n    webhook: {env: X, file: Y}\n", "schema_version: 99\n", "history_limit: 0\n", "schema_version: 1\n---\nschema_version: 1\n"} {
		os.WriteFile(path, []byte(bad), 0600)
		if _, e = Load(path); e == nil || strings.Contains(e.Error(), "sensitive-value") {
			t.Fatal("unsafe validation", e)
		}
	}
}

func TestJSONAndNullConfig(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.json")
	os.WriteFile(p, []byte(`{"schemaVersion":1,"language":"en","notifications":{"conditions":{"new":false}}}`), 0600)
	c, e := Load(p)
	if e != nil || c.Language != "en" || c.Notifications.Conditions.New || !c.Notifications.Conditions.Failure {
		t.Fatal(c, e)
	}
	os.WriteFile(p, []byte("null\n"), 0600)
	if _, e = Load(p); e == nil {
		t.Fatal("null config accepted")
	}
}
