// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"fmt"
	"io"
	"math/big"
	"mime/quotedprintable"
	"monatrack/internal/history"
	"net"
	"net/http"
	"net/mail"
	"net/textproto"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func validSMTP() SMTPConfig {
	return SMTPConfig{Host: "localhost", Port: 587, Encryption: "starttls", Auth: "none", From: "sender@example.test", FromName: "MonaTrack通知", To: []string{"a@example.test", "b@example.test"}}
}
func TestSMTPValidationAndBody(t *testing.T) {
	c := validSMTP()
	if e := c.Validate(); e != nil {
		t.Fatal(e)
	}
	for _, mutate := range []func(*SMTPConfig){func(c *SMTPConfig) { c.Host = "host\r\nAUTH" }, func(c *SMTPConfig) { c.Host = "https://smtp.test" }, func(c *SMTPConfig) { c.Port = 0 }, func(c *SMTPConfig) { c.Encryption = "none" }, func(c *SMTPConfig) { c.Auth = "oauth" }, func(c *SMTPConfig) { c.Auth = "plain" }, func(c *SMTPConfig) { c.From = "a@example.test\r\nBcc: x@y.test" }, func(c *SMTPConfig) { c.FromName = "bad\nBcc:" }, func(c *SMTPConfig) { c.To = []string{"Alice <a@example.test>"} }, func(c *SMTPConfig) { c.To = []string{"broken"} }, func(c *SMTPConfig) { c.To = []string{"a@example.test", "a@example.test"} }} {
		bad := validSMTP()
		mutate(&bad)
		if bad.Validate() == nil {
			t.Fatal("accepted invalid config")
		}
	}
	for _, lang := range []string{"ja", "en"} {
		m := Message{ID: "test", Kind: "findings", Language: lang, At: time.Now(), Target: "/srv/app", Findings: []Item{{ID: "GHSA-test", Package: "demo", Versions: []string{"1.0"}, Severity: "CVSS_V3: vector", URL: "https://osv.dev/vulnerability/GHSA-test", New: true}}}
		data, e := BuildEmail(c, m)
		if e != nil {
			t.Fatal(e)
		}
		msg, e := mail.ReadMessage(strings.NewReader(string(data)))
		if e != nil {
			t.Fatal(e)
		}
		body, e := io.ReadAll(quotedprintable.NewReader(msg.Body))
		if e != nil {
			t.Fatal(e)
		}
		for _, part := range []string{"MonaTrack", "/srv/app", "GHSA-test", "demo 1.0", "CVSS_V3", "https://osv.dev"} {
			if !strings.Contains(string(body), part) {
				t.Fatal("missing message field", part)
			}
		}
		to, e := mail.ParseAddressList(msg.Header.Get("To"))
		if e != nil || len(to) != 2 {
			t.Fatal("recipients", e)
		}
	}
}

type smtpFixture struct {
	config     SMTPConfig
	roots      *x509.CertPool
	done       chan struct{}
	mu         sync.Mutex
	auth, data bool
	recipients int
	message    []byte
}

func smtpServer(t *testing.T, encryption, auth string, rejectRecipient, noAck, noStartTLS bool) *smtpFixture {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"}, DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
	der, e := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
	roots := x509.NewCertPool()
	parsed, _ := x509.ParseCertificate(der)
	roots.AddCert(parsed)
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	n, _ := strconv.Atoi(port)
	f := &smtpFixture{config: validSMTP(), roots: roots, done: make(chan struct{})}
	f.config.Host = "127.0.0.1"
	f.config.Port = n
	f.config.Encryption = encryption
	f.config.Auth = auth
	if auth != "none" {
		f.config.Username = "user"
	}
	go func() {
		defer close(f.done)
		conn, e := listener.Accept()
		if e != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		secure := encryption == "tls"
		if secure {
			tc := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
			if tc.Handshake() != nil {
				return
			}
			conn = tc
		}
		p := textproto.NewConn(conn)
		p.PrintfLine("220 localhost SMTP test")
		for {
			line, e := p.ReadLine()
			if e != nil {
				return
			}
			parts := strings.SplitN(line, " ", 2)
			switch strings.ToUpper(parts[0]) {
			case "EHLO", "HELO":
				p.PrintfLine("250-localhost")
				if !secure && !noStartTLS {
					p.PrintfLine("250-STARTTLS")
				}
				if secure {
					p.PrintfLine("250-AUTH PLAIN LOGIN")
				}
				p.PrintfLine("250 OK")
			case "STARTTLS":
				p.PrintfLine("220 ready")
				tc := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
				if tc.Handshake() != nil {
					return
				}
				conn = tc
				p = textproto.NewConn(conn)
				secure = true
			case "AUTH":
				if !secure {
					t.Error("authentication sent without TLS")
					return
				}
				tokens := strings.Split(line, " ")
				if len(tokens) < 2 {
					return
				}
				ok := false
				if tokens[1] == "PLAIN" && len(tokens) == 3 {
					decoded, _ := base64.StdEncoding.DecodeString(tokens[2])
					ok = string(decoded) == "\x00user\x00password-test"
				} else if tokens[1] == "LOGIN" {
					p.PrintfLine("334 VXNlcm5hbWU6")
					u, _ := p.ReadLine()
					p.PrintfLine("334 UGFzc3dvcmQ6")
					pw, _ := p.ReadLine()
					ok = u == base64.StdEncoding.EncodeToString([]byte("user")) && pw == base64.StdEncoding.EncodeToString([]byte("password-test"))
				}
				if !ok {
					p.PrintfLine("535 rejected")
					return
				}
				f.mu.Lock()
				f.auth = true
				f.mu.Unlock()
				p.PrintfLine("235 authenticated")
			case "MAIL":
				p.PrintfLine("250 accepted")
			case "RCPT":
				f.mu.Lock()
				f.recipients++
				count := f.recipients
				f.mu.Unlock()
				if rejectRecipient && count == 2 {
					p.PrintfLine("550 refused")
				} else {
					p.PrintfLine("250 accepted")
				}
			case "DATA":
				p.PrintfLine("354 send")
				message, e := p.ReadDotBytes()
				if e != nil {
					return
				}
				f.mu.Lock()
				f.data = true
				f.message = message
				f.mu.Unlock()
				if noAck {
					return
				}
				p.PrintfLine("250 queued")
			case "QUIT":
				p.PrintfLine("221 goodbye")
				return
			default:
				p.PrintfLine("250 OK")
			}
		}
	}()
	t.Cleanup(func() {
		listener.Close()
		select {
		case <-f.done:
		case <-time.After(6 * time.Second):
			t.Error("SMTP fixture did not stop")
		}
	})
	return f
}
func TestSMTPEncryptedAuthenticationAndRelay(t *testing.T) {
	for _, mode := range []string{"starttls", "tls"} {
		for _, auth := range []string{"none", "plain", "login"} {
			t.Run(mode+auth, func(t *testing.T) {
				f := smtpServer(t, mode, auth, false, false, false)
				n := EmailNotifier{Config: f.config, roots: f.roots, Password: func(context.Context) (string, error) {
					if auth == "none" {
						t.Error("relay requested a password")
					}
					return "password-test", nil
				}}
				r := n.Notify(context.Background(), Message{ID: "test", Kind: "test", At: time.Now()})
				if r.Status != "sent" {
					t.Fatal(r)
				}
				<-f.done
				f.mu.Lock()
				defer f.mu.Unlock()
				if f.recipients != 2 || !f.data || f.auth != (auth != "none") {
					t.Fatal("SMTP flow", f.recipients, f.data, f.auth)
				}
			})
		}
	}
}
func TestSMTPCertificateStartTLSRecipientAndUnknown(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		trust, reject, noAck, noTLS bool
		status, code                string
	}{{"untrusted", false, false, false, false, "failed", "smtp_tls_failed"}, {"missing STARTTLS", true, false, false, true, "failed", "smtp_tls_failed"}, {"recipient rejection", true, true, false, false, "failed", "smtp_rejected"}, {"lost acknowledgement", true, false, true, false, "unknown", "notification_delivery_uncertain"}} {
		t.Run(tc.name, func(t *testing.T) {
			f := smtpServer(t, "starttls", "none", tc.reject, tc.noAck, tc.noTLS)
			n := EmailNotifier{Config: f.config}
			if tc.trust {
				n.roots = f.roots
			}
			r := n.Notify(context.Background(), Message{ID: "test", Kind: "test", At: time.Now()})
			if r.Status != tc.status || r.ErrorCode != tc.code {
				t.Fatal(r)
			}
			<-f.done
			f.mu.Lock()
			defer f.mu.Unlock()
			if tc.reject && f.data {
				t.Fatal("DATA sent after recipient rejection")
			}
			if !tc.trust && f.auth {
				t.Fatal("credentials disclosed")
			}
		})
	}
}

func TestSMTPTimeoutDoesNotExposeSecrets(t *testing.T) {
	c := validSMTP()
	c.Auth = "plain"
	c.Username = "user"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	n := EmailNotifier{Config: c, Password: func(context.Context) (string, error) { return "DO-NOT-LOG-ME", nil }, dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		<-ctx.Done()
		return nil, fmt.Errorf("DO-NOT-LOG-ME")
	}}
	r := n.Notify(ctx, Message{ID: "test", Kind: "test", At: time.Now()})
	if r.Status != "failed" || strings.Contains(r.ErrorCode, "DO-NOT-LOG-ME") {
		t.Fatal(r)
	}
}
func TestActualSMTPAndMockSlackPartialFailure(t *testing.T) {
	f := smtpServer(t, "tls", "none", false, false, false)
	s := SlackNotifier{Client: &Slack{HTTP: &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader("sensitive-provider-response"))}, nil
	})}}, Secret: func(context.Context) (string, error) {
		return "https://hooks.slack.com/services/TEST/ONLY/NOTREAL", nil
	}}
	store := history.Store{Dir: t.TempDir()}
	r := commitDiagnosis(t, store, "completed")
	manager := Manager{Store: store, Notifiers: []Notifier{s, EmailNotifier{Config: f.config, roots: f.roots}}, Conditions: DefaultConditions()}
	out := manager.Deliver(context.Background(), *r)
	if len(out) != 2 || out[0].Status != "failed" || out[1].Status != "sent" {
		t.Fatal(out)
	}
	db, e := store.Read(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	failed, sent := 0, 0
	for _, d := range db.Records[0].Notifications {
		if d.Channel == "slack" && d.Status == "failed" {
			failed++
		}
		if d.Channel == "email" && d.Status == "sent" {
			sent++
		}
	}
	if failed != 2 || sent != 2 {
		t.Fatal("partial delivery state", failed, sent)
	}
}
