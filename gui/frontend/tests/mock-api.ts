// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import type * as TriageWire from "../bindings/monatrack/internal/triage/models";
import type { Asset, SBOM, Overview } from "../src/contracts";
// Test-only backend; aliased by Vite exclusively in mode=e2e or by Vitest.
import type { API, CheckReport, Settings, State } from "../src/contracts";
const base: Settings = {
  notificationSeverity: {
    slack: {
      levels: ["critical", "high", "medium", "low"],
      includeUnknown: false,
    },
    email: {
      levels: ["critical", "high", "medium", "low"],
      includeUnknown: false,
    },
  },
  slackEnabled: false,
  desktopNotifications: false,
  historyLimit: 100,
  notificationConditions: { new: true, failure: true, success: false },
  emailEnabled: false,
  smtp: {
    host: "",
    port: 587,
    encryption: "starttls",
    auth: "none",
    username: "",
    from: "",
    fromName: "",
    to: [],
  },
  schemaVersion: 1,
  language: "ja",
  theme: "light",
  defaultTarget: "",
  excludedDirectories: [],
  scanTimeoutSeconds: 300,
  checkTimeoutSeconds: 600,
  maxFileSizeMB: 16,
  maxInodes: 100000,
};
let mockAssets: Asset[] = [];
let mockSBOMs: SBOM[] = [];
let mockDays = 30;
let handlingHistory: TriageWire.Change[] = [];
let handlingDecisions: TriageWire.Decision[] = [];
export const assetCalls: unknown[] = [];
function localAsset(): Asset {
  return {
    id: "local",
    name: "Local PC",
    type: "local-pc",
    description: "",
    enabled: true,
    createdAt: "2026-11-28T00:00:00Z",
    updatedAt: "2026-11-28T00:00:00Z",
  };
}
function overview(): Overview {
  return {
    catalog: {
      schemaVersion: 1,
      assets: mockAssets,
      sboms: mockSBOMs,
      staleDays: mockDays,
      lastBatchAt: null,
    },
    summaries: mockAssets.map((asset) => ({
      asset,
      sboms: mockSBOMs.filter((b) => b.assetId === asset.id).length,
      activeSboms: mockSBOMs.filter((b) => b.assetId === asset.id && b.active)
        .length,
      lastGeneratedAt: null,
      lastRegisteredAt: null,
      lastCheckAt: null,
      findings: 0,
      status: "not_checked",
      freshness: "unknown",
    })),
    uniqueVulnerabilities: 0,
    findings: 0,
    affectedAssets: 0,
    staleAssets: 0,
    activeSboms: mockSBOMs.filter((b) => b.active).length,
  };
}
let settings: Settings = structuredClone(base);
let state: State;
let report: CheckReport;
let timer: ReturnType<typeof setTimeout> | undefined;
export const calls: {
  external: string[];
  scan: unknown[];
  check: unknown[];
  exports: number;
  saves: unknown[];
} = { external: [], scan: [], check: [], exports: 0, saves: [] };
export function reset() {
  clearTimeout(timer);
  mockAssets = [localAsset()];
  mockSBOMs = [];
  mockDays = 30;
  handlingHistory = [];
  handlingDecisions = [];
  assetCalls.length = 0;
  settings = structuredClone(base);
  state = {
    job: {
      id: 0,
      kind: "",
      status: "idle",
      startedAt: "",
      completedAt: "",
      errorCode: "",
      done: 0,
      total: 0,
    },
    scan: null,
    check: null,
    automation: {
      historyProblem: "",
      notificationProblem: "",
      desktopAvailable: true,
      platform: "test",
    },
    settingsProblem: "",
  };
  report = { summary: null, packages: [] };
  calls.external = [];
  calls.scan = [];
  calls.check = [];
  calls.saves = [];
  calls.exports = 0;
}
reset();
export function setPlatform(platform: string) {
  state.automation.platform = platform;
}
const copy = <T>(v: T): T => structuredClone(v);
const finish = () => {
  state.job.status = "completed";
  state.job.completedAt = new Date().toISOString();
};
function applyHandling() {
  let suppressed = 0,
    active = 0;
  for (const p of report.packages) {
    p.suppressed = 0;
    for (const f of p.findings) {
      const d = handlingDecisions.find(
        (d) =>
          d.package === p.name &&
          d.version === p.version &&
          d.vulnerabilityId === f.id,
      );
      f.status = d?.status || "open";
      f.reason = d?.reason || "";
      f.suppressed = f.status === "deferred" || f.status === "accepted_risk";
      if (f.suppressed) {
        suppressed++;
        p.suppressed++;
      } else {
        active++;
      }
    }
  }
  if (report.summary) {
    report.summary.suppressed = suppressed;
    report.summary.findings = active;
    report.summary.uniqueVulnerabilities = active;
    report.summary.handlingRevision = String(handlingHistory.length);
    state.check = report.summary;
  }
}
export const api: API = {
  async OpenExternal(url) {
    calls.external.push(url);
  },
  async GetAppInfo() {
    return {
      name: "MonaTrack",
      version: "0.5.0-dev",
      license: "Apache License 2.0",
      copyright: "Copyright 2026 eiji ikemura",
      licenseText:
        "Apache License\nVersion 2.0, January 2004\nCopyright 2026 eiji ikemura\nLicensed under the Apache License, Version 2.0",
    };
  },
  async ListFindingStatuses() {
    return copy({
      schemaVersion: 1,
      decisions: handlingDecisions,
      history: handlingHistory,
    });
  },
  async SaveFindingStatus(input) {
    const decision: TriageWire.Decision = {
      ...input,
      key: "mock-rule",
      aliases: [],
      updatedAt: new Date().toISOString(),
    };
    const previous = handlingDecisions.find(
      (d) =>
        d.assetId === input.assetId &&
        d.package === input.package &&
        d.version === input.version &&
        d.vulnerabilityId === input.vulnerabilityId,
    );
    handlingHistory.push({
      decision,
      previousStatus: previous?.status || "open",
    });
    handlingDecisions = handlingDecisions
      .filter((d) => d !== previous)
      .concat(decision);
    applyHandling();
    return copy(decision);
  },

  async GetAssets() {
    return copy(overview());
  },
  async SaveAsset(input) {
    const a = {
      ...input,
      id: input.id || `asset-${mockAssets.length}`,
      createdAt: "2026-11-28T00:00:00Z",
      updatedAt: "2026-11-28T00:00:00Z",
    };
    mockAssets = mockAssets.filter((v) => v.id !== a.id).concat(a);
    return copy(a);
  },
  async DeleteAsset(id) {
    mockAssets = mockAssets.filter((a) => a.id !== id);
    mockSBOMs = mockSBOMs.filter((b) => b.assetId !== id);
  },
  async ImportAssetSBOM(input) {
    for (const b of mockSBOMs) {
      if (b.assetId === input.assetId && b.collection === input.collection)
        b.active = false;
    }
    const b: SBOM = {
      ...input,
      id: `sbom-${mockSBOMs.length}`,
      hash: "test-only-hash",
      format: "SPDX-2.3",
      generatedAt: null,
      registeredAt: "2026-11-28T00:00:00Z",
      packages: 3,
      tool: "Mock preview",
      active: true,
      scope: "mock",
    };
    mockSBOMs.push(b);
    return copy(b);
  },
  async GetAssetSBOM(id) {
    return {
      sbom: copy(mockSBOMs.find((b) => b.id === id)!),
      json: '{"spdxVersion":"SPDX-2.3"}',
    };
  },
  async ExportAssetSBOM() {
    return "/test/export.spdx.json";
  },
  async StartAssetCheck(input) {
    assetCalls.push(copy(input));
  },
  async ListAssetHistory() {
    return [];
  },
  async GetAssetResults() {
    return [];
  },
  async SetSBOMStaleDays(days) {
    mockDays = days;
  },

  async SaveSMTPPassword() {},
  async DeleteSMTPPassword() {},
  async GetSMTPPasswordStatus() {
    return { available: true, configured: false };
  },
  async SendTestNotification() {
    return [{ channel: "email", status: "sent", errorCode: "" }];
  },
  async ListHistory() {
    return report.summary
      ? [
          {
            id: "test-history",
            source: report.summary.source,
            completedAt: report.summary.completedAt,
            status: "completed",
            scheduled: false,
            errorCode: "",
            partial: false,
            findings: 1,
            new: 1,
            known: 0,
            resolved: 0,
            unverified: 0,
            notificationStatus: "none",
          },
        ]
      : [];
  },
  async GetHistory() {
    return {
      entry: (await api.ListHistory())[0],
      report: copy(report),
      changes: [
        {
          package: "example-package",
          identity: "npm:example-package",
          versions: ["1.0.0"],
          id: "GHSA-test-example",
          aliases: [],
          state: "new",
          eventId: "test-event",
          firstSeen: new Date().toISOString(),
        },
      ],
      notifications: [],
    };
  },
  async ExportHistorySBOM() {
    return "/test/history.spdx.json";
  },
  async GetSlackStatus() {
    return { configured: false, available: true };
  },
  async SaveSlackWebhook() {},
  async DeleteSlackWebhook() {},
  async RequestDesktopPermission() {
    return true;
  },
  async GetSettings() {
    return copy(settings);
  },
  async SaveSettings(value) {
    settings = copy(value);
    calls.saves.push(copy(value));
  },
  async GetState() {
    return copy(state);
  },
  async GetReport() {
    return copy(report);
  },
  async ChooseFolder() {
    return "/test/project";
  },
  async ChooseSBOM() {
    return "/test/sample.spdx.json";
  },
  async ExportSBOM() {
    calls.exports++;
    return "/test/export.spdx.json";
  },
  async StartScan(request) {
    calls.scan.push(copy(request));
    state.job = {
      id: state.job.id + 1,
      kind: "scan",
      status: "running",
      startedAt: new Date().toISOString(),
      completedAt: "",
      errorCode: "",
      done: 0,
      total: 0,
    };
    timer = setTimeout(() => {
      state.scan = {
        target: request.target,
        completedAt: new Date().toISOString(),
        status: "complete",
        packages: 3,
        unique: 3,
        excluded: request.excludedDirectories ?? [],
        issues: [],
        targets: [
          {
            path: "package-lock.json",
            extractor: "javascript/packagelockjson",
            packages: 3,
            unique: 3,
            issues: 0,
            status: "complete",
          },
        ],
      };
      finish();
    }, 350);
  },
  async StartCheck(request) {
    calls.check.push(copy(request));
    if (!request.allowNetwork) throw Error("network_consent_required");
    state.job = {
      id: state.job.id + 1,
      kind: "check",
      status: "running",
      startedAt: new Date().toISOString(),
      completedAt: "",
      errorCode: "",
      done: 0,
      total: 2,
    };
    timer = setTimeout(() => {
      const summary = {
        historyId: "test-history",
        newFindings: 1,
        knownFindings: 0,
        resolvedFindings: 0,
        unverifiedFindings: 0,
        source: request.sbom || state.scan?.target || "",
        completedAt: new Date().toISOString(),
        packages: 3,
        matched: 2,
        unmatched: 1,
        findings: 1,
        uniqueVulnerabilities: 1,
      };
      state.check = summary;
      state.job.done = 2;
      report = {
        summary,
        packages: [
          {
            name: "example-package",
            version: "1.0.0",
            ecosystem: "npm",
            skipReason: "",
            findings: [
              {
                id: "GHSA-test-example",
                summary:
                  "UI test advisory. This is not a real vulnerability result.",
                aliases: ["CVE-TEST-0000"],
                cvss: {
                  score: 9.8,
                  level: "critical",
                  version: "3.1",
                  source: "NVD",
                  vector: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H",
                  metrics: [
                    {
                      score: 9.8,
                      level: "critical",
                      version: "3.1",
                      source: "NVD",
                      vector: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H",
                    },
                  ],
                },
              },
            ],
          },
          {
            name: "matched-package",
            version: "2.0.0",
            ecosystem: "npm",
            skipReason: "",
            findings: [],
          },
          {
            name: "main",
            version: "0",
            ecosystem: "",
            skipReason: "missing purl; ecosystem cannot be inferred",
            findings: [],
          },
        ],
      };
      applyHandling();
      finish();
    }, 350);
  },
  async Cancel() {
    clearTimeout(timer);
    state.job.status = "cancelled";
    state.job.errorCode = "cancelled";
    state.job.completedAt = new Date().toISOString();
  },
};
