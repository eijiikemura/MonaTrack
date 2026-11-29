---
title: "Interpret vulnerability diagnosis"
description: "A diagnosis queries OSV.dev using supported package ecosystems, names and exact versions. It does not execute an exploit, scan network ports, or confirm whether a vulnerability is reachable in your deployment."
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

A diagnosis queries OSV.dev using supported package ecosystems, names and exact versions. It does not execute an exploit, scan network ports, or confirm whether a vulnerability is reachable in your deployment.

## Select one diagnosis target

```sh
monatrack check --sbom app.spdx.json --config config.yaml --json
monatrack check --asset <asset-id> --config config.yaml --json
monatrack check --sbom-id <sbom-id> --config config.yaml --json
monatrack check --all --config config.yaml --json
```

Choose exactly one selector. `--system` is an alternative that collects before checking. Asset and all-asset checks use stored SBOMs; they do not remotely scan those computers.

## Review in this order

1. Check whether the run completed, failed, was cancelled or had partial collection.
2. Review unmatched packages and the original collection scope.
3. Review actionable findings, IDs and upstream references.
4. Compare with the prior successful scope, then inspect held findings and their reasons.

A diagnosis can contain both findings and unmatched packages. Exit 1 indicates actionable findings, including when some packages remain unmatched. Exit 3 indicates incomplete matching/collection without actionable findings. Notification failures add a separate bit; see [CLI reference](../../reference/cli/).

## Matching boundaries

Imported language purls include npm, PyPI, Go, Maven, NuGet, crates.io and RubyGems when their identifiers and qualifiers are usable. OS package matching additionally needs distro and source information. Debian/Ubuntu binary versions may differ from the source version queried; the installed version is retained in the result data. Alpine uses the origin package. RPM inventory and unsupported Windows identities remain unmatched.

The SCALIBR converter also adds an aggregate `main` package without a matching purl. This can make the diagnosis partial even if real package queries complete.

## Errors and evidence

The client supports timeouts, bounded retries and pagination. A timeout or API failure is not a clean diagnosis. Retain the failed history record, inspect the error code and rerun once the cause is corrected. A completed check with no actionable findings only means none were found within the matched scope, with held findings excluded.
