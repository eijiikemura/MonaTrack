---
title: "Manage assets and SBOM generations"
description: "An asset groups a local PC, server or application. Each asset can contain multiple collections, with successive SBOM generations for each collection. Registration is local management—not an agent or a remote-collection s"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

An asset groups a local PC, server or application. Each asset can contain multiple collections, with successive SBOM generations for each collection. Registration is local management—not an agent or a remote-collection service.

## Add an asset and import its snapshot

```sh
monatrack assets add --name "Production API" --type linux-server --config config.yaml
monatrack assets list --config config.yaml
monatrack sbom import --asset <asset-id> --collection api-deps \
  --name "API dependency inventory" --file api.spdx.json --config config.yaml
monatrack check --asset <asset-id> --config config.yaml --json
```

Supported asset types are `local-pc`, `windows-server`, `linux-server`, `application` and `other`. The built-in local asset has ID `local` and cannot be deleted. Use returned immutable IDs rather than display names in scripts.

In the GUI, open **Assets**, add or select the asset, and import an SBOM with a collection name. Inspect its generations and run a selected-asset or all-enabled-assets check with consent.

## Keep collection names stable

A collection represents a repeatable scope, such as OS packages or a single application's dependencies. Importing another snapshot under the same collection makes the new generation active and retains old generations. A different scope should use a different collection. Checking an old generation does not overwrite the current generation's comparison baseline.

## Freshness is not diagnosis recency

Creation time comes from the SBOM when available; registration time is separate. Unknown creation times stay unknown. The default freshness threshold is 30 days. A successful daily vulnerability query does not refresh an old software inventory.

```sh
monatrack assets settings --stale-days 14 --config config.yaml
monatrack check --all --config config.yaml --json
```

Batch checks attempt remaining assets when one fails and preserve the individual outcomes. Review the combined exit code and each item; a partial batch is not a complete success.

## Sharing and deletion

GUI and CLI share data only when configured to use the same `data_dir` and compatible versions. Catalog changes and diagnosis are protected by execution locks. Asset deletion removes the catalog association but does not erase historical reports or stored originals. Back up the data directory before administrative cleanup.
