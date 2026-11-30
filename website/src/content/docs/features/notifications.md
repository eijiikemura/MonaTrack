---
title: "Configure notifications"
description: "Notifications are optional. Diagnosis and SBOM generation work without a configured channel. Each channel can be enabled independently; sending failures are separate from diagnosis failures."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Notifications are optional. Diagnosis and SBOM generation work without a configured channel. Each channel can be enabled independently; sending failures are separate from diagnosis failures.

## Conditions and first-run behavior

New findings and diagnosis failures are enabled by default; success notifications are off. Findings observed on the first successful diagnosis are treated as new. Repeated known findings are not notified on every run. Deferred/accepted findings are excluded from vulnerability alerts. Multiple findings can be summarized into one notification.

## CLI setup

Start from [the complete configuration example](../../config.example.yaml). Configure the intended destinations and secret references, then run:

```sh
monatrack check --system --config config.yaml --notify --timeout 10m --json
```

Without `--notify`, the CLI does not send notifications. Credentials must be available non-interactively to the scheduled user. Use environment variables or permission-restricted secret files; do not paste passwords or webhook URLs into a committed configuration.

```yaml
schema_version: 1
language: en
data_dir: ./monatrack-data
notifications:
  conditions: { new: true, failure: true, success: false }
  email:
    enabled: true
    smtp:
      host: smtp.example.com
      port: 587
      encryption: starttls
      auth: plain
      username: monatrack@example.com
      from: monatrack@example.com
      from_name: MonaTrack
      to: [security@example.com]
    password:
      env: MONATRACK_SMTP_PASSWORD
```

## SMTP and Slack

SMTP supports STARTTLS or implicit TLS with certificate verification, and `none`, `plain` or `login` authentication. Authentication credentials are never sent over unprotected transport; even an unauthenticated relay requires TLS. OAuth 2.0 and disabling certificate verification are not supported. Validate every recipient; multiple addresses are supported.

Slack uses an Incoming Webhook. In the full example set `notifications.slack.enabled` and a webhook environment/file reference. Messages disclose the diagnosis target and finding information to the chosen destination; review recipients and workspace/channel ownership first.

## GUI settings and outcomes

In **Settings**, enable the channels and conditions, configure SMTP fields and save. Store secrets with the password/webhook actions; saved values are not returned to the frontend as plaintext. Use the explicit test-notification action after saving. Windows desktop alerts apply to the Windows GUI, subject to OS permissions.

Inspect notification history for each channel. A successful diagnosis with a failed notification remains a successful diagnosis with a delivery problem. Known failed deliveries may be retried; uncertain sends are not blindly repeated. Exactly-once delivery during network failures is not guaranteed.

## Filter by CVSS category

Select notification categories independently for Slack and SMTP email in Settings, then save. Use **Critical only (9.0+)** to notify only scores of 9.0 or higher. **7.0+ (High)** selects Critical and High; **4.0+ (Medium)** selects Critical, High and Medium. The default remains 0.1 or higher. CLI equivalents are `levels: [critical, high]` and `levels: [critical, high, medium]`.

| Category | CVSS base score | Default |
| --- | --- | --- |
| Critical | 9.0–10.0 | ON |
| High | 7.0–8.9 | ON |
| Medium | 4.0–6.9 | ON |
| Low | 0.1–3.9 | ON |
| None | 0.0 | OFF |

The default is 0.1 or higher. Missing, invalid or unsupported CVSS data is separate from 0.0 and excluded by default. Enable **Also notify findings without CVSS data** to include it. Existing settings without these fields receive the same defaults.

For CLI use, configure each channel's `severity.levels`. This example selects Critical only for Slack and scores of 0.1 or higher for email:

```yaml
notifications:
  slack:
    severity:
      levels: [critical]
      include_unknown: false
  email:
    severity:
      levels: [critical, high, medium, low]
      include_unknown: false
```

Channel enablement, destinations and secret references must also be configured. `levels: []` excludes all scored findings. Include `none` to select 0.0. JSON configuration uses `includeUnknown`.

The filter applies to vulnerability notifications. Diagnosis results, actionable counts and CLI exit codes remain independent. Success, failure and test notifications use existing conditions; Windows desktop notifications are unaffected. Deferred and accepted-risk findings remain excluded. Broadening the filter does not resend all historical known findings; a score change alone does not create a new detection. Failed deliveries are retried only when they still match the current filter.
