# MonaTrack

[日本語](README.md) | **English**

A free, open-source application for collecting software inventories, managing SBOMs and checking known OSS vulnerabilities on Windows PCs and Linux servers. Its GUI and CLI share a Go diagnosis engine. No dedicated server or paid account is required.

[Download](https://github.com/eijiikemura/MonaTrack/releases) · [Website & manual](https://eijiikemura.github.io/MonaTrack/) · [Contact](https://eijiikemura.github.io/MonaTrack/start/contact/)

> **New in v0.5.3:** CVSS scores, email/Slack severity filters (9.0+ / 7.0+ / 4.0+, default 0.1+) and removal of GUI scheduling. Run recurring CLI checks from cron, Task Scheduler or another OS scheduler.

## See it in action

![MonaTrack: collect a folder, diagnose vulnerabilities, inspect CVSS details and select notification severities](assets/readme/monatrack-demo-en.gif)

An approximately 23-second loop using the actual development UI with sample data. It does not show results from a real machine, query OSV.dev or send email/Slack notifications.

## What it does

- **Collect inventories:** scan an explicit folder, Windows registered applications or Linux package-management metadata.
- **Manage SBOMs:** generate, import and export SPDX 2.3 JSON. Keep multiple SBOMs and generations for each asset.
- **Check vulnerabilities:** query OSV.dev and distinguish new, known, resolved and unmatched findings. Inspect CVSS base scores, assessment sources and original vectors.
- **Record response decisions:** track open, in-progress, deferred and accepted-risk statuses. A reason is required for deferral or risk acceptance; those findings are excluded from actionable views and vulnerability notifications while retaining the detection records.
- **Notify what matters:** configure SMTP email and Slack independently and filter by severity. Windows GUI desktop notifications are also available.
- **Schedule the CLI:** use cron, systemd timers or Windows Task Scheduler. The GUI has no recurring-monitoring feature.

## Platforms and downloads

| Environment | Artifacts and main requirements |
| --- | --- |
| Windows 11 x64 | GUI + CLI. Per-user `*-setup.exe` installer or `*-portable.zip`. The GUI requires WebView2. |
| Linux x64 / arm64 | CLI-only and GUI-inclusive archives. The GUI requires GTK4 / WebKitGTK 6.0. |
| macOS Apple Silicon arm64 | macOS 13 or later. GUI + CLI. No Intel/Universal builds or system-wide inventory collection. |

Choose an artifact matching your OS and CPU from [GitHub Releases](https://github.com/eijiikemura/MonaTrack/releases). Extract the Windows portable archive and run `MonaTrack-GUI.exe` or the CLI `monatrack.exe`. macOS uses `MonaTrack.app`; the Linux CLI is `monatrack`.

Downloads support SHA256SUMS and [GitHub Artifact Attestations verification](packaging/README.md). Windows Authenticode signing and Apple notarization are currently unavailable. Consult each release for Windows/Linux real-machine acceptance status.

[Installation](https://eijiikemura.github.io/MonaTrack/start/install/) · [Windows](https://eijiikemura.github.io/MonaTrack/platforms/windows/) · [Linux](https://eijiikemura.github.io/MonaTrack/platforms/linux/) · [macOS](https://eijiikemura.github.io/MonaTrack/platforms/macos/)

## Your first check

In the GUI, open **Folder scan**, select a target, review the collection and choose **Check this scan**. Windows/Linux also offer **Collect installed software on this PC**. You can import and diagnose an SBOM produced by another tool.

The CLI exits after each operation. These examples assume it is on your PATH. Use `monatrack.exe` on Windows, or `./monatrack` when running it from the current directory.

```sh
monatrack version
monatrack doctor --json
# Collect a folder and write a new SBOM
monatrack scan --target ./project --output app.spdx.json
# Diagnose an existing SBOM
monatrack check --sbom app.spdx.json
# Recollect Windows/Linux system inventory on every run, then diagnose
monatrack check --system --config config.yaml --notify --json
```

`scan` runs offline. `check` sends the package identifiers needed for matching to OSV.dev. Scanned files are not executed and dependencies are not installed. SBOM export never overwrites an existing file.

Folder collection supports Go `go.mod`, npm lockfiles and Python requirements files. Repeat `--exclude <directory-relative-to-target>` to exclude directories. Read the [scope, limits and partial-result rules](https://eijiikemura.github.io/MonaTrack/features/folder-scan/).

### Multiple assets and SBOMs

```sh
monatrack assets add --name "Web Server A" --type linux-server --config config.yaml
monatrack sbom import --asset <asset-id> --name OS --collection os --file server.spdx.json --config config.yaml
monatrack check --asset <asset-id> --config config.yaml --notify
monatrack check --all --config config.yaml --notify
monatrack history list --config config.yaml --json
```

Use the same `--config` / `data_dir` across commands that share an asset catalog. GUI settings JSON and CLI configuration are different formats. Inventory generation time and diagnosis time are tracked separately: checking an SBOM does not refresh the inventory. [Asset management guide](https://eijiikemura.github.io/MonaTrack/features/assets/)

## CVSS scores and notifications

| Base score | Category | Color | Email / Slack default |
| --- | --- | --- | --- |
| 9.0–10.0 | Critical | Red | ON |
| 7.0–8.9 | High | Orange | ON |
| 4.0–6.9 | Medium | Yellow | ON |
| 0.1–3.9 | Low | Blue | ON |
| 0.0 | None | Gray | OFF |
| Missing, invalid or unsupported | CVSS unavailable | Gray, separate label | OFF |

For SMTP email and Slack independently, choose **9.0+ / 7.0+ / 4.0+ / 0.1+ (default)** or toggle individual categories. Missing CVSS data is separate from 0.0. A score of 0.0 is not a guarantee of safety.

CLI example: notify Slack for scores of 7.0 or higher and email for 4.0 or higher. Configure channel enablement, destinations and secret references separately using the [complete example](examples/config.yaml).

```yaml
notifications:
  slack:
    severity:
      levels: [critical, high]
      include_unknown: false
  email:
    severity:
      levels: [critical, high, medium]
      include_unknown: false
```

- Channels are disabled by default. Collection and diagnosis work without notifications. New findings and diagnosis failures are enabled notification conditions by default; success notifications are disabled.
- Known findings are not notified repeatedly. On the first check, matching findings are treated as new and grouped. Deferred and accepted-risk findings remain excluded.
- Broadening a filter does not resend all historical known findings. Success, failure and test notifications, and Windows desktop notifications, are outside the severity filter.
- SMTP requires STARTTLS/TLS and certificate verification. It supports none/plain/login authentication and multiple recipients. GUI secrets use OS credential stores; CLI secrets use environment variables or permission-restricted files.
- Notification failures are separate from diagnosis failures. Delivery history is maintained per channel.

[Notification settings](https://eijiikemura.github.io/MonaTrack/features/notifications/) · [Deferral and risk acceptance](https://eijiikemura.github.io/MonaTrack/features/triage/)

## Recurring checks use the CLI

GUI recurring monitoring and automatic checks on launch or wake have been removed. An old enabled schedule setting does not start checks. Manual diagnosis, notification settings, saved SBOMs and history are retained.

Linux cron example: recollect and diagnose daily at 03:00, notifying configured channels.

```cron
0 3 * * * /opt/monatrack/monatrack check --system --config /home/operator/.config/monatrack/config.yaml --timeout 10m --notify --json > /home/operator/monatrack-result.json 2> /home/operator/monatrack-errors.log
```

In Windows Task Scheduler, set the absolute CLI path as the program and use these arguments:

```text
check --system --config "C:\MonaTrack\config.yaml" --timeout 10m --notify --json
```

Ensure the task's user can read configuration and secrets non-interactively; avoid overlapping runs. The GUI need not be open. Tasks are not registered automatically. To recheck only saved SBOMs, replace `--system` with `--sbom <file>` or `--all`.

[Linux cron / systemd timers](https://eijiikemura.github.io/MonaTrack/workflows/server/) · [Windows task example](https://eijiikemura.github.io/MonaTrack/platforms/windows/)

### CLI exit codes

| Base code | `check` result |
| --- | --- |
| 0 | All packages matched; no actionable findings |
| 1 | Actionable vulnerabilities found |
| 2 | Execution or diagnosis failure |
| 3 | Unmatched, empty or partial results, without actionable findings |

Notification failures or uncertain delivery add 4, producing codes 4–7. For `scan`: 0 = selected scope completed, 2 = failure, 3 = partial collection. Diagnosis results go to stdout; warnings and notification outcomes go to stderr.

## Scope and limitations

Windows collection is experimental: registration metadata cannot identify every application or embedded OSS library. Linux reads dpkg/APK/RPM metadata; Debian/Ubuntu/Alpine matching uses source-package information and other available identifiers. RPM advisory matching, unidentified Windows applications and Ubuntu Pro/FIPS variants remain unmatched. Add folder inventories or vendor SBOMs where appropriate.

There is no recursive whole-disk scan, SSH/WinRM remote collection or automatic cloud upload. The current SBOM format is SPDX 2.3 JSON; CycloneDX input/output is not implemented. Unmatched and partial results are not treated as safe, and zero findings do not guarantee safety.

## Development

CLI/Core require Go **1.27.1 or later**. The GUI is a separate Go module using Wails v3 with React/TypeScript/MUI/Vite. The Linux CLI has no Wails/WebView dependency.

```sh
go test ./...
go build -o bin/monatrack ./cmd/monatrack
./bin/monatrack check --sbom sample.spdx.json
```

Do not use `go run` exit status as a substitute for the built CLI's exit code. Normal tests mock OSV, SMTP and Slack and do not send real notifications.

[GUI development/builds](gui/README.md) · [Website development](website/README.md) · [Packaging and attestations](packaging/README.md) · [Regenerate demo GIFs](assets/readme/README.md)

## License and support

[Apache License 2.0](LICENSE) · Copyright 2026 eiji ikemura.
[Core dependency notices](THIRD_PARTY_NOTICES.md) · [GUI dependency notices](gui/THIRD_PARTY_NOTICES.md). The GUI **Help** page includes the application version, licenses and online manual.

Use [Issues](https://github.com/eijiikemura/MonaTrack/issues) for bugs, [Discussions](https://github.com/eijiikemura/MonaTrack/discussions) for questions/requests, [private reporting](https://github.com/eijiikemura/MonaTrack/security) for security issues, and [X DM](https://x.com/eijiikemura) for other private inquiries. [Contact policy](https://eijiikemura.github.io/MonaTrack/start/contact/)
