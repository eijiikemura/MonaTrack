---
title: "Review diagnosis history"
description: "History records what was checked, when it completed, the collection scope, results and notification outcomes. Compare like-for-like scopes rather than treating all scans as one stream."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

History records what was checked, when it completed, the collection scope, results and notification outcomes. Compare like-for-like scopes rather than treating all scans as one stream.

## Read history from the CLI

```sh
monatrack history list --config config.yaml
monatrack history list --config config.yaml --json
monatrack history show --id <diagnosis-id> --config config.yaml
```

`list` can return a JSON array; `show` returns detailed JSON. Use an ID from the list, not a file-system path. Reuse the same `data_dir` as the run being investigated. With standalone `check --sbom`, use `--config` when you want that run saved in the chosen history store.

## Use the GUI

Open **Diagnosis history** (the clock icon), choose a record and inspect its source, timestamps, result status, differences and notification outcomes. Asset details also expose asset-specific history and latest results. Old successful results should not be mistaken for a successful current run when the latest attempt failed.

## Understand differences

- **New:** a newly observed finding in this comparison scope.
- **Known:** a finding present in the previous baseline.
- **Resolved:** a previously observed finding no longer present in a successfully matched, comparable package scope.
- **Unverified:** there is insufficient coverage to establish resolution.

Missing inventory and partial collection cannot establish that a vulnerability was fixed. A new source or collection has its own baseline. Response statuses such as deferred are independent of these differences.

## Retention and evidence

The default history limit is 100; configuration supports 1–200 records. Saved asset SBOM originals and latest asset results are kept independently from history pruning. Notification deliveries and failed/uncertain attempts are recorded to avoid blindly repeating known sends. Back up the full data directory rather than only a screenshot of the history table.
