// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package notification

import (
	"context"
	"fmt"
	"monatrack/internal/history"
	"monatrack/internal/severity"
	"net/url"
	"strings"
	"time"
)

type Conditions struct {
	New     bool `json:"new" yaml:"new"`
	Failure bool `json:"failure" yaml:"failure"`
	Success bool `json:"success" yaml:"success"`
}

func DefaultConditions() Conditions { return Conditions{New: true, Failure: true} }

type Item struct {
	ID, Package   string
	Versions      []string
	Severity, URL string
	New           bool
}
type Message struct {
	AssetID                               string
	Groups                                []Message
	ID, Kind, Target, ErrorCode, Language string
	AssetName                             string
	At                                    time.Time
	Findings                              []Item
	Partial                               bool
	Unmatched                             int
}
type Notifier interface {
	Name() string
	Notify(context.Context, Message) Result
}
type SecretGetter func(context.Context) (string, error)
type SlackNotifier struct {
	Client *Slack
	Secret SecretGetter
}

func (n SlackNotifier) Name() string { return "slack" }
func (n SlackNotifier) Notify(ctx context.Context, m Message) Result {
	if n.Secret == nil {
		return Result{"failed", "secret_unavailable"}
	}
	v, e := n.Secret(ctx)
	if e != nil {
		return Result{"failed", "secret_unavailable"}
	}
	c := n.Client
	if c == nil {
		c = NewSlack()
	}
	title, body := m.Render(false)
	if len(body) > 2500 {
		body = string([]rune(body)[:min(800, len([]rune(body)))])
	}
	return c.send(ctx, v, body, title)
}

type DesktopNotifier struct {
	Send func(context.Context, string, string, string) error
}

func (n DesktopNotifier) Name() string { return "desktop" }
func (n DesktopNotifier) Notify(ctx context.Context, m Message) Result {
	if n.Send == nil {
		return Result{"failed", "notification_unavailable"}
	}
	title, body := m.Render(false)
	if len([]rune(body)) > 800 {
		body = string([]rune(body)[:800])
	}
	e := n.Send(ctx, title, body, m.ID)
	if e == nil {
		return Result{"sent", ""}
	}
	if ctx.Err() != nil {
		return Result{"unknown", "notification_delivery_uncertain"}
	}
	return Result{"failed", "notification_unavailable"}
}
func (m Message) Render(detailed bool) (string, string) {
	if len(m.Groups) > 0 {
		names := map[string]bool{}
		events := 0
		for _, g := range m.Groups {
			key := g.AssetID
			if key == "" {
				key = g.AssetName
			}
			if key != "" {
				names[key] = true
			}
			for _, f := range g.Findings {
				if f.New {
					events++
				}
			}
		}
		title := "MonaTrack Vulnerability Alert"
		var text strings.Builder
		if m.Language == "en" {
			fmt.Fprintf(&text, "New findings in this notification: %d\nAffected assets: %d\n", events, len(names))
		} else {
			title = "MonaTrack 脆弱性診断通知"
			fmt.Fprintf(&text, "通知対象の新規検出件数: %d\n影響する管理対象: %d\n", events, len(names))
		}
		for _, g := range m.Groups {
			_, body := g.Render(detailed)
			text.WriteString("\n")
			text.WriteString(body)
		}
		return title, text.String()
	}

	ja := m.Language != "en"
	kind := m.Kind
	title := "MonaTrack: " + kind
	count := 0
	for _, i := range m.Findings {
		if i.New {
			count++
		}
	}
	var b strings.Builder
	if m.AssetName != "" {
		fmt.Fprintf(&b, "Asset / 管理対象: %s\n", m.AssetName)
	}
	if ja {
		labels := map[string]string{"findings": "脆弱性の検出", "success": "診断成功", "failure": "診断失敗", "test": "テスト通知"}
		title = "MonaTrack: " + labels[kind]
		fmt.Fprintf(&b, "製品: MonaTrack\n診断日時: %s\n", m.At.UTC().Format(time.RFC3339))
		if detailed {
			fmt.Fprintf(&b, "診断対象: %s\n", m.Target)
		}
		fmt.Fprintf(&b, "通知対象の新規脆弱性: %d件\n", count)
		if kind == "failure" {
			fmt.Fprintf(&b, "診断エラー: %s\n", m.ErrorCode)
		}
		if kind == "test" {
			b.WriteString("これは利用者が実行したテスト通知です。\n")
		}
		if detailed {
			fmt.Fprintf(&b, "部分取得: %t / 未照合: %d件\n", m.Partial, m.Unmatched)
		}
	} else {
		fmt.Fprintf(&b, "Product: MonaTrack\nDiagnosis time: %s\n", m.At.UTC().Format(time.RFC3339))
		if detailed {
			fmt.Fprintf(&b, "Target: %s\n", m.Target)
		}
		fmt.Fprintf(&b, "New vulnerabilities in this notification: %d\n", count)
		if kind == "failure" {
			fmt.Fprintf(&b, "Diagnosis error: %s\n", m.ErrorCode)
		}
		if kind == "test" {
			b.WriteString("This is a user-requested test notification.\n")
		}
		if detailed {
			fmt.Fprintf(&b, "Partial: %t / unmatched: %d\n", m.Partial, m.Unmatched)
		}
	}
	for n, i := range m.Findings {
		if !detailed && n >= 20 {
			break
		}
		fmt.Fprintf(&b, "\n%s", i.ID)
		if detailed {
			fmt.Fprintf(&b, " | %s %s", i.Package, strings.Join(i.Versions, ", "))
		}
		if i.Severity != "" {
			fmt.Fprintf(&b, " | %s", i.Severity)
		}
		if detailed {
			fmt.Fprintf(&b, "\n%s", i.URL)
		}
		b.WriteString("\n")
	}
	if ja {
		b.WriteString("\n照合できた範囲の結果です。未検出や解消済みは安全を保証しません。\n")
	} else {
		b.WriteString("\nResults cover the matched scope only. Absence of findings does not guarantee safety.\n")
	}
	return title, b.String()
}
func makeMessage(r history.Record, changes []history.Change, language string, lookup ...assessmentLookup) Message {
	getAssessment := assessmentLookup(nil)
	if len(lookup) > 0 {
		getAssessment = lookup[0]
	}
	if getAssessment == nil {
		getAssessment = newAssessmentLookup(r)
	}
	m := Message{AssetID: r.AssetID, AssetName: r.AssetName, ID: r.ID, Kind: "findings", Target: r.Source, At: r.CompletedAt, ErrorCode: r.ErrorCode, Language: language, Partial: r.Partial}
	if r.Status == "failed" {
		m.Kind = "failure"
	}
	if r.Status == "test" {
		m.Kind = "test"
	}
	if r.Report != nil {
		for _, p := range r.Report.Results {
			if p.Package.SkipReason != "" {
				m.Unmatched++
			}
		}
	}
	for _, c := range changes {
		if c.Identity == "" {
			if strings.HasPrefix(c.EventID, "success:") {
				m.Kind = "success"
			}
			continue
		}
		item := Item{ID: c.ID, Package: c.Package, Versions: c.Versions, URL: "https://osv.dev/vulnerability/" + url.PathEscape(c.ID), New: c.State == "new"}
		item.Severity = severity.Text(getAssessment(c))
		m.Findings = append(m.Findings, item)
	}
	return m
}
