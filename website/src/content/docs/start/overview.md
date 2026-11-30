---
title: "Find your way through the manual"
description: "MonaTrack is a local application for collecting software inventories, generating SBOMs and checking known OSS vulnerabilities. Choose a guide based on your immediate task; a dedicated management server or a paid account "
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

MonaTrack is a local application for collecting software inventories, generating SBOMs and checking known OSS vulnerabilities. Choose a guide based on your immediate task; a dedicated management server or a paid account is not required.

## Choose your starting point

| Your task | Start here |
| --- | --- |
| Try a check before scanning your PC | [Your first diagnosis](../../start/first-check/) |
| Collect installed software on Windows/Linux | [Installed software inventory](../../features/system-scan/) |
| Scan a project or application directory | [Folder scanning](../../features/folder-scan/) |
| Run a nightly Linux job | [Unattended server checks](../../workflows/server/) |
| Manage a server you cannot scan directly | [Manage multiple assets](../../workflows/team/) |
| Record a finding that cannot be fixed yet | [Defer and accept risk](../../features/triage/) |

## Understand the three steps

1. **Collect or import:** create an SPDX 2.3 JSON snapshot, or import one made by another tool. Collection is local and does not contact OSV.dev.
2. **Diagnose:** explicitly start a check. MonaTrack sends supported package names, versions and ecosystems to OSV.dev. An internet connection is needed for this step.
3. **Review:** distinguish actionable findings, held findings, unmatched packages and collection gaps. Retain history and response decisions with the relevant asset.

An SBOM is a snapshot. A newer diagnosis time does not mean the installed software was collected again. Use `check --system` for fresh collection on each CLI run. GUI checks start manually; recurring checks use the CLI.

## GUI or CLI?

The Windows GUI provides local scanning, diagnosis, assets, history and settings. The Windows/Linux CLI performs one run and exits, making it suitable for schedulers. macOS supports Apple Silicon arm64, with no system inventory collection. Linux GUI builds exist as experimental artifacts; use the CLI for headless servers.

## Language and navigation

Use the language selector in the top-right header to switch between English and Japanese while staying on the equivalent page. Use the sidebar for categories, the page contents for sections, and search to find commands or features.

Read [matching and privacy limits](../../reference/privacy/) before sending a real inventory. A zero-finding result is not a guarantee of safety.
