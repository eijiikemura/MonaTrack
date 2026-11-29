---
title: "Defer findings and accept risk"
description: "Use response statuses when a known finding needs investigation, is being fixed, or cannot be fixed immediately. These statuses are separate from diagnosis differences such as new, known and resolved."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Use response statuses when a known finding needs investigation, is being fixed, or cannot be fixed immediately. These statuses are separate from diagnosis differences such as new, known and resolved.

| Status | Meaning | Actionable views / vulnerability alerts |
| --- | --- | --- |
| `open` | Needs attention | Included |
| `in_progress` | Being investigated or remediated | Included |
| `deferred` | Postponed with a recorded reason | Excluded |
| `accepted_risk` | Risk accepted with a recorded reason | Excluded |

## Change a finding in the GUI

Open **Vulnerability check**, select a package's details and choose the response-status action. Alternatively use an asset's latest results. Select a status, enter the reason for deferral/acceptance and save. Enable the held-findings toggle to see or reopen excluded findings.

## Change a finding from the CLI

Replace the example ID with an actual observed finding ID. Rules cannot be used to suppress an arbitrary vulnerability that has never been observed.

```sh
monatrack findings set --asset local --ecosystem npm --package lodash \
  --version 4.17.20 --vuln <observed-id> --status deferred \
  --reason "Restricted exposure; upgrade planned after compatibility testing" \
  --config config.yaml
monatrack findings list --asset local --config config.yaml
monatrack findings history --asset local --config config.yaml
```

## Understand the scope

A decision applies to the asset, normalized package, exact version and vulnerability/aliases. It carries across SBOMs for that asset and identity, but does not suppress another asset, a different package version or a different vulnerability.

Deferral does not delete the detection, mark it resolved or establish safety. Package queries continue to detect other vulnerabilities. A held finding is excluded from actionable counts and vulnerability alerts, while raw evidence and change history remain.

## Reopen and review

Set the status back to `open` or `in_progress` after reviewing the justification. Decisions remain valid until explicitly changed; there is no automatic expiry. Previously delivered known alerts are not automatically resent simply because a finding is reopened. Keep review deadlines in your own operational process; MonaTrack does not provide an approval workflow.
