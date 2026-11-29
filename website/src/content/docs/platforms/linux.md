---
title: "Use MonaTrack on Linux"
description: "Linux x64 and arm64 use a standalone Go CLI with no Wails/WebView dependency. System collection uses local package-management metadata and current-user permissions; it does not install missing package tools."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Linux x64 and arm64 use a standalone Go CLI with no Wails/WebView dependency. System collection uses local package-management metadata and current-user permissions; it does not install missing package tools.

## Select the correct binary

```sh
uname -m
# x86_64: monatrack-linux-amd64 / aarch64: monatrack-linux-arm64
./monatrack-linux-arm64 version
./monatrack-linux-arm64 doctor --json
```

After checksum verification, give the executable permission to run. `Exec format error` usually means an architecture mismatch; `Permission denied` can also result from a `noexec` mount. Do not solve either by indiscriminate privilege elevation.

## Collector behavior

| Family | Local input | Limits |
| --- | --- | --- |
| Debian/Ubuntu | `var/lib/dpkg/status` and OS release | Source package and known release needed for matching. |
| Alpine | `lib/apk/db/installed` and OS release | Matching uses origin and Alpine release. |
| RPM | Installed `/usr/bin/rpm` or `/bin/rpm` with fixed query arguments | Missing rpm or query failure yields a gap; advisory matching remains unsupported. |

```sh
monatrack scan --system --output system.spdx.json --json
monatrack check --system --config config.yaml --timeout 10m --json
monatrack scan --target /srv/app --output app.spdx.json --exclude cache
```

Unmanaged applications, source trees and embedded dependencies may need a separate folder scan or external SBOM. Unsupported package managers are not reported as successful full inventories. Containers expose their own inventory, not necessarily the host's.

## Headless operation

Use [cron/systemd](../../workflows/server/) with absolute executable/configuration paths and a writable data directory. Review result codes and `stderr` separately from JSON. Slack and SMTP work without a desktop session when secrets are available non-interactively.

Linux GUI artifacts use an experimental purego backend; a successful cross-build is not an acceptance test for your desktop stack. They can require native WebKit/GTK libraries. Use the CLI for unattended servers. Windows desktop notifications are not a Linux CLI feature.
