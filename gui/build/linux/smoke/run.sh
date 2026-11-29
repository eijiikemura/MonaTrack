#!/bin/sh
# Copyright 2026 eiji ikemura
# SPDX-License-Identifier: Apache-2.0
set -eu
export XDG_RUNTIME_DIR=/tmp/monatrack-runtime
mkdir -p "$XDG_RUNTIME_DIR"
chmod 700 "$XDG_RUNTIME_DIR"
export GTK_A11Y=none
export GDK_BACKEND=x11
export LIBGL_ALWAYS_SOFTWARE=1
export WEBKIT_DISABLE_COMPOSITING_MODE=1
# Container smoke test only; never use this in the distributed application.
export WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1
exec dbus-run-session -- xvfb-run -a -s '-screen 0 1280x960x24' sh -c '
 /app/monatrack-gui-linux-arm64 --config /tmp/monatrack-profile/settings.json > /out/linux-gui.log 2>&1 &
 app_pid=$!
 trap "kill $app_pid 2>/dev/null || true" EXIT
 sleep 8
 kill -0 "$app_pid"
 import -window root /out/gui-linux-arm64.png
 kill -TERM "$app_pid"
 sleep 2
 if kill -0 "$app_pid" 2>/dev/null; then
  echo "SIGTERM did not exit within two seconds; forcing test process shutdown" >> /out/linux-gui.log
  kill -KILL "$app_pid"
 fi
 wait "$app_pid" || true
'
