// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"monatrack/internal/assets"
	"monatrack/internal/triage"
	"time"
)

func runFindings(ctx context.Context, args []string, out, errOut io.Writer) int {
	fail := func(e error) int { fmt.Fprintln(errOut, "Error:", e); return 2 }
	if len(args) > 0 && (args[0] == "--help" || args[0] == "help") {
		fmt.Fprintln(out, "Usage: monatrack findings list|set|history [--asset <id>] [--config <file>]\nSet: --ecosystem <name> --package <name> --version <version> --vuln <id> --status open|in_progress|deferred|accepted_risk [--reason <text>]")
		return 0
	}
	if len(args) > 0 && args[0] != "list" && args[0] != "set" && args[0] != "history" {
		fmt.Fprintln(errOut, "Error: unknown_findings_command")
		return 2
	}
	if len(args) < 1 {
		fmt.Fprintln(errOut, "Usage: monatrack findings list|set|history --config <file>")
		return 2
	}
	fs := flag.NewFlagSet("findings", flag.ContinueOnError)
	fs.SetOutput(errOut)
	cfg := fs.String("config", "", "CLI configuration")
	asset := fs.String("asset", "local", "asset ID")
	ecosystem := fs.String("ecosystem", "", "OSV ecosystem, e.g. npm or PyPI")
	name := fs.String("package", "", "package name")
	version := fs.String("version", "", "exact version")
	id := fs.String("vuln", "", "vulnerability ID")
	status := fs.String("status", "", "open/in_progress/deferred/accepted_risk")
	reason := fs.String("reason", "", "reason; required for deferred/accepted_risk")
	if e := fs.Parse(args[1:]); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		return 2
	}
	c, e := catalogOptions(*cfg)
	if e != nil {
		return fail(e)
	}
	ctx, stop := context.WithTimeout(ctx, 30*time.Second)
	defer stop()
	store := assets.Store{Dir: c.DataDir}
	if e = store.Ensure(ctx); e != nil {
		return fail(e)
	}
	emit := func(v any) int {
		if json.NewEncoder(out).Encode(v) != nil {
			return 2
		}
		return 0
	}
	switch args[0] {
	case "set":
		v, e := store.SetFindingStatus(ctx, triage.Request{AssetID: *asset, Ecosystem: *ecosystem, Package: *name, Version: *version, VulnerabilityID: *id, Status: *status, Reason: *reason})
		if e != nil {
			return fail(e)
		}
		return emit(v)
	case "list", "history":
		db, e := (triage.Store{Dir: c.DataDir}).Read(ctx)
		if e != nil {
			return fail(e)
		}
		if args[0] == "history" {
			items := []triage.Change{}
			for _, h := range db.History {
				if h.Decision.AssetID == *asset {
					items = append(items, h)
				}
			}
			return emit(items)
		}
		items := []triage.Decision{}
		for _, d := range db.Decisions {
			if d.AssetID == *asset {
				items = append(items, d)
			}
		}
		return emit(items)
	default:
		fmt.Fprintln(errOut, "Error: unknown_findings_command")
		return 2
	}
}
