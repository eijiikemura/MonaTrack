// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type SMTPConfig struct {
	Host       string   `json:"host" yaml:"host"`
	Port       int      `json:"port" yaml:"port"`
	Encryption string   `json:"encryption" yaml:"encryption"`
	Auth       string   `json:"auth" yaml:"auth"`
	Username   string   `json:"username" yaml:"username"`
	From       string   `json:"from" yaml:"from"`
	FromName   string   `json:"fromName" yaml:"from_name"`
	To         []string `json:"to" yaml:"to"`
}

func safeHeader(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) })
}
func address(s string) bool {
	a, e := mail.ParseAddress(s)
	if e != nil || a.Address != s || !safeHeader(s) || !strings.Contains(s, "@") {
		return false
	}
	for _, r := range s {
		if r > 127 {
			return false
		}
	}
	return len(s) <= 254
}
func (c SMTPConfig) Validate() error {
	if c.Host == "" || len(c.Host) > 253 || strings.ContainsAny(c.Host, " /\\\t\r\n:@") && net.ParseIP(c.Host) == nil || !safeHeader(c.Host) || c.Port < 1 || c.Port > 65535 || (c.Encryption != "starttls" && c.Encryption != "tls") || (c.Auth != "none" && c.Auth != "plain" && c.Auth != "login") || !safeHeader(c.Username) || len(c.Username) > 1024 || !safeHeader(c.FromName) || len(c.FromName) > 200 || !address(c.From) || len(c.To) < 1 || len(c.To) > 100 {
		return errors.New("smtp_invalid")
	}
	if c.Auth != "none" && strings.TrimSpace(c.Username) == "" {
		return errors.New("smtp_invalid")
	}
	seen := map[string]bool{}
	for _, s := range c.To {
		if !address(s) || seen[s] {
			return errors.New("smtp_invalid")
		}
		seen[s] = true
	}
	return nil
}

type EmailNotifier struct {
	Config   SMTPConfig
	Password SecretGetter
	roots    *x509.CertPool
	dial     func(context.Context, string, string) (net.Conn, error)
}

func (n EmailNotifier) Name() string { return "email" }
func (n EmailNotifier) Notify(ctx context.Context, m Message) Result {
	c := n.Config
	if c.Validate() != nil {
		return Result{"failed", "smtp_invalid"}
	}
	password := ""
	if c.Auth != "none" {
		if n.Password == nil {
			return Result{"failed", "secret_unavailable"}
		}
		var e error
		password, e = n.Password(ctx)
		if e != nil || password == "" {
			return Result{"failed", "secret_unavailable"}
		}
	}
	data, e := BuildEmail(c, m)
	if e != nil {
		return Result{"failed", "smtp_invalid"}
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	dial := n.dial
	if dial == nil {
		d := &net.Dialer{Timeout: 10 * time.Second}
		dial = d.DialContext
	}
	conn, e := dial(ctx, "tcp", net.JoinHostPort(c.Host, strconv.Itoa(c.Port)))
	if e != nil {
		return Result{"failed", "smtp_connect_failed"}
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		conn.SetDeadline(deadline)
	}
	rawConn := conn
	stop := context.AfterFunc(ctx, func() { rawConn.Close() })
	defer stop()
	cfg := &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12, RootCAs: n.roots}
	if c.Encryption == "tls" {
		secured := tls.Client(conn, cfg)
		if secured.HandshakeContext(ctx) != nil {
			return Result{"failed", "smtp_tls_failed"}
		}
		conn = secured
	}
	client, e := smtp.NewClient(conn, c.Host)
	if e != nil {
		return Result{"failed", "smtp_connect_failed"}
	}
	defer client.Close()
	if c.Encryption == "starttls" {
		ok, _ := client.Extension("STARTTLS")
		if !ok || client.StartTLS(cfg) != nil {
			return Result{"failed", "smtp_tls_failed"}
		}
	}
	state, ok := client.TLSConnectionState()
	if !ok || !state.HandshakeComplete {
		return Result{"failed", "smtp_tls_failed"}
	}
	if c.Auth != "none" {
		var auth smtp.Auth = smtp.PlainAuth("", c.Username, password, c.Host)
		if c.Auth == "login" {
			auth = &loginAuth{username: c.Username, password: password}
		}
		if client.Auth(auth) != nil {
			return Result{"failed", "smtp_auth_failed"}
		}
	}
	if client.Mail(c.From) != nil {
		return Result{"failed", "smtp_rejected"}
	}
	for _, to := range c.To {
		if client.Rcpt(to) != nil {
			return Result{"failed", "smtp_rejected"}
		}
	}
	writer, e := client.Data()
	if e != nil {
		return Result{"failed", "smtp_rejected"}
	}
	if _, e = writer.Write(data); e != nil {
		return Result{"unknown", "notification_delivery_uncertain"}
	}
	if e = writer.Close(); e != nil {
		var response *textproto.Error
		if errors.As(e, &response) && response.Code >= 400 && response.Code <= 599 {
			return Result{"failed", "smtp_rejected"}
		}
		return Result{"unknown", "notification_delivery_uncertain"}
	}
	// The message was accepted; a later QUIT/network failure does not revoke it.
	client.Quit()
	return Result{"sent", ""}
}
func BuildEmail(c SMTPConfig, m Message) ([]byte, error) {
	if c.Validate() != nil {
		return nil, errors.New("smtp_invalid")
	}
	title, body := m.Render(true)
	if !safeHeader(title) {
		return nil, errors.New("smtp_invalid")
	}
	var b bytes.Buffer
	from := (&mail.Address{Name: c.FromName, Address: c.From}).String()
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@monatrack.local>\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n", from, strings.Join(c.To, ",\r\n "), mime.QEncoding.Encode("UTF-8", title), m.At.UTC().Format(time.RFC1123Z), base64.RawURLEncoding.EncodeToString([]byte(m.ID)))
	w := quotedprintable.NewWriter(&b)
	_, e := w.Write([]byte(body))
	if e != nil {
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	if b.Len() > 8<<20 {
		return nil, errors.New("smtp_message_too_large")
	}
	return b.Bytes(), nil
}

type loginAuth struct {
	username, password string
	step               int
}

func (a *loginAuth) Start(s *smtp.ServerInfo) (string, []byte, error) {
	if !s.TLS {
		return "", nil, errors.New("smtp_tls_failed")
	}
	a.step = 0
	return "LOGIN", nil, nil
}
func (a *loginAuth) Next(_ []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	a.step++
	switch a.step {
	case 1:
		return []byte(a.username), nil
	case 2:
		return []byte(a.password), nil
	}
	return nil, errors.New("smtp_auth_failed")
}
