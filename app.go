// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0

// Package monatrack provides the application's shared identity and license.
package monatrack

import _ "embed"

// Version is set from the release tag with -ldflags at build time.
var Version = "0.5.0-dev"
const Copyright = "Copyright 2026 eiji ikemura"
const License = "Apache License 2.0"

//go:embed LICENSE
var LicenseText string
