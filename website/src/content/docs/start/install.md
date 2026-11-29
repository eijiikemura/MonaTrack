---
title: "Download and install MonaTrack"
description: "Choose an artifact for your operating system and CPU architecture. A local development build and an officially published release are different; do not assume that an artifact is signed or tested on your OS simply because"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Choose an artifact for your operating system and CPU architecture. A local development build and an officially published release are different; do not assume that an artifact is signed or tested on your OS simply because it exists.

## Choose an artifact

| Environment | Artifact / approach | Notes |
| --- | --- | --- |
| Windows 11 x64 GUI | `MonaTrack-<version>-windows-amd64-setup.exe` or `-portable.zip` | Per-user installation or extract-and-run. WebView2 required. |
| Windows x64 CLI | `monatrack.exe` inside the Windows packages | No GUI or WebView dependency. |
| Linux x64 CLI | `MonaTrack-<version>-linux-amd64-cli.tar.gz` | Extract and use `monatrack`. |
| Linux arm64 CLI | `MonaTrack-<version>-linux-arm64-cli.tar.gz` | For aarch64. Extract and use `monatrack`. |
| macOS Apple Silicon arm64 | `MonaTrack-<version>-darwin-arm64.tar.gz` | Includes `MonaTrack.app` and CLI. No Intel build. |
| Linux GUI x64 / arm64 | `MonaTrack-<version>-linux-<arch>.tar.gz` | GTK4 and WebKitGTK 6.0 required. |

Use the project's [GitHub Releases page](https://github.com/eijiikemura/MonaTrack/releases) when releases are available. Read the release notes for actual asset names and verification status. A Microsoft Store listing is not required for using MonaTrack; do not assume a listing is already available.

The Windows installer uses `LocalAppData/Programs/MonaTrack` without administrator privileges and adds a Start menu shortcut. For the portable build, extract the ZIP and run `MonaTrack-GUI.exe`. Both use the standard user settings/data directories. If WebView2 is missing, the installer runs Microsoft's bootstrapper (network access required); install WebView2 first when using the portable build. Uninstalling preserves settings, history and OS credential-store entries.

macOS requires version 13 or later and Apple Silicon arm64. Extract the archive and copy `MonaTrack.app` to Applications. Intel and Universal packages are not published. Currently macOS uses an ad-hoc signature without Apple notarization, and Windows is not Authenticode signed.

Verify the exact downloaded archive or installer with GitHub Artifact Attestations. This establishes build provenance; it is distinct from Authenticode or Apple notarization.

```sh
gh attestation verify MonaTrack-0.5.1-windows-amd64-setup.exe --repo eijiikemura/MonaTrack
gh attestation verify SHA256SUMS --repo eijiikemura/MonaTrack
```

## Verify and launch

Download the matching `SHA256SUMS` alongside the artifact. Compare the file name and SHA256 digest. A matching checksum detects a different download; it is not a publisher signature.

```sh
# Linux: after confirming the checksum for the downloaded file
sha256sum MonaTrack-0.5.1-linux-amd64-cli.tar.gz
tar -xzf MonaTrack-0.5.1-linux-amd64-cli.tar.gz
chmod +x monatrack
./monatrack version
./monatrack doctor --json
```

```powershell
# Windows PowerShell
Get-FileHash .\MonaTrack-0.5.1-windows-amd64-portable.zip -Algorithm SHA256
Expand-Archive .\MonaTrack-0.5.1-windows-amd64-portable.zip -DestinationPath .\MonaTrack
cd .\MonaTrack
.\monatrack.exe version
.\monatrack.exe doctor --json
```

Run with a normal user account. Access-denied collection gaps should be reviewed instead of automatically elevating the entire application.

## Build from source

The CLI requires Go 1.27.1 or later, as required by the pinned SCALIBR dependency. From the source repository root:

```sh
go test ./...
go build -o bin/monatrack ./cmd/monatrack
./bin/monatrack version
```

For the GUI, `gui/` is a separate Go module and `gui/frontend/` has its own Node dependencies. Follow the repository's GUI README for Wails v3.1.0, frontend installation and OS-native build dependencies. Building the Linux CLI does not require Wails.

## First files

Download the [sample SBOM](../../sample.spdx.json) and the [CLI configuration example](../../config.example.yaml). The sample intentionally contains an old public package and an unmatched example; use it for learning, not as a report about your device. Continue with [your first diagnosis](../../start/first-check/).
