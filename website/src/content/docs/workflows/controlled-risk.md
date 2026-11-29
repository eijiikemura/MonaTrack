---
title: "Manage a library that cannot be upgraded"
description: "A compatibility constraint or controlled exposure can prevent an immediate upgrade. MonaTrack can retain that decision, but it does not determine whether your mitigation makes the deployment safe."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

A compatibility constraint or controlled exposure can prevent an immediate upgrade. MonaTrack can retain that decision, but it does not determine whether your mitigation makes the deployment safe.

## Review before deferring

Gather the observed vulnerability ID and affected package/version, its asset, the relevant advisory, actual exposure, existing controls and an upgrade/review plan. Consult the appropriate owner for your environment. A similarly named package is not enough to establish that the same decision applies.

## Record a bounded decision

Open the finding's details and choose **Deferred** or **Accepted risk**. Explain the constraint and controls in the reason, without putting credentials or sensitive configuration values in it. The decision remains attached to the detection and has a change history.

```sh
monatrack findings set --asset <asset-id> --ecosystem npm --package lodash \
  --version 4.17.20 --vuln <observed-id> --status deferred \
  --reason "Compatibility testing pending; access limited; review on next release" \
  --config config.yaml
```

The command is illustrative: use an actually observed finding and the precise normalized package/version shown in its report.

## What changes afterwards

The selected finding is removed from normal actionable lists/counts and vulnerability notifications. Raw evidence is retained; the finding is not marked fixed. Queries for the package continue so a different new vulnerability can be detected. A new version or another asset does not inherit the same exclusion automatically.

## Reassess

MonaTrack does not automatically expire a decision. Maintain a review deadline externally, display held findings during reviews, and record changes when constraints or controls change. Set back to `open` or `in_progress` to return it to normal response tracking. After remediation, collect a new SBOM and check the actual updated configuration; changing a status alone cannot establish resolution.
