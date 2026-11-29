// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { useState } from "react";
import {
  Alert,
  Box,
  Button,
  Checkbox,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControlLabel,
  MenuItem,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import { api } from "@/api";
import type { Finding } from "./contracts";
import type { Change } from "../bindings/monatrack/internal/triage/models";
const ja = {
  status: "対応ステータス",
  open: "未対応",
  in_progress: "対応中",
  deferred: "保留",
  accepted_risk: "リスク受容",
  edit: "対応ステータスを変更",
  reason: "判断理由・代替対策",
  save: "保存",
  cancel: "キャンセル",
  error:
    "対応ステータスを保存できませんでした。入力と保存先を確認してください。",
  help: "保留・リスク受容は通常の要対応判定と脆弱性通知から除外します。資産・パッケージ・バージョン・脆弱性の組み合わせに適用し、検出記録は保持します。別の脆弱性を見つけるためパッケージ照合は継続します。",
  show: "保留・リスク受容も表示",
  count: "保留・リスク受容",
  history: "変更履歴（直近20件）",
  historyError: "変更履歴を読み込めませんでした。",
  historical: "診断履歴のステータスは診断時点の記録です。",
  required: "保留・リスク受容には理由が必要です。",
};
const en: Record<keyof typeof ja, string> = {
  status: "Handling status",
  open: "Open",
  in_progress: "In progress",
  deferred: "Deferred",
  accepted_risk: "Risk accepted",
  edit: "Change handling status",
  reason: "Reason / compensating controls",
  save: "Save",
  cancel: "Cancel",
  error: "Unable to save handling status. Check the input and storage.",
  help: "Deferred and accepted risks are excluded from action counts and vulnerability alerts for this asset, package, version and vulnerability. Evidence is retained. Package queries continue to discover other vulnerabilities.",
  show: "Show deferred and accepted risks",
  count: "Deferred / accepted",
  history: "Change history (last 20)",
  historyError: "Unable to load change history.",
  historical: "Historical reports show handling status at diagnosis time.",
  required: "A reason is required for deferral or risk acceptance.",
};
export const triageText = (language: string) => (key: keyof typeof ja) =>
  (language === "en" ? en : ja)[key];
export function HeldToggle({
  language,
  count,
  checked,
  onChange,
}: {
  language: string;
  count: number;
  checked: boolean;
  onChange: (v: boolean) => void;
}) {
  const t = triageText(language);
  if (!count) return null;
  return (
    <Box>
      <Chip
        size="small"
        color="warning"
        variant="outlined"
        label={`${t("count")}: ${count}`}
      />
      <FormControlLabel
        control={
          <Checkbox checked={checked} onChange={(_, v) => onChange(v)} />
        }
        label={t("show")}
      />
    </Box>
  );
}
export function FindingStatus({
  language,
  assetId,
  ecosystem,
  name,
  version,
  finding,
  disabled,
  onChanged,
}: {
  language: string;
  assetId: string;
  ecosystem: string;
  name: string;
  version: string;
  finding: Pick<Finding, "id" | "status" | "reason" | "suppressed">;
  disabled?: boolean;
  onChanged: () => Promise<void>;
}) {
  const t = triageText(language);
  const [open, setOpen] = useState(false);
  const [status, setStatus] = useState(finding.status || "open");
  const [reason, setReason] = useState(finding.reason || "");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState(false);
  const [history, setHistory] = useState<Change[]>([]);
  const [historyError, setHistoryError] = useState(false);
  const held = status === "deferred" || status === "accepted_risk";
  const label = (v: string) =>
    t(
      (v in { open: 1, in_progress: 1, deferred: 1, accepted_risk: 1 }
        ? v
        : "open") as "open",
    );
  const show = async () => {
    setStatus(finding.status || "open");
    setReason(finding.reason || "");
    setError(false);
    setHistory([]);
    setHistoryError(false);
    setOpen(true);
    try {
      const data = await api.ListFindingStatuses();
      setHistory(
        (data.history ?? [])
          .filter(
            (h) =>
              h.decision.assetId === assetId &&
              h.decision.ecosystem === ecosystem &&
              h.decision.package === name &&
              h.decision.version === version &&
              (h.decision.vulnerabilityId === finding.id ||
                (h.decision.aliases ?? []).includes(finding.id)),
          )
          .slice(-20)
          .reverse(),
      );
    } catch {
      setHistoryError(true);
    }
  };
  return (
    <Box sx={{ mt: 1 }}>
      <Stack
        direction="row"
        spacing={1}
        sx={{ alignItems: "center", flexWrap: "wrap" }}
      >
        <Chip
          size="small"
          variant="outlined"
          color={finding.suppressed ? "warning" : "default"}
          label={label(finding.status || "open")}
        />
        <Button
          size="small"
          disabled={disabled || pending}
          aria-label={`${t("edit")}: ${finding.id}`}
          onClick={() => void show()}
        >
          {t("edit")}
        </Button>
      </Stack>
      {finding.reason && (
        <Typography
          variant="body2"
          sx={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}
        >
          {finding.reason}
        </Typography>
      )}
      <Dialog
        open={open}
        onClose={() => !pending && setOpen(false)}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>
          {t("status")}: {finding.id}
        </DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <Typography>
              {name} {version}
            </Typography>
            <Alert severity="info">{t("help")}</Alert>
            {error && <Alert severity="error">{t("error")}</Alert>}
            <TextField
              select
              label={t("status")}
              value={status}
              onChange={(e) => setStatus(e.target.value)}
            >
              {(
                ["open", "in_progress", "deferred", "accepted_risk"] as const
              ).map((v) => (
                <MenuItem key={v} value={v}>
                  {label(v)}
                </MenuItem>
              ))}
            </TextField>
            <TextField
              label={t("reason")}
              multiline
              minRows={3}
              required={held}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              helperText={held ? t("required") : undefined}
              slotProps={{ htmlInput: { maxLength: 4096 } }}
            />
            <Typography variant="subtitle2">{t("history")}</Typography>
            {historyError && (
              <Alert severity="warning">{t("historyError")}</Alert>
            )}
            {history.map((h, i) => (
              <Box key={i}>
                <Typography variant="body2">
                  {new Date(h.decision.updatedAt).toLocaleString(
                    language === "en" ? "en-US" : "ja-JP",
                  )}{" "}
                  · {label(h.previousStatus)} → {label(h.decision.status)}
                </Typography>
                <Typography variant="body2" sx={{ whiteSpace: "pre-wrap" }}>
                  {h.decision.reason}
                </Typography>
              </Box>
            ))}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button disabled={pending} onClick={() => setOpen(false)}>
            {t("cancel")}
          </Button>
          <Button
            disabled={
              pending ||
              !!disabled ||
              (held && !reason.trim()) ||
              reason.length > 4096
            }
            onClick={() =>
              void (async () => {
                setPending(true);
                setError(false);
                try {
                  await api.SaveFindingStatus({
                    assetId,
                    ecosystem,
                    package: name,
                    version,
                    vulnerabilityId: finding.id,
                    status,
                    reason,
                  });
                  await onChanged();
                  setOpen(false);
                } catch {
                  setError(true);
                } finally {
                  setPending(false);
                }
              })()
            }
          >
            {t("save")}
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
}
