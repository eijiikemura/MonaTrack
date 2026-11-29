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
