---
title: "CLI commands and exit codes"
description: "The CLI performs one operation and exits. Commands below use `monatrack` as the executable name. Use the actual binary path on your system and replace angle-bracket placeholders with IDs returned by earlier commands."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

The CLI performs one operation and exits. Commands below use `monatrack` as the executable name. Use the actual binary path on your system and replace angle-bracket placeholders with IDs returned by earlier commands.

## Collection and diagnosis

```sh
monatrack version
monatrack doctor --json
monatrack scan --target /srv/app --output app.spdx.json --exclude cache
monatrack scan --system --register --config config.yaml --json
monatrack check --sbom app.spdx.json --config config.yaml --json
monatrack check --system --config config.yaml --timeout 10m --notify --json
monatrack check --asset <asset-id> --config config.yaml --json
monatrack check --sbom-id <sbom-id> --config config.yaml --json
monatrack check --all --config config.yaml --json
```

For `scan`, choose exactly one of `--target`/`--system` and supply `--output` or `--register`. Folder flags include repeatable `--exclude`, `--extractors`, `--max-file-size` and `--max-inodes`. `--max-packages` is system-only; default 4000, range 1–4999. `--config` and `--asset` on scan require `--register`. `--timeout` must be positive. Export destinations must be new files.

`check` selectors are mutually exclusive. `--notify` is optional. An explicit `--config` selects the data directory and notification settings; GUI settings JSON is not a CLI config.

## Catalog, history and response decisions

```sh
monatrack assets list --config config.yaml
monatrack assets add --name "API" --type linux-server --config config.yaml
monatrack assets edit --id <asset-id> --disabled --config config.yaml
monatrack assets settings --stale-days 30 --config config.yaml
monatrack sbom import --asset <asset-id> --collection api --file app.spdx.json --config config.yaml
monatrack sbom list --asset <asset-id> --config config.yaml
monatrack sbom show --id <sbom-id> --config config.yaml
monatrack sbom export --id <sbom-id> --output copy.spdx.json --config config.yaml
monatrack history list --config config.yaml --json
monatrack history show --id <diagnosis-id> --config config.yaml
monatrack findings list --asset local --config config.yaml
monatrack findings history --asset local --config config.yaml
```

Use [response-status commands](../../features/triage/) for `findings set`. `assets delete --id` removes an asset association; it is not a complete erasure of historical files. The local asset is protected from deletion.

## Exit codes

| Base code | scan | check |
| --- | --- | --- |
| 0 | Selected scope collected and saved | No actionable findings and no unmatched scope |
| 1 | Not used | Actionable known vulnerabilities found; unmatched items may also exist |
| 2 | Input/collection/save/cancellation failure | Input/API/execution/cancellation failure |
| 3 | Partial collection | No actionable findings but unmatched/partial/empty scope |

Notification problems add bit 4: codes 4, 5, 6 and 7 correspond to base 0, 1, 2 and 3 with a notification problem. Preserve the original exit code when logging or piping output. A zero result is not a guarantee of safety; held findings are excluded from actionable counts.

## Output and help

`scan/check --json` write a `schemaVersion: 1` envelope with `command`, `exitCode` and coverage/record/result data. Inner diagnosis data uses existing models. Diagnostics and notification statuses go to stderr. Preflight/input failures may produce no JSON; always inspect the exit code. Catalog commands already return structured output; `history show` is always JSON.

Run `monatrack scan --help`, `monatrack check --help` or a subcommand's `--help` to confirm the installed version's options. Ctrl+C requests cancellation of active work.
