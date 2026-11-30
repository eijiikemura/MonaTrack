// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import type * as TriageWire from "../bindings/monatrack/internal/triage/models";
import type * as AssetWire from "../bindings/monatrack/internal/assets/models";
import type * as Wire from "../bindings/monatrack/internal/desktop/models";
// Normalize nullable Go slices once at the bridge, rather than weakening UI types.
export type Settings = Omit<Wire.Settings, "excludedDirectories"> & {
  excludedDirectories: string[];
};
export type ScanSummary = Omit<
  Wire.ScanSummary,
  "excluded" | "targets" | "issues"
> & { excluded: string[]; targets: Wire.Target[]; issues: Wire.Issue[] };
export type Finding = Omit<Wire.Finding, "aliases" | "cvss"> & {
  aliases: string[];
  cvss?: Wire.Finding["cvss"];
};
export type PackageResult = Omit<Wire.PackageResult, "findings"> & {
  findings: Finding[];
};
export type CheckReport = Omit<Wire.CheckReport, "packages"> & {
  packages: PackageResult[];
};
export type State = Omit<Wire.State, "scan"> & { scan: ScanSummary | null };
export type {
  CheckSummary,
  ScanRequest,
  CheckRequest,
  Target,
  Issue,
} from "../bindings/monatrack/internal/desktop/models";
export interface API {
  OpenExternal(url: string): Promise<void>;
  GetAppInfo(): Promise<Wire.AppInfo>;
  SaveFindingStatus(request: TriageWire.Request): Promise<TriageWire.Decision>;
  ListFindingStatuses(): Promise<TriageWire.Database>;
  GetAssets(): Promise<AssetWire.Overview>;
  SaveAsset(input: AssetWire.AssetInput): Promise<AssetWire.Asset>;
  DeleteAsset(id: string): Promise<void>;
  ImportAssetSBOM(input: AssetWire.ImportRequest): Promise<AssetWire.SBOM>;
  GetAssetSBOM(id: string): Promise<AssetWire.Detail>;
  ExportAssetSBOM(id: string): Promise<string>;
  StartAssetCheck(input: AssetWire.CheckRequest): Promise<void>;
  ListAssetHistory(id: string): Promise<Wire.HistorySummary[]>;
  GetAssetResults(id: string): Promise<Wire.HistoryDetail[]>;
  SetSBOMStaleDays(days: number): Promise<void>;

  ListHistory(): Promise<Wire.HistorySummary[]>;
  GetHistory(id: string): Promise<Wire.HistoryDetail>;
  ExportHistorySBOM(id: string): Promise<string>;
  GetSMTPPasswordStatus(): Promise<Wire.SecretStatus>;
  SaveSMTPPassword(value: string): Promise<void>;
  DeleteSMTPPassword(): Promise<void>;
  SendTestNotification(): Promise<
    { channel: string; status: string; errorCode: string }[]
  >;
  GetSlackStatus(): Promise<Wire.SecretStatus>;
  SaveSlackWebhook(value: string): Promise<void>;
  DeleteSlackWebhook(): Promise<void>;
  RequestDesktopPermission(): Promise<boolean>;
  GetSettings(): Promise<Settings>;
  SaveSettings(settings: Settings): Promise<void>;
  GetState(): Promise<State>;
  GetReport(): Promise<CheckReport>;
  ChooseFolder(): Promise<string>;
  ChooseSBOM(): Promise<string>;
  ExportSBOM(): Promise<string>;
  StartScan(request: Wire.ScanRequest): Promise<void>;
  StartCheck(request: Wire.CheckRequest): Promise<void>;
  Cancel(): Promise<void>;
}

export type {
  HistorySummary,
  HistoryDetail,
} from "../bindings/monatrack/internal/desktop/models";

export type {
  Overview,
  Asset,
  AssetInput,
  SBOM,
  Summary as AssetSummary,
} from "../bindings/monatrack/internal/assets/models";
