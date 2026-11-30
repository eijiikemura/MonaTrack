---
title: "Check your own PC"
description: "Use this workflow when you want to review a workstation without introducing a central service. Start with a normal user account and explicitly select the inventory scope."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Use this workflow when you want to review a workstation without introducing a central service. Start with a normal user account and explicitly select the inventory scope.

## Collect and inspect

1. Open the GUI and choose **Folder scan**. Select an application/project folder, or use the installed-software collection button on Windows/Linux.
2. Inspect the collection summary, issue list and exclusions. A complete managed inventory is not a complete list of all embedded OSS.
3. Save the SBOM if you want a portable snapshot. Review its paths before sharing it.
4. Choose the diagnosis action, review the identifiers being sent to OSV.dev and give consent.
5. Inspect actionable findings and unmatched packages separately. Open IDs and references for impact analysis.

Windows registration can identify an installed application without identifying all OSS within it. Add a relevant project folder or an external vendor SBOM when available; do not infer safety from an unmatched application.

## Keep a recurring review

Run recurring CLI checks from cron, Windows Task Scheduler or another OS scheduler. GUI scheduling has been removed; launch, minimization and waking do not start a diagnosis. Old enabled schedule settings are ignored and removed when saving. Notification settings, SBOMs and diagnosis history are retained.

See [Windows Task Scheduler](../../platforms/windows/) or [Linux CLI scheduling](../../workflows/server/). Use `check --system` for fresh system collection, or `check --sbom` / registered assets with `check --all` for saved SBOMs. Start GUI checks manually and recollect after configuration changes.

## Act on results

Fix and recollect when possible. If a library cannot be upgraded, record the exposure constraints and review plan with [a response status](../../features/triage/). A held finding remains evidence, not a remediation.

Before closing the review, confirm: latest collection date, unmatched scope, actionable findings, held reasons, and whether any notification failed. A single green-looking count is not a complete review.
