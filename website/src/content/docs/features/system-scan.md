---
title: "Collect installed software"
description: "System inventory reads the OS's registration or package-management information. It does not recursively inspect every file, and it cannot guarantee collection of embedded libraries, portable applications or all installed"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

System inventory reads the OS's registration or package-management information. It does not recursively inspect every file, and it cannot guarantee collection of embedded libraries, portable applications or all installed software.

## Collect without network access

```sh
monatrack doctor --json
monatrack scan --system --output system.spdx.json --json
```

`doctor` reports the current OS, CPU and available collector types without contacting a service. `scan` writes a new SPDX file; an existing destination is never overwritten. Review `coverage.status`, `targets`, `issues`, exclusions and timestamps in JSON or the SBOM's scan metadata.

## Choose a workflow

```sh
# Keep a generation under the local asset; no export file is necessary
monatrack scan --system --register --config config.yaml --json
# Collect again, save a generation and contact OSV.dev in one run
monatrack check --system --config config.yaml --timeout 10m --json
```

`--system` cannot be combined with a folder target or another check selector. The default inventory budget is 4000 packages; `--max-packages` accepts 1–4999. Lower limits intentionally produce partial scope when exceeded. Do not interpret omitted packages as removed vulnerabilities.

## OS coverage

| OS | Inventory | Matching boundary |
| --- | --- | --- |
| Windows | HKLM x64/x86 and readable, loaded HKU Uninstall entries | Experimental. Registered application names generally do not identify a supported OSS ecosystem. |
| Debian / Ubuntu | dpkg status plus OS release and source metadata | Known source package and release required. Standard Ubuntu LTS naming is supported; Pro/FIPS and unconfirmed releases remain unmatched. |
| Alpine | APK database and origin package | Origin and release required. |
| RPM distributions | Fixed, read-only native rpm query | Collection supported; distro advisory matching not implemented. |
| macOS | Not supported | Use a folder scan or imported SBOM. |

## GUI

Open **Folder scan** and choose **Collect installed software on this PC**. Read collection issues, export if needed, and use the diagnosis action with network consent. The button is disabled on unsupported systems. GUI checks are manual; collect again after installations or upgrades. Schedule the CLI `check --system` command for recurring fresh inventory.

See [platform guides](../../platforms/windows/) and [result interpretation](../../features/diagnosis/).
