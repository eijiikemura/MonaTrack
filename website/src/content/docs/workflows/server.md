---
title: "Run unattended server checks"
description: "The Linux CLI runs once and exits. Combine it with cron or systemd timers to collect current system inventory, diagnose it and optionally notify. MonaTrack does not create these scheduler registrations for you."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

The Linux CLI runs once and exits. Combine it with cron or systemd timers to collect current system inventory, diagnose it and optionally notify. MonaTrack does not create these scheduler registrations for you.

## Prepare the service user's files

Place the matching CLI binary at a stable absolute path, for example `/opt/monatrack/monatrack`. Create a configuration owned by the execution user with an absolute, writable `data_dir`. Keep SMTP/webhook secrets outside the committed config and make them available non-interactively. Test the exact command under that user first.

```sh
/opt/monatrack/monatrack check --system \
  --config /home/operator/.config/monatrack/config.yaml \
  --timeout 10m --notify --json
```

The command refreshes system inventory on every run. To check application manifests as well, scan the explicit application folder as a separate collection; system package inventories do not include every application dependency.

## Example cron entry

```text
0 3 * * * /opt/monatrack/monatrack check --system --config /home/operator/.config/monatrack/config.yaml --timeout 10m --notify --json > /home/operator/monatrack-result.json 2> /home/operator/monatrack-errors.log
```

This replaces the latest output/log files on each run. Configure log retention/rotation separately. Use absolute paths and check scheduler environment variables: interactive shell profiles are not a reliable secret source for cron.

## Example systemd oneshot

```ini
[Unit]
Description=MonaTrack inventory diagnosis

[Service]
Type=oneshot
User=operator
ExecStart=/opt/monatrack/monatrack check --system --config /home/operator/.config/monatrack/config.yaml --timeout 10m --notify --json
SuccessExitStatus=1 3
```

Use a corresponding timer with your intended `OnCalendar` and, if desired, `Persistent=true`. Exit 1 and 3 are classified results rather than execution failures here; they still require review. Codes with notification failure bit 4 remain failures. System-wide unit installation is an administrator deployment choice; a user-level timer is also possible with a suitable execution context.

## Operational review

Review JSON results, exit codes and notification history, not only whether the scheduler ran. A malformed RPM identity or unmatched package is not a clean report. Avoid overlapping jobs; shared execution locks may make a competing invocation fail rather than run concurrently.
