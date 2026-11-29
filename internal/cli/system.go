// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	spdxjson "github.com/spdx/tools-golang/json"
	"io"
	"monatrack/internal/assets"
	"monatrack/internal/config"
	"monatrack/internal/history"
	"monatrack/internal/scanner"
	"monatrack/internal/vulnerability"
	"time"
)

func checkSystem(ctx context.Context, c config.Config, notify, machine bool, timeout time.Duration, max int, out, errOut io.Writer, client vulnerability.Querier) int {
	ctx, stop := context.WithTimeout(ctx, timeout)
	defer stop()
	fail := func(e error) int { fmt.Fprintln(errOut, "Error:", e); return 2 }
	r, e := scanner.ScanSystem(ctx, scanner.SystemOptions{MaxPackages: max})
	if e != nil {
		return fail(e)
	}
	var b bytes.Buffer
	if e = spdxjson.Write(r.Document, &b); e != nil {
		return fail(e)
	}
	s := assets.Store{Dir: c.DataDir}
	if e = s.Ensure(ctx); e != nil {
		return fail(e)
	}
	saved, e := s.RegisterCurrent(ctx, assets.ImportRequest{AssetID: assets.LocalID, Collection: assets.SystemCollection(r.Coverage.OS), Name: "System inventory (" + r.Coverage.OS + ")"}, b.Bytes(), assets.SystemScope(assets.LocalID, r.Coverage.OS))
	if e != nil {
		return fail(e)
	}
	return runAssetCheck(ctx, assets.CheckRequest{SBOMID: saved.ID, AllowNetwork: true}, c, notify, timeout, out, errOut, client, machine)
}

func runDoctor(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(errOut)
	machine := fs.Bool("json", false, "structured platform capabilities (no network)")
	if e := fs.Parse(args); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		return 2
	}
	c := scanner.SystemSupport()
	if *machine {
		if json.NewEncoder(out).Encode(c) != nil {
			return 2
		}
		return 0
	}
	fmt.Fprintf(out, "MonaTrack %s; %s/%s; system inventory supported: %t\n", Version, c.OS, c.Architecture, c.Supported)
	for _, s := range c.Collectors {
		fmt.Fprintln(out, "Collector:", s)
	}
	for _, s := range c.Limitations {
		fmt.Fprintln(out, s)
	}
	return 0
}
func runHistory(ctx context.Context, args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(errOut, "Usage: monatrack history list|show [--id id] [--config file] [--json]")
		return 2
	}
	if args[0] != "list" && args[0] != "show" {
		return 2
	}
	fs := flag.NewFlagSet("history", flag.ContinueOnError)
	fs.SetOutput(errOut)
	cfg := fs.String("config", "", "configuration file")
	id := fs.String("id", "", "diagnosis ID")
	machine := fs.Bool("json", false, "structured history")
	if e := fs.Parse(args[1:]); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 || (args[0] == "show" && *id == "") || (args[0] == "list" && *id != "") {
		return 2
	}
	c, e := catalogOptions(*cfg)
	if e != nil {
		fmt.Fprintln(errOut, "Error:", e)
		return 2
	}
	ctx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	db, e := (history.Store{Dir: c.DataDir}).Read(ctx)
	if e != nil {
		fmt.Fprintln(errOut, "Error: history_load_failed")
		return 2
	}
	if args[0] == "show" {
		for _, r := range db.Records {
			if r.ID == *id {
				if json.NewEncoder(out).Encode(r) != nil {
					return 2
				}
				return 0
			}
		}
		fmt.Fprintln(errOut, "Error: history_not_found")
		return 2
	}
	if *machine {
		if json.NewEncoder(out).Encode(db.Records) != nil {
			return 2
		}
		return 0
	}
	for _, r := range db.Records {
		fmt.Fprintf(out, "%s\t%s\t%s\tasset=%q\tsource=%q\tpartial=%t\n", r.ID, r.CompletedAt.Format(time.RFC3339), r.Status, r.AssetID, r.Source, r.Partial)
	}
	return 0
}
