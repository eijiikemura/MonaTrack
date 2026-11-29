// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"monatrack/internal/cli"
	"monatrack/internal/osv"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, osv.NewClient())
	stop()
	os.Exit(code)
}
