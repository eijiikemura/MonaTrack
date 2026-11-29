---
title: "Manage multiple IT assets locally"
description: "Use a local catalog when you need to review SBOMs from several servers or applications. MonaTrack does not connect by SSH/WinRM, deploy an agent, or collect inventories remotely."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Use a local catalog when you need to review SBOMs from several servers or applications. MonaTrack does not connect by SSH/WinRM, deploy an agent, or collect inventories remotely.

## Establish an inventory handoff

1. Collect an SPDX 2.3 JSON SBOM on the target computer or obtain it from its build/vendor workflow.
2. Review local paths and identifiers before transferring the file by an approved method.
3. Create a dedicated asset on the management workstation.
4. Import into a stable collection, such as `os-packages` or `service-a`.
5. Check the selected asset or all enabled assets, then record findings and collection freshness.

```sh
monatrack assets add --name "Service A" --type application --config config.yaml
monatrack sbom import --asset <asset-id> --collection service-a \
  --file service-a.spdx.json --config config.yaml
monatrack check --all --config config.yaml --notify --json
```

## Refresh deliberately

Preserve the asset ID and collection key for the next imported snapshot. Keep OS packages and application dependencies in separate collections when their collection schedules differ. Use the SBOM's real creation time; registration time cannot establish when the source was collected.

When an asset's SBOM is stale or its creation date is unknown, request a new snapshot rather than repeatedly querying the old one and calling it current. Disable an asset deliberately if it should leave routine diagnosis; do not use deletion to hide historical detections.

## Separate response decisions

A deferral is scoped to one asset and an exact package version/vulnerability. Another asset seeing the same issue for the first time can still generate a new alert. Batch notifications summarize findings but retain per-scope delivery history.

## Team boundaries

The catalog is local file-based state. There is no central multi-user server, role-based access or approval workflow. Do not treat a shared data directory as a concurrent team database. Coordinate writers, protect backups and explicitly decide which workstation/profile owns the catalog.
