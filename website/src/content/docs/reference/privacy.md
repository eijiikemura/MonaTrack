---
title: "Privacy and matching limits"
description: "MonaTrack stores application state locally. Local storage does not mean every feature is offline: diagnosis and optional outbound notifications have explicit network boundaries."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

MonaTrack stores application state locally. Local storage does not mean every feature is offline: diagnosis and optional outbound notifications have explicit network boundaries.

## What leaves the device

| Operation | Network behavior |
| --- | --- |
| Folder/system collection, SBOM export | Local collection; no OSV query. Linux RPM uses a local read-only process. |
| Vulnerability diagnosis | Supported ecosystem/name/version identifiers are sent to OSV.dev. |
| Slack / SMTP notifications | Diagnosis target and finding details are sent to configured destinations. |
| This documentation site | Static pages and local search, plus Google Tag Manager to run configured analytics tags. |

The diagnosis API is not sent the entire SBOM or local paths. Exported SBOMs can contain paths and inventories, so review them before sharing. Imported identifiers and collection metadata must still be assessed for your environment's disclosure policy.

## Website analytics

The public website and its Japanese/English manual use Google Tag Manager (`GTM-PL63ZXNG`). Opening a page loads the tag from Google's servers. Depending on the Google Analytics or other tags configured in the container, information such as viewed pages, access times and browser details may be sent, and cookies or similar technologies may be used.

This measurement applies to the public website. No code has been added to pass MonaTrack application SBOMs or diagnosis results to website analytics. See [Google's Privacy Policy](https://policies.google.com/privacy?hl=en) for Google's handling of information.

## Known coverage boundaries

Folder collectors currently handle Go, npm lock files and pinned Python requirements. System collectors use OS registration or package DBs, not arbitrary executable analysis. Windows inventory is experimental, RPM advisory matching is not implemented, and macOS system collection is unsupported. Ubuntu Pro/FIPS/realtime and unconfirmed release identities remain unmatched.

A successful API query indicates matching within its known advisory scope, not that a deployment is exploit-free. OSV coverage, inventory freshness, package identity and reachability are separate concerns. No exploit execution or dynamic vulnerability verification is performed.

## Secrets and local records

CLI secrets use environment/file references; GUI secret actions use OS-backed stores where available. Saved passwords/webhooks are not returned as plaintext to the GUI. Backups of files do not necessarily include OS store secrets. Protect `history.json`, `triage.json`, catalogs, original SBOMs and reports with the account's filesystem controls.

## Response decisions

Deferral/accepted risk suppress actionable views and vulnerability alerts for a precise observed finding. They preserve evidence and do not stop package queries for other issues. They do not create an organizational approval or a safety certification.
