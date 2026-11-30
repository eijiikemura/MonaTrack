// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	app "monatrack"
	"monatrack/internal/assets"
	"monatrack/internal/config"
	"monatrack/internal/history"
	"monatrack/internal/notification"
	"monatrack/internal/osv"
	"monatrack/internal/sbom"
	"monatrack/internal/scanner"
	"monatrack/internal/severity"
	"monatrack/internal/storage"
	"monatrack/internal/triage"
	"monatrack/internal/vulnerability"
	"path/filepath"
	"time"
)

var Version = app.Version

const usage = "Usage: monatrack doctor [--json] | monatrack history list|show | monatrack scan --system --output <new-file> [--register] [--json] | monatrack check --system [--json] | monatrack scan --target <folder> --output <new-file> | monatrack check --sbom <file> [--timeout 2m] [--config <yaml-or-json>] [--notify] | monatrack check --asset <id> | monatrack check --all | monatrack assets list|add|edit|delete | monatrack sbom import|list|show|export | monatrack findings list|set|history | monatrack version"

func Run(ctx context.Context, args []string, out, errOut io.Writer, client vulnerability.Querier) int {
	fail := func(err error) int { fmt.Fprintln(errOut, "Error:", err); return 2 }
	if len(args) == 1 && args[0] == "version" {
		fmt.Fprintln(out, "MonaTrack", Version)
		return 0
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "help") {
		fmt.Fprintln(out, usage)
		return 0
	}
	if len(args) > 0 && args[0] == "doctor" {
		return runDoctor(args[1:], out, errOut)
	}
	if len(args) > 0 && args[0] == "history" {
		return runHistory(ctx, args[1:], out, errOut)
	}
	if len(args) > 0 && args[0] == "findings" {
		return runFindings(ctx, args[1:], out, errOut)
	}
	if len(args) > 0 && (args[0] == "assets" || args[0] == "sbom") {
		return runCatalog(ctx, args, out, errOut)
	}
	if len(args) > 0 && args[0] == "scan" {
		return runScan(ctx, args[1:], out, errOut)
	}
	if len(args) == 0 || args[0] != "check" {
		return fail(fmt.Errorf("%s", usage))
	}
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(errOut)
	system := fs.Bool("system", false, "collect local Windows/Linux inventory, save it, and diagnose using OSV.dev")
	machine := fs.Bool("json", false, "write one structured diagnosis result to stdout")
	maxPackages := fs.Int("max-packages", scanner.DefaultMaxSystemPackages, "system inventory limit (1-4999)")
	assetID := fs.String("asset", "", "diagnose active SBOMs for one asset")
	sbomID := fs.String("sbom-id", "", "diagnose one registered SBOM")
	all := fs.Bool("all", false, "diagnose all enabled assets")
	path := fs.String("sbom", "", "SPDX 2.3 JSON file (matching package identifiers are sent to OSV.dev)")
	configPath := fs.String("config", "", "strict YAML/JSON configuration; secrets are env/file references")
	notify := fs.Bool("notify", false, "send configured notifications after saving diagnosis history")
	timeout := fs.Duration("timeout", 2*time.Minute, "total diagnosis timeout")
	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	invalidLimit := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "max-packages" && !*system {
			invalidLimit = true
		}
	})
	if invalidLimit {
		return fail(fmt.Errorf("--max-packages requires --system"))
	}
	selectors := 0
	if *system {
		selectors++
	}
	if *path != "" {
		selectors++
	}
	if *assetID != "" {
		selectors++
	}
	if *sbomID != "" {
		selectors++
	}
	if *all {
		selectors++
	}
	if selectors != 1 || fs.NArg() != 0 || *timeout <= 0 {
		return fail(fmt.Errorf("%s", usage))
	}
	var options *config.Config
	if *configPath != "" {
		c, e := config.Load(*configPath)
		if e != nil {
			return fail(e)
		}
		options = &c
	}
	if *notify && options == nil {
		c := config.Defaults()
		p, e := cliDataPath()
		if e != nil {
			return fail(fmt.Errorf("data_path_failed"))
		}
		c.DataDir = p
		options = &c
	}
	if *system || *assetID != "" || *sbomID != "" || *all {
		if options == nil {
			c, e := catalogOptions("")
			if e != nil {
				return fail(e)
			}
			options = &c
		}
		if *system {
			return checkSystem(ctx, *options, *notify, *machine, *timeout, *maxPackages, out, errOut, client)
		}
		return runAssetCheck(ctx, assets.CheckRequest{AssetID: *assetID, SBOMID: *sbomID, All: *all, AllowNetwork: true}, *options, *notify, *timeout, out, errOut, client, *machine)
	}
	if options != nil {
		probe, stop := context.WithTimeout(ctx, 3*time.Second)
		_, e := (history.Store{Dir: options.DataDir}).Read(probe)
		stop()
		if e != nil {
			return fail(fmt.Errorf("history_load_failed"))
		}
	}
	jsonOut := out
	if *machine {
		out = io.Discard
	}
	parentCtx := ctx
	started := time.Now().UTC()
	source, _ := filepath.Abs(*path)
	record := history.Record{Source: source, Scope: history.Scope("sbom", source, nil, 0, 0), StartedAt: started}
	finish := func(status string, report *vulnerability.Report, data []byte, code int) (finalCode int) {
		defer func() {
			if *machine {
				if json.NewEncoder(jsonOut).Encode(map[string]any{"schemaVersion": 1, "command": "check", "exitCode": finalCode, "record": record}) != nil {
					finalCode = 2
				}
			}
		}()
		record.Status = status
		record.CompletedAt = time.Now().UTC()
		record.Report = report
		if status == "failed" {
			record.ErrorCode = "check_failed"
		}
		if status == "completed" {
			var header struct {
				Comment string `json:"comment"`
			}
			if json.Unmarshal(data, &header) == nil {
				var meta struct {
					Scan struct {
						Status string `json:"status"`
					} `json:"monatrack_scan"`
				}
				if json.Unmarshal([]byte(header.Comment), &meta) == nil && meta.Scan.Status != "" && meta.Scan.Status != "complete" {
					record.Partial = true
				}
			}
		}
		if record.Partial && code == 0 {
			code = 3
		}
		if options == nil {
			return code
		}
		store := history.Store{Dir: options.DataDir}
		saveCtx, stop := context.WithTimeout(parentCtx, 5*time.Second)
		saved, e := store.Commit(saveCtx, record, data, options.HistoryLimit)
		stop()
		if e != nil {
			return fail(fmt.Errorf("history_save_failed"))
		}
		record = saved
		if record.SBOMID != "" {
			if e := (assets.Store{Dir: options.DataDir}).Remember(parentCtx, saved); e != nil {
				return fail(e)
			}
		}
		if *notify {
			manager := notification.Manager{Store: store, Notifiers: cliNotifiers(*options), Conditions: options.Notifications.Conditions, Filters: notification.ChannelFilters{Slack: options.Notifications.Slack.Severity, Email: options.Notifications.Email.Severity}, Language: options.Language}
			sendCtx, cancel := context.WithTimeout(parentCtx, 65*time.Second)
			outcomes := manager.Deliver(sendCtx, saved)
			cancel()
			for _, o := range outcomes {
				fmt.Fprintf(errOut, "Notification %s: %s (%s)\n", o.Channel, o.Status, o.ErrorCode)
				if o.Status != "sent" {
					code |= 4
				}
			}
		}
		cleanup, stop := context.WithTimeout(parentCtx, time.Second)
		store.Prune(cleanup)
		stop()
		return code
	}
	diagnoseFail := func() int {
		fmt.Fprintln(errOut, "Error: check_failed")
		status := "failed"
		if parentCtx.Err() != nil {
			status = "cancelled"
		}
		return finish(status, nil, nil, 2)
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	data, readErr := storage.ReadRegular(*path, sbom.MaxSize)
	if readErr != nil {
		return diagnoseFail()
	}
	packages, err := sbom.ReadSPDX(bytes.NewReader(data))
	if err != nil {
		return diagnoseFail()
	}
	if options != nil {
		catalog := assets.Store{Dir: options.DataDir}
		if e := catalog.Ensure(ctx); e != nil {
			return diagnoseFail()
		}
		linked, release, e := catalog.PrepareCurrent(ctx, assets.ImportRequest{AssetID: assets.LocalID, Collection: "legacy:" + record.Scope, Name: source}, data, record.Scope)
		if e != nil {
			return diagnoseFail()
		}
		defer release()
		record.AssetID = linked.AssetID
		record.SBOMID = linked.ID
		if c, e := catalog.Read(ctx); e == nil {
			for _, a := range c.Assets {
				if a.ID == assets.LocalID {
					record.AssetName = a.Name
				}
			}
		}

	}

	ruleDir := ""
	if options != nil {
		ruleDir = options.DataDir
	} else {
		var e error
		ruleDir, e = cliDataPath()
		if e != nil {
			return fail(fmt.Errorf("data_path_failed"))
		}
	}
	rules, ruleErr := (triage.Store{Dir: ruleDir}).Read(ctx)
	if ruleErr != nil {
		return fail(ruleErr)
	}
	report, err := vulnerability.Check(ctx, packages, client)
	if err != nil {
		return diagnoseFail()
	}
	report = rules.Annotate(assets.LocalID, report)
	matched, skipped, findings := 0, 0, 0
	suppressed := 0
	fmt.Fprintln(out, "MonaTrack", Version)
	fmt.Fprintln(out, "Completed (UTC):", report.CompletedAt.Format(time.RFC3339))
	for _, r := range report.Results {
		p := r.Package
		if p.SkipReason != "" {
			skipped++
			fmt.Fprintf(out, "UNMATCHED %q %q: %s\n", p.Name, p.Version, p.SkipReason)
			continue
		}
		matched++
		fmt.Fprintf(out, "CHECKED %q %q (%s): %d actionable known vulnerabilities\n", p.QueryName, p.Version, p.Ecosystem, func() int { a, _ := vulnerability.Count(r); return a }())
		for _, v := range r.Vulnerabilities {
			if !vulnerability.Actionable(r, v) {
				suppressed++
				continue
			}
			findings++
			fmt.Fprintf(out, "  %q %q | %s\n", v.ID, v.Summary, severity.Text(severity.Evaluate(v, osv.Package{Name: p.QueryName, Ecosystem: p.Ecosystem})))
		}
	}
	fmt.Fprintf(out, "Packages: %d; matched: %d; unmatched: %d; findings (package/ID): %d\n", len(packages), matched, skipped, findings)
	if suppressed > 0 {
		fmt.Fprintf(out, "Deferred/accepted findings excluded from action and alerts: %d (not resolved or safe).\n", suppressed)
	}
	if findings > 0 {
		return finish("completed", &report, data, 1)
	}
	if matched == 0 {
		fmt.Fprintln(out, "No packages could be matched. Diagnosis is incomplete.")
		return finish("completed", &report, data, 3)
	}
	fmt.Fprintln(out, "No actionable known vulnerabilities within the matched scope (held findings excluded). This does not guarantee safety.")
	if skipped > 0 {
		return finish("completed", &report, data, 3)
	}
	return finish("completed", &report, data, 0)
}
