// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import wails from "@wailsio/runtime/plugins/vite";
import { fileURLToPath } from "node:url";
export default defineConfig(({ mode }) => ({
  server: { host: "127.0.0.1", port: 9245, strictPort: true },
  plugins: [react(), wails("./bindings")],
  resolve: {
    alias: {
      "@/api": fileURLToPath(
        new URL(
          mode === "e2e" ? "./tests/mock-api.ts" : "./src/api.ts",
          import.meta.url,
        ),
      ),
    },
  },
}));
