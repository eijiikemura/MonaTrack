// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"monatrack/internal/assets"
	"monatrack/internal/config"
	"monatrack/internal/history"
	"monatrack/internal/notification"
	"monatrack/internal/osv"
	"monatrack/internal/severity"
	"monatrack/internal/storage"
	"monatrack/internal/vulnerability"
	"time"
)

func catalogOptions(path string) (config.Config, error) {
	if path != "" {
		return config.Load(path)
	}
	c := config.Defaults()
	var e error
	c.DataDir, e = cliDataPath()
	return c, e
}
func runCatalog(ctx context.Context, args []string, out, errOut io.Writer) int {
	fail := func(e error) int { fmt.Fprintln(errOut, "Error:", e); return 2 }
	if len(args) < 2 {
		return fail(errors.New("Usage: monatrack assets list|add|edit|delete | sbom import|list|show|export [--config file]"))
	}
	group, operation := args[0], args[1]
	fs := flag.NewFlagSet(group, flag.ContinueOnError)
	fs.SetOutput(errOut)
	cfg := fs.String("config", "", "CLI configuration; data_dir identifies the catalog")
	id := fs.String("id", "", "asset or SBOM ID")
	name := fs.String("name", "", "display name")
	typ := fs.String("type", "other", "local-pc/windows-server/linux-server/application/other")
	description := fs.String("description", "", "description")
	disabled := fs.Bool("disabled", false, "disable asset diagnosis")
	asset := fs.String("asset", "", "asset ID")
	file := fs.String("file", "", "SPDX 2.3 JSON input")
	collection := fs.String("collection", "", "stable collection key (defaults to SBOM name)")
	output := fs.String("output", "", "new export file")
	stale := fs.Int("stale-days", 0, "freshness threshold, 1-3650 days")
	if e := fs.Parse(args[2:]); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		return fail(errors.New("unexpected_arguments"))
	}
	c, e := catalogOptions(*cfg)
	if e != nil {
		return fail(e)
	}
	ctx, stop := context.WithTimeout(ctx, 30*time.Second)
	defer stop()
	s := assets.Store{Dir: c.DataDir}
	if e = s.Ensure(ctx); e != nil {
		return fail(e)
	}
	emit := func(v any) int {
		if json.NewEncoder(out).Encode(v) != nil {
			return 2
		}
		return 0
	}
	switch group + " " + operation {
	case "assets list":
		v, e := s.Overview(ctx)
		if e != nil {
			return fail(e)
		}
		return emit(v.Summaries)
	case "assets add", "assets edit":
		if operation == "edit" && *id == "" {
			return fail(errors.New("asset_id_required"))
		}
		if operation == "add" && *id != "" {
			return fail(errors.New("asset_id_generated"))
		}
		input := assets.AssetInput{ID: *id, Name: *name, Type: *typ, Description: *description, Enabled: !*disabled}
		if operation == "edit" {
			cat, e := s.Read(ctx)
			if e != nil {
				return fail(e)
			}
			found := false
			for _, a := range cat.Assets {
				if a.ID == *id {
					input = assets.AssetInput{ID: a.ID, Name: a.Name, Type: a.Type, Description: a.Description, Enabled: a.Enabled}
					found = true
				}
			}
			if !found {
				return fail(errors.New("asset_not_found"))
			}
			fs.Visit(func(f *flag.Flag) {
				switch f.Name {
				case "name":
					input.Name = *name
				case "type":
					input.Type = *typ
				case "description":
					input.Description = *description
				case "disabled":
					input.Enabled = !*disabled
				}
			})
		}
		v, e := s.Save(ctx, input)
		if e != nil {
			return fail(e)
		}
		return emit(v)
	case "assets delete":
		if e = s.Delete(ctx, *id); e != nil {
			return fail(e)
		}
		return 0
	case "assets settings":
		if e = s.SetStaleDays(ctx, *stale); e != nil {
			return fail(e)
		}
		return 0
	case "sbom import":
		if *name == "" {
			*name = *collection
		}
		if *name == "" {
			*name = "SBOM"
		}
		if *collection == "" {
			*collection = *name
		}
		v, e := s.Import(ctx, assets.ImportRequest{AssetID: *asset, Collection: *collection, Name: *name, File: *file})
		if e != nil {
			return fail(e)
		}
		return emit(v)
	case "sbom list":
		cat, e := s.Read(ctx)
		if e != nil {
			return fail(e)
		}
		bb := []assets.SBOM{}
		for _, b := range cat.SBOMs {
			if *asset == "" || b.AssetID == *asset {
				bb = append(bb, b)
			}
		}
		return emit(bb)
	case "sbom show", "sbom export":
		_, b, e := s.Get(ctx, *id)
		if e != nil {
			return fail(e)
		}
		if operation == "show" {
			_, e = out.Write(b)
		} else {
			if *output == "" {
				return fail(errors.New("output_required"))
			}
			e = storage.Create(ctx, *output, func(w io.Writer) error { _, e := w.Write(b); return e })
		}
		if e != nil {
			return fail(errors.New("export_failed"))
		}
		return 0
	default:
		return fail(errors.New("unknown_catalog_command"))
	}
}
func runAssetCheck(ctx context.Context, r assets.CheckRequest, c config.Config, notify bool, timeout time.Duration, out, errOut io.Writer, client vulnerability.Querier, machine ...bool) int {
	jsonOut := out
	structured := len(machine) > 0 && machine[0]
	if structured {
		out = io.Discard
	}
	s := assets.Store{Dir: c.DataDir}
	if e := s.Ensure(ctx); e != nil {
		fmt.Fprintln(errOut, "Error:", e)
		return 2
	}
	parent := ctx
	ctx, stop := context.WithTimeout(ctx, timeout)
	defer stop()
	manager := notification.Manager{Store: history.Store{Dir: c.DataDir}, Notifiers: cliNotifiers(c), Conditions: c.Notifications.Conditions, Filters: notification.ChannelFilters{Slack: c.Notifications.Slack.Severity, Email: c.Notifications.Email.Severity}, Language: c.Language}

	records := []history.Record{}
	result, e := s.Check(ctx, r, client, c.HistoryLimit, func(record history.Record) int { records = append(records, record); return 0 })
	if notify {
		send, done := context.WithTimeout(parent, 65*time.Second)
		for _, o := range manager.DeliverBatch(send, records) {
			fmt.Fprintf(errOut, "Notification %s: %s (%s)\n", o.Channel, o.Status, o.ErrorCode)
			if o.Status != "sent" {
				result.Code |= 4
			}
		}
		done()
	}

	for _, item := range result.Items {
		fmt.Fprintf(out, "Asset %q (%s); SBOM %q (%s); status: %s; code: %d\n", item.Asset.Name, item.Asset.ID, item.SBOM.Name, item.SBOM.ID, item.Record.Status, item.Code)
		if item.Record.Report != nil {
			for _, p := range item.Record.Report.Results {
				if p.Package.SkipReason != "" {
					fmt.Fprintf(out, "  UNMATCHED %q: %s\n", p.Package.Name, p.Package.SkipReason)
				}
				for _, v := range p.Vulnerabilities {
					if !vulnerability.Actionable(p, v) {
						continue
					}
					fmt.Fprintf(out, "  %q %q %q %q\n", p.Package.QueryName, p.Package.Version, v.ID, v.Summary)
					fmt.Fprintln(out, "    "+severity.Text(severity.Evaluate(v, osv.Package{Name: p.Package.QueryName, Ecosystem: p.Package.Ecosystem})))
				}
			}
		}
	}
	suppressed := 0
	for _, item := range result.Items {
		if item.Record.Report != nil {
			for _, p := range item.Record.Report.Results {
				_, n := vulnerability.Count(p)
				suppressed += n
			}
		}
	}
	if suppressed > 0 {
		fmt.Fprintf(out, "Deferred/accepted findings excluded from action and alerts: %d (not resolved or safe).\n", suppressed)
	}
	fmt.Fprintln(out, "Results cover matched packages only; vulnerability checks do not refresh SBOM contents.")
	if len(result.Items) == 0 {
		fmt.Fprintln(out, "No active SBOMs were diagnosed.")
	}
	if e != nil {
		fmt.Fprintln(errOut, "Error:", e)
	}
	if structured {
		if json.NewEncoder(jsonOut).Encode(map[string]any{"schemaVersion": 1, "command": "check", "exitCode": result.Code, "result": result}) != nil {
			return 2
		}
	}
	return result.Code
}
