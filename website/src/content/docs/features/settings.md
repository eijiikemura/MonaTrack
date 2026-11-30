---
title: "Settings and local data"
description: "GUI settings and CLI configuration use different schemas. Sharing a `data_dir` shares history/catalog data; it does not make a GUI settings JSON file a valid CLI configuration."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

GUI settings and CLI configuration use different schemas. Sharing a `data_dir` shares history/catalog data; it does not make a GUI settings JSON file a valid CLI configuration.

## GUI settings

Configure language, theme, default target/exclusions, scan/check timeouts and scan limits. Save to apply settings to subsequent operations. The GUI supports timeouts of 1–3600 seconds, history limits of 1–200. GUI scheduling has been removed; use the CLI with cron or Task Scheduler for recurring checks. Use the dedicated notification settings for Slack, SMTP and desktop alerts.

The right-hand **Network and storage** card explains network/storage behavior; license information is available under **Help**. Progress and cancellation appear in the main job panel, not a top-right ready badge.

## CLI configuration

```yaml
schema_version: 1
language: en
data_dir: ./monatrack-data
history_limit: 100
```

Pass it with `--config /absolute/path/config.yaml`. Relative data paths and secret-file references are resolved from the configuration file directory. Unknown fields and invalid values are rejected. Download the [complete notification example](../../config.example.yaml) when adding channels.

## Default data locations

| OS | Diagnosis/catalog data |
| --- | --- |
| Windows | `%LOCALAPPDATA%\MonaTrack` |
| Linux | Absolute `$XDG_DATA_HOME/monatrack`, otherwise `~/.local/share/monatrack` |
| macOS | User Application Support / MonaTrack |

The GUI settings file uses the OS user config directory. A GUI launched with `--config <settings.json>` uses `<settings.json>.data` as a separate profile's data directory. Point CLI `data_dir` at that directory only when you intentionally want to share it.

## Back up and migrate

Keep settings, `assets.json`, stored SBOMs, results, `history.json` and `triage.json` together. OS credential-store entries are separate from file backups; do not export them into an SBOM. Close active writers before making a consistent backup. Existing history is backed up during initial asset migration rather than silently erased.

Atomic replacement and file locks reduce damage from concurrent writes or interrupted saves. If a store is corrupt or a lock cannot be obtained, inspect the error instead of deleting history to force another run.
