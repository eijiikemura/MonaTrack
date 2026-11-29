---
title: "Import and export SBOMs"
description: "MonaTrack currently reads and writes SPDX 2.3 JSON. CycloneDX is a future extension, not a supported import format today. An SBOM describes a collection snapshot; it does not itself prove that its packages are safe."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

MonaTrack currently reads and writes SPDX 2.3 JSON. CycloneDX is a future extension, not a supported import format today. An SBOM describes a collection snapshot; it does not itself prove that its packages are safe.

## Work with a standalone file

```sh
monatrack scan --target /srv/app --output app.spdx.json
monatrack check --sbom app.spdx.json --config config.yaml
```

The input must be a regular file. Devices, FIFOs, directories and symlink inputs are rejected. The reader limits size to 16 MiB and package count to 5000, with additional JSON depth and allocation budgets. Splitting an oversized inventory into meaningful collections is preferable to dropping entries without a record.

## Register under an asset

```sh
monatrack sbom import --asset local --collection app \
  --name "Application dependencies" --file app.spdx.json --config config.yaml
monatrack sbom list --asset local --config config.yaml
monatrack sbom show --id <sbom-id> --config config.yaml
monatrack sbom export --id <sbom-id> --output exported.spdx.json --config config.yaml
```

Read IDs from the command results; the angle-bracket values are placeholders. The stable collection key groups successive snapshots of the same scope. Importing into the same asset and collection creates a new generation and retains older data. Do not use one collection key for unrelated applications.

## GUI operations

Use **Assets** to select the destination asset and import an SBOM with a collection name. Review creation time, registration time and generation status. Use export to save a copy. A local scan also offers **Save SBOM** and a direct diagnosis action.

## Inspect before sharing

SPDX can contain package identifiers, versions and local collection paths. Review exported content before sharing it. MonaTrack's configuration passwords and webhook secrets should not be part of an SBOM. OSV.dev receives matching identifiers, not the whole SBOM.

Missing purls, versions, unsupported qualifiers or conflicting identities remain unmatched. A source tool producing valid SPDX does not guarantee that every package has a usable OSV identity.
