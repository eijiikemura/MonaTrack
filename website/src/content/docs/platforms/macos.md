---
title: "macOS Apple Silicon (arm64)"
description: "MonaTrack provides GUI and CLI packages for Apple Silicon arm64 on macOS 13 or later. Intel and Universal builds are not distributed. Folder scanning and SBOM checks are available; system inventory collection is unsupported."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

MonaTrack provides GUI and CLI packages for Apple Silicon arm64 on macOS 13 or later. Intel and Universal builds are not distributed. Folder scanning and SBOM checks are available; system inventory collection is unsupported.

## Build and try the CLI

From a source checkout with the required Go toolchain:

```sh
go test ./...
go build -o bin/monatrack ./cmd/monatrack
./bin/monatrack version
./bin/monatrack doctor --json
./bin/monatrack scan --target ./testdata/scan-project --output app.spdx.json
./bin/monatrack check --sbom app.spdx.json --timeout 2m
```

Select a new output path. `scan --system` returns `system_scan_unsupported`; it must not silently substitute a home-directory scan.

## Evaluate the GUI

Use `MonaTrack.app` from the released arm64 archive, or build the independent `gui/` module with the repository's Wails instructions. Historical app bundles in a development directory may not include recent UI changes. The system-collection button is disabled, but folder scan, SBOM import, diagnosis, assets and Help are available for evaluation.

An ad-hoc developer signature is not official notarization. Do not bypass organizational software controls solely because a local build exists. Check the release/build notes for actual verification status and supported macOS versions.

## Separate your test profile

```sh
/path/to/MonaTrack.app/Contents/MacOS/monatrack-gui --config /tmp/monatrack-evaluation.json
```

This profile uses a separate `.data` directory next to the selected settings path. Keep test diagnosis history and notification secrets separate from normal use; do not enable real notifications during a mock test.

## What this environment cannot verify

A macOS cross-build does not verify Windows registry ACLs, WebView2, Credential Manager, Task Scheduler or Windows desktop alerts. Linux package-manager behavior requires a real Linux environment or appropriately scoped container tests. Record those acceptance items separately.
