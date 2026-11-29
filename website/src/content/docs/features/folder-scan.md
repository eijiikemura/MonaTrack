---
title: "Scan a selected folder"
description: "Folder scanning is for an explicitly selected project or application directory. It uses pinned Google OSV-SCALIBR extractors and never runs the scanned project or installs its dependencies."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Folder scanning is for an explicitly selected project or application directory. It uses pinned Google OSV-SCALIBR extractors and never runs the scanned project or installs its dependencies.

## Supported inputs

The current folder collectors are `go/gomod`, `javascript/packagelockjson` and `python/requirements`: Go module files, npm package-lock files and pinned Python requirements. Selecting another extractor name is an error; other ecosystems are not automatically scanned merely because their purls can be imported.

```sh
monatrack scan --target /srv/app --output app.spdx.json \
  --exclude archive --exclude "build cache" --timeout 5m
monatrack check --sbom app.spdx.json --config config.yaml --json
```

In the GUI, choose **Folder scan**, select the folder, enter one excluded directory per line, and start scanning. Diagnose only after reviewing the scope. A scan-and-check action asks for network consent first.

## Exclusions and limits

Exclusions are literal, target-relative directories—not globs. `archive` excludes that directory and its children, but not `archive-old`. Supply one `--exclude` per directory; commas are part of a name, not separators. Absolute paths, traversal outside the target, the target itself and symlink exclusions are invalid.

Symlinks, `.git` and `node_modules` are excluded by default. Python `-r` references must remain inside the selected target and respect exclusions. Unpinned ranges are not invented as installed versions.

Defaults are 16 MiB per selected file, 100,000 visited entries and a five-minute timeout. Use positive `--max-file-size`, `--max-inodes` and `--timeout` when you have a justified larger scope. These are folder options and cannot accompany `--system`.

## Review completion

A complete scan means completion within the selected collectors and exclusions. Parsing errors or oversized inputs may produce an SPDX file with partial coverage and exit 3. A fatal traversal/cancellation failure exits 2 without publishing a new SBOM. Existing output files are never replaced.

The summary includes per-input package counts and unique identities. Shared dependencies in multiple manifests can increase raw counts without increasing unique counts. Keep the scan metadata when exporting the SBOM.
