// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { Browser } from "@wailsio/runtime";
import { isHelpURL } from "./help-links";
import * as service from "../bindings/monatrack/internal/desktop/service";
import type { API } from "./contracts";
export const api: API = {
  ...service,
  OpenExternal: async (url) => {
    if (!isHelpURL(url)) throw new Error("external_link_failed");
    await Browser.OpenURL(url);
  },
  ListAssetHistory: async (id) => (await service.ListAssetHistory(id)) ?? [],
  GetAssetResults: async (id) => (await service.GetAssetResults(id)) ?? [],
  SendTestNotification: async () =>
    (await service.SendTestNotification()) ?? [],
  ListHistory: async () => (await service.ListHistory()) ?? [],
  GetHistory: async (id) => {
    const d = await service.GetHistory(id);
    return {
      ...d,
      changes: d.changes ?? [],
      notifications: d.notifications ?? [],
    };
  },
  GetSettings: async () => {
    const s = await service.GetSettings();
    return { ...s, excludedDirectories: s.excludedDirectories ?? [] };
  },
  GetState: async () => {
    const s = await service.GetState();
    return {
      ...s,
      scan: s.scan
        ? {
            ...s.scan,
            excluded: s.scan.excluded ?? [],
            targets: s.scan.targets ?? [],
            issues: s.scan.issues ?? [],
          }
        : null,
    };
  },
  GetReport: async () => {
    const r = await service.GetReport();
    return {
      ...r,
      packages: (r.packages ?? []).map((p) => ({
        ...p,
        findings: (p.findings ?? []).map((f) => ({
          ...f,
          aliases: f.aliases ?? [],
        })),
      })),
    };
  },
};
