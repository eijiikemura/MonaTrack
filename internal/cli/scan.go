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
	"monatrack/internal/assets"
	"os"
	"strings"
	"time"

	spdxjson "github.com/spdx/tools-golang/json"
	"monatrack/internal/scanner"
	"monatrack/internal/storage"
)

// directoryFlags preserves spaces and commas in literal directory names.
type directoryFlags []string

func (d *directoryFlags) String() string         { return strings.Join(*d, ", ") }
func (d *directoryFlags) Set(value string) error { *d = append(*d, value); return nil }

func runScan(ctx context.Context, args []string, out, errOut io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(errOut, "Error:", err); return 2 }
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(errOut)
	var excluded directoryFlags
	fs.Var(&excluded, "exclude", "directory relative to target to exclude (repeatable; no globs)")
	system := fs.Bool("system", false, "collect installed software on Windows/Linux (offline)")
	register := fs.Bool("register", false, "save a new SBOM generation in the asset catalog")
	configPath := fs.String("config", "", "configuration file for the asset catalog")
	assetID := fs.String("asset", assets.LocalID, "destination asset for --register")
	machine := fs.Bool("json", false, "write one JSON result to stdout")
	maxPackages := fs.Int("max-packages", scanner.DefaultMaxSystemPackages, "system inventory package limit (1-4999)")
	target := fs.String("target", "", "explicit folder to scan offline")
	output := fs.String("output", "", "new SPDX 2.3 JSON output file (existing files are never replaced)")
	timeout := fs.Duration("timeout", 5*time.Minute, "total scan timeout")
	names := fs.String("extractors", scanner.DefaultExtractors, "comma-separated supported folder extractors")
	maxSize := fs.Int64("max-file-size", scanner.DefaultMaxFileSize, "maximum selected file size in bytes")
	maxInodes := fs.Int("max-inodes", scanner.DefaultMaxInodes, "maximum visited filesystem entries")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if (*system == (*target != "")) || (*output == "" && !*register) || fs.NArg() != 0 || *timeout <= 0 || *maxSize <= 0 || *maxInodes <= 0 {
		return fail(fmt.Errorf("scan requires exactly one of --system/--target, --output or --register, and positive limits"))
	}
	invalidRegistration := false
	fs.Visit(func(f *flag.Flag) {
		if !*register && (f.Name == "asset" || f.Name == "config") {
			invalidRegistration = true
		}
		if !*system && f.Name == "max-packages" {
			invalidRegistration = true
		}
	})
	if invalidRegistration {
		return fail(fmt.Errorf("--asset/--config require --register; --max-packages requires --system"))
	}
	if *system {
		invalid := false
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "exclude" || f.Name == "extractors" || f.Name == "max-file-size" || f.Name == "max-inodes" {
				invalid = true
			}
		})
		if invalid {
			return fail(fmt.Errorf("folder options cannot be used with --system"))
		}
	}
	if *output != "" {
		if _, err := os.Lstat(*output); err == nil {
			return fail(fmt.Errorf("output already exists: %q", *output))
		} else if !os.IsNotExist(err) {
			return fail(err)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	var r *scanner.Result
	var err error
	if *system {
		r, err = scanner.ScanSystem(ctx, scanner.SystemOptions{MaxPackages: *maxPackages})
	} else {
		r, err = scanner.Scan(ctx, scanner.Options{Target: *target, Exclude: excluded, Extractors: strings.Split(*names, ","), MaxFileSize: *maxSize, MaxInodes: *maxInodes})
	}
	if err != nil {
		return fail(err)
	}
	if *output != "" {
		err = storage.Create(ctx, *output, func(w io.Writer) error { return spdxjson.Write(r.Document, w, spdxjson.Indent("  ")) })
		if err != nil {
			return fail(err)
		}
	}
	sbomID := ""
	if *register {
		c, e := catalogOptions(*configPath)
		if e != nil {
			return fail(e)
		}
		var b bytes.Buffer
		if e = spdxjson.Write(r.Document, &b); e != nil {
			return fail(e)
		}
		store := assets.Store{Dir: c.DataDir}
		if e = store.Ensure(ctx); e != nil {
			return fail(e)
		}
		collection := "folder:" + r.Coverage.Target
		scope := ""
		if *system {
			collection = assets.SystemCollection(r.Coverage.OS)
			scope = assets.SystemScope(*assetID, r.Coverage.OS)
		}
		saved, e := store.RegisterCurrent(ctx, assets.ImportRequest{AssetID: *assetID, Collection: collection, Name: collection}, b.Bytes(), scope)
		if e != nil {
			return fail(e)
		}
		sbomID = saved.ID
	}
	if *machine {
		code := 0
		if r.Coverage.Status != "complete" {
			code = 3
		}
		if json.NewEncoder(out).Encode(map[string]any{"schemaVersion": 1, "command": "scan", "coverage": r.Coverage, "output": *output, "sbomId": sbomID, "exitCode": code}) != nil {
			return 2
		}
		return code
	}
	if *system {
		fmt.Fprintf(out, "System inventory: %s; packages: %d; issues: %d; output: %q; SBOM: %s\n", r.Coverage.Status, r.Coverage.UniquePackages, len(r.Coverage.Issues), *output, sbomID)
		for _, limitation := range r.Coverage.Exclusions {
			fmt.Fprintln(out, limitation)
		}
		for _, issue := range r.Coverage.Issues {
			fmt.Fprintf(errOut, "Warning: %q: %s\n", issue.Path, issue.Reason)
		}
		if r.Coverage.Status != "complete" {
			return 3
		}
		return 0
	}
	if _, err = fmt.Fprintf(out, "SPDX-2.3 written to %q\nScan: %s; packages: %d; extractor runs: %d; issues: %d\nScope: selected folder extractors only; symlinks, .git and node_modules excluded. No vulnerability check was performed.\n", *output, r.Coverage.Status, r.Coverage.Packages, r.Coverage.ExtractedFiles, len(r.Coverage.Issues)); err != nil {
		return fail(err)
	}
	if _, err = fmt.Fprintf(out, "Unique package identities across inputs: %d\n", r.Coverage.UniquePackages); err != nil {
		return fail(err)
	}
	for _, dir := range r.Coverage.ExcludedDirectories {
		if _, err = fmt.Fprintf(out, "Excluded directory: %q\n", dir); err != nil {
			return fail(err)
		}
	}
	fmt.Fprintln(out, "Targets (input file / extractor):")
	for _, t := range r.Coverage.Targets {
		if _, err = fmt.Fprintf(out, "  %q (%s): %s; packages: %d; unique: %d; issues: %d\n", t.Path, t.Extractor, t.Status, t.Packages, t.UniquePackages, t.Issues); err != nil {
			return fail(err)
		}
	}
	for _, issue := range r.Coverage.Issues {
		fmt.Fprintf(errOut, "Warning: %q (%s): %s\n", issue.Path, issue.Plugin, issue.Reason)
	}
	if r.Coverage.Status != "complete" {
		return 3
	}
	return 0
}
