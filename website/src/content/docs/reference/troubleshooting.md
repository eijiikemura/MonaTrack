---
title: "Troubleshooting"
description: "First distinguish a collection failure, a diagnosis failure, an unmatched package and a notification problem. Save the exit code and sanitized stderr before changing configuration."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

First distinguish a collection failure, a diagnosis failure, an unmatched package and a notification problem. Save the exit code and sanitized stderr before changing configuration.

## Frequent symptoms

| Symptom | What to check |
| --- | --- |
| `system_scan_unsupported` | macOS system inventory is unsupported; use a folder or SBOM. |
| System package DB unavailable | Distro/package manager support, current-user permissions, container boundaries and rpm availability. |
| Output already exists | Choose a new file; exports intentionally never overwrite. |
| Everything is unmatched | Check purls, exact versions, distro/source qualifiers and current format support. Windows/RPM limitations may be expected. |
| Exit 3 with no vulnerabilities | Review unmatched and partial scope, including aggregate `main`; this is not a clean safety conclusion. |
| OSV timeout/error | Network route, CA/proxy, a sufficient total timeout and service availability. Do not turn it into a clean report. |
| `config_invalid` | Use the CLI schema, valid fields, YAML/JSON syntax and referenced paths; not GUI settings JSON. |
| Secret unavailable | The actual task user needs access to env/file/store; verify file ownership and restrictive permissions. |
| SMTP certificate/auth error | Host, port, TLS mode, trust chain and authentication; certificate checks cannot be disabled. |
| Lock/storage error | Another writer, directory permissions, disk space, unsupported filesystem operations or corruption. |

## GUI problems

For Windows startup issues, check WebView2 and the release's supported OS/architecture. A missing system-inventory button capability on macOS is expected. The absence of a top-right ready badge is intentional; active progress and cancellation are in the main job panel.

If history differs between GUI and CLI, compare the actual data directories and versions. An explicit GUI profile stores data next to that profile; the CLI does not infer it. Inspect **Help** for the running GUI version.

## Reporting a problem

Include the app version, OS/CPU, command or GUI action, sanitized error code, exit code and collection scope. State whether the issue reproduces with the public sample SBOM. Do not attach SMTP passwords, webhook URLs, entire private inventories or machine-identifying paths without review.

Keep original data and a backup when investigating corruption. Deleting triage/history to suppress an error can lose response decisions and notification deduplication state.
