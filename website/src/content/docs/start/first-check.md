---
title: "Run your first vulnerability check"
description: "Start with the downloadable sample SBOM to understand the result categories before collecting your own environment. This step contacts OSV.dev; sample data is not evidence of vulnerabilities on your PC."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Start with the downloadable sample SBOM to understand the result categories before collecting your own environment. This step contacts OSV.dev; sample data is not evidence of vulnerabilities on your PC.

## Check from the CLI

Download [sample.spdx.json](../../sample.spdx.json), open a terminal in the same directory, and run your CLI executable. The examples use `monatrack` as its command name.

```sh
monatrack version
monatrack check --sbom sample.spdx.json --timeout 2m
monatrack check --sbom sample.spdx.json --json --timeout 2m
```

On PowerShell, use `./monatrack-windows-amd64.exe` (or the Windows `.\` notation) when the file is in the current directory. On Linux, use `./monatrack-linux-amd64` or install it under a deliberate command name on your PATH.

## Read the output

- `CHECKED`: the package identity could be queried. Inspect its findings, not only its count.
- `UNMATCHED`: the package could not be reliably matched. It has not been established as safe.
- Actionable findings: currently open or in progress. Deferred and accepted findings are excluded from this count.
- A nonzero exit code can describe findings or partial scope. It does not always mean the executable failed.

Inspect the shell exit code immediately after the command (`$?` on a POSIX shell, `$LASTEXITCODE` in PowerShell). See [exit codes](../../reference/cli/) before integrating with automation.

## Try the GUI

1. Start the GUI and open **Vulnerability check**.
2. Select file import as the diagnosis source and choose the sample SPDX JSON.
3. Review the network consent dialog. Proceed only if sending the supported package identifiers to OSV.dev is acceptable.
4. Open a package's details to review its vulnerability IDs and references.
5. Open **Diagnosis history** to inspect the completed run. Use **Help** for the app version and license.

For your own environment, collect an explicit [folder](../../features/folder-scan/) or [system inventory](../../features/system-scan/) next. Capture collection issues as well as diagnosis findings.

## Keep repeatable history

Use [config.example.yaml](../../config.example.yaml), adjust `data_dir` to a location you control, then run:

```sh
monatrack check --sbom sample.spdx.json --config config.yaml --json
monatrack history list --config config.yaml --json
```

Using the same configuration keeps repeat runs in the same local catalog. Notification settings are optional; add `--notify` only after you have configured the intended destinations.
