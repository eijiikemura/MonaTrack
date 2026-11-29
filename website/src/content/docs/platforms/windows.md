---
title: "Use MonaTrack on Windows"
description: "The initial Windows target is Windows 11 x64, with a GUI and a separate CLI. Windows inventory support in SCALIBR is experimental; real-machine acceptance remains a release-specific verification item."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

The initial Windows target is Windows 11 x64, with a GUI and a separate CLI. Windows inventory support in SCALIBR is experimental; real-machine acceptance remains a release-specific verification item.

## Start the GUI

Launch the Windows GUI executable as a normal user. Wails uses the Windows WebView2 runtime; resolve missing-runtime errors before attempting a scan. In **Folder scan**, select a project folder or collect installed software, inspect issues, then diagnose with network consent.

System collection reads HKLM 64/32-bit Uninstall entries and readable loaded-user HKU entries. Unloaded hives, Store/MSIX inventory, Windows updates, portable software and embedded OSS are not comprehensively collected. Access-denied or missing-version entries are reported as gaps rather than silently treated as complete.

## Use PowerShell

```powershell
.\monatrack-windows-amd64.exe doctor --json
.\monatrack-windows-amd64.exe scan --system --output system.spdx.json --json
.\monatrack-windows-amd64.exe check --system --config C:\MonaTrack\config.yaml --timeout 10m --json
$LASTEXITCODE
```

Use a quoted absolute path if the executable or file path contains spaces. The CLI does not open the GUI. Folder exclusions can use Windows separators; other exclusion validation still applies.

## Schedule outside the GUI

Create a Task Scheduler task only if desired. Use the full executable path, pass arguments separately, select the intended normal user and ensure that user's `data_dir` and secret references are accessible non-interactively. Test the exact task context. MonaTrack does not automatically register the task or install a Windows service.

GUI scheduling requires the GUI to stay open; minimizing is allowed. Recollect system inventory after changes. Configure Windows desktop alerts in GUI settings and OS notification permissions. CLI notification channels are Slack/SMTP, not desktop alerts.

Data defaults to `%LOCALAPPDATA%\MonaTrack`. Verify behavior under your corporate CA/proxy, ACL policy, WebView2 version and sleep/resume requirements before operational deployment.
