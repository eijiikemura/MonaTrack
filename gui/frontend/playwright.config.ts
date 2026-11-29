// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "./tests/e2e",
  fullyParallel: false,
  use: {
    baseURL: "http://127.0.0.1:9246",
    viewport: { width: 1280, height: 900 },
    launchOptions: { executablePath: process.env.MONATRACK_CHROME_PATH },
  },
  webServer: {
    command: "npm run dev -- --port 9246 --mode e2e",
    url: "http://127.0.0.1:9246",
    reuseExistingServer: false,
  },
  reporter: "list",
});
