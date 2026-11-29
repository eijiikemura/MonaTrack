// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { useEffect, useState } from "react";
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Checkbox,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControlLabel,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from "@mui/material";
import { EmailSettings } from "./EmailSettings";
import { api } from "@/api";
import type { Settings, HistoryDetail, HistorySummary } from "./contracts";
import { translator, errorKey } from "./i18n";
import type { Key } from "./i18n";
type T = (key: Key) => string;
export function AutomationSettings({
  draft,
  saved,
  desktopAvailable,
  setDraft,
  t,
  disabled,
}: {
  draft: Settings;
  saved: Settings;
  desktopAvailable: boolean;
  setDraft: React.Dispatch<React.SetStateAction<Settings>>;
  t: T;
  disabled: boolean;
}) {
  const [consent, setConsent] = useState(false),
    [webhook, setWebhook] = useState(""),
    [secret, setSecret] = useState<boolean | null>(null),
    [pending, setPending] = useState(false),
    [message, setMessage] = useState<Key | null>(null);
  const run = async (fn: () => Promise<void>) => {
    setPending(true);
    setMessage(null);
    try {
      await fn();
    } catch (e) {
      setMessage(errorKey(e));
    } finally {
      setPending(false);
    }
  };
  const lock = disabled || pending;
  return (
    <Card>
      <CardContent className="form-card">
        <Stack spacing={2}>
          <Typography variant="h6">{t("automationTitle")}</Typography>
          <Typography variant="body2" color="text.secondary">
            {t("automationHelp")}
          </Typography>
          <FormControlLabel
            control={
              <Checkbox
                checked={draft.scheduleEnabled}
                disabled={lock}
                onChange={(_, on) => {
                  if (on) setConsent(true);
                  else
                    setDraft((d) => ({
                      ...d,
                      scheduleEnabled: false,
                      scheduleConsent: false,
                    }));
                }}
              />
            }
            label={t("scheduleEnabled")}
          />
          <TextField
            label={t("scheduleInterval")}
            type="number"
            value={draft.scheduleIntervalMinutes}
            onChange={(e) =>
              setDraft((d) => ({
                ...d,
                scheduleIntervalMinutes: Number(e.target.value),
              }))
            }
            slotProps={{ htmlInput: { min: 5, max: 10080 } }}
          />
          <TextField
            label={t("historyLimit")}
            type="number"
            value={draft.historyLimit}
            onChange={(e) =>
              setDraft((d) => ({ ...d, historyLimit: Number(e.target.value) }))
            }
            slotProps={{ htmlInput: { min: 1, max: 200 } }}
          />
          <Alert severity="info">{t("scheduleScopeHelp")}</Alert>
          <Typography variant="h6">{t("notificationsTitle")}</Typography>
          <Typography variant="body2">{t("notificationsHelp")}</Typography>
          <FormControlLabel
            control={
              <Checkbox
                checked={draft.slackEnabled}
                disabled={lock}
                onChange={(_, v) =>
                  setDraft((d) => ({ ...d, slackEnabled: v }))
                }
              />
            }
            label={t("slackEnabled")}
          />
          <TextField
            type="password"
            autoComplete="off"
            label={t("webhookLabel")}
            value={webhook}
            onChange={(e) => setWebhook(e.target.value)}
            helperText={t("secretHelp")}
          />
          <Stack direction="row" spacing={1} sx={{ flexWrap: "wrap" }}>
            <Button
              disabled={lock || !webhook}
              onClick={() =>
                void run(async () => {
                  await api.SaveSlackWebhook(webhook);
                  setWebhook("");
                  setSecret(true);
                  setMessage("secretSaved");
                })
              }
            >
              {t("saveSecret")}
            </Button>
            <Button
              disabled={lock}
              onClick={() =>
                void run(async () => {
                  const v = await api.GetSlackStatus();
                  if (!v.available) throw Error("secret_unavailable");
                  setSecret(v.configured);
                })
              }
            >
              {t("secretStatus")}
            </Button>
            <Button
              disabled={lock}
              onClick={() =>
                void run(async () => {
                  await api.DeleteSlackWebhook();
                  setWebhook("");
                  setSecret(false);
                })
              }
            >
              {t("deleteSecret")}
            </Button>
          </Stack>
          {secret !== null && (
            <Typography variant="body2">
              {t(secret ? "secretConfigured" : "secretMissing")}
            </Typography>
          )}
          <FormControlLabel
            control={
              <Checkbox
                checked={draft.desktopNotifications}
                disabled={
                  lock || (!desktopAvailable && !draft.desktopNotifications)
                }
                onChange={(_, v) => {
                  if (!v) {
                    setDraft((d) => ({ ...d, desktopNotifications: false }));
                    return;
                  }
                  void run(async () => {
                    if (!(await api.RequestDesktopPermission()))
                      throw Error("notification_permission_required");
                    setDraft((d) => ({ ...d, desktopNotifications: true }));
                  });
                }}
              />
            }
            label={t("desktopNotifications")}
          />
          <EmailSettings
            draft={draft}
            setDraft={setDraft}
            saved={saved}
            t={t}
            disabled={lock}
          />
          {message && (
            <Alert severity={message === "secretSaved" ? "success" : "info"}>
              {t(message)}
            </Alert>
          )}
        </Stack>
      </CardContent>
      <Dialog open={consent} onClose={() => setConsent(false)}>
        <DialogTitle>{t("scheduleConsentTitle")}</DialogTitle>
        <DialogContent>
          <Typography>{t("scheduleConsentBody")}</Typography>
          <Typography sx={{ mt: 2, overflowWrap: "anywhere" }}>
            {draft.defaultTarget || t("target_required")}
          </Typography>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setConsent(false)}>{t("cancel")}</Button>
          <Button
            disabled={!draft.defaultTarget.trim()}
            onClick={() => {
              setDraft((d) => ({
                ...d,
                scheduleEnabled: true,
                scheduleConsent: true,
              }));
              setConsent(false);
            }}
          >
            {t("agreeSchedule")}
          </Button>
        </DialogActions>
      </Dialog>
    </Card>
  );
}
export function HistoryPage({ language }: { language: string }) {
  const t = translator(language),
    [rows, setRows] = useState<HistorySummary[]>([]),
    [detail, setDetail] = useState<HistoryDetail | null>(null),
    [error, setError] = useState<Key | null>(null),
    [pending, setPending] = useState(false);
  const refresh = async () => {
    try {
      setRows(await api.ListHistory());
      setError(null);
    } catch (e) {
      setError(errorKey(e));
    }
  };
  useEffect(() => {
    void refresh();
    const timer = setInterval(() => void refresh(), 3000);
    return () => clearInterval(timer);
  }, []);
  const date = (v: string) =>
    v ? new Date(v).toLocaleString(language === "ja" ? "ja-JP" : "en-US") : "—";
  const status = (value: string) =>
    t(
      (
        {
          new: "findingNew",
          known: "findingKnown",
          resolved: "findingResolved",
          unverified: "findingUnverified",
          sent: "notificationSent",
          sending: "notificationUnknown",
          unknown: "notificationUnknown",
          failed: "requestFailed",
          none: "notificationNone",
          test: "testNotificationRecord",
          completed: "complete",
          cancelled: "cancelled",
        } as Record<string, Key>
      )[value] || "requestFailed",
    );
  return (
    <Stack spacing={2}>
      <Typography variant="h4">{t("history")}</Typography>
      <Typography color="text.secondary">{t("historyHelp")}</Typography>
      <Button onClick={() => void refresh()}>{t("refreshHistory")}</Button>
      {error && <Alert severity="warning">{t(error)}</Alert>}
      <Card sx={{ overflowX: "auto" }}>
        <Table>
          <TableHead>
            <TableRow>
              {[
                "completedAt",
                "targetFolder",
                "status",
                "findingNew",
                "findingKnown",
                "findingResolved",
                "findingUnverified",
                "notificationsTitle",
              ].map((k) => (
                <TableCell key={k}>{t(k as Key)}</TableCell>
              ))}
            </TableRow>
          </TableHead>
          <TableBody>
            {rows.map((r) => (
              <TableRow key={r.id} hover sx={{ cursor: "pointer" }}>
                <TableCell>
                  <Button
                    onClick={() => {
                      setPending(true);
                      void api
                        .GetHistory(r.id)
                        .then(setDetail)
                        .catch((e) => setError(errorKey(e)))
                        .finally(() => setPending(false));
                    }}
                    disabled={pending}
                  >
                    {date(r.completedAt)}
                  </Button>
                </TableCell>
                <TableCell sx={{ maxWidth: 240, overflowWrap: "anywhere" }}>
                  {r.source}
                  <Typography variant="caption" sx={{ display: "block" }}>
                    {r.status === "test"
                      ? t("testNotificationRecord")
                      : r.scheduled
                        ? t("scheduledCheck")
                        : t("manualCheck")}
                  </Typography>
                </TableCell>
                <TableCell>
                  {status(r.status)}
                  {r.partial && ` / ${t("partial")}`}
                </TableCell>
                <TableCell>{r.new}</TableCell>
                <TableCell>{r.known}</TableCell>
                <TableCell>{r.resolved}</TableCell>
                <TableCell>{r.unverified}</TableCell>
                <TableCell>{status(r.notificationStatus)}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {!rows.length && (
          <Typography sx={{ p: 3 }}>{t("historyEmpty")}</Typography>
        )}
      </Card>
      <Dialog
        open={!!detail}
        onClose={() => setDetail(null)}
        maxWidth="lg"
        fullWidth
      >
        <DialogTitle>{t("historyDetail")}</DialogTitle>
        <DialogContent>
          {detail && (
            <Stack spacing={2}>
              <Typography sx={{ overflowWrap: "anywhere" }}>
                {detail.entry.source}
              </Typography>
              <Typography>
                {date(detail.entry.completedAt)} / {status(detail.entry.status)}
              </Typography>
              {detail.entry.errorCode && (
                <Alert severity="warning">
                  {t(errorKey(detail.entry.errorCode))}
                </Alert>
              )}
              <Alert severity="info">{t("historyDiffHelp")}</Alert>
              <Box sx={{ overflowX: "auto" }}>
                <Table>
                  <TableHead>
                    <TableRow>
                      {["packages", "vulnerabilityID", "status"].map((k) => (
                        <TableCell key={k}>{t(k as Key)}</TableCell>
                      ))}
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {(detail.changes ?? []).map((c, i) => (
                      <TableRow key={i}>
                        <TableCell>
                          {c.package}
                          <Typography
                            variant="caption"
                            sx={{ display: "block" }}
                          >
                            {c.identity} / {(c.versions ?? []).join(", ")}
                          </Typography>
                        </TableCell>
                        <TableCell>{c.id}</TableCell>
                        <TableCell>{status(c.state)}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </Box>
              <Typography variant="body2">
                {t("matchedPackages")}: {detail.report.summary?.matched ?? 0} /{" "}
                {t("unmatchedCount")}: {detail.report.summary?.unmatched ?? 0}
              </Typography>
              {(detail.notifications ?? []).map((n, i) => (
                <Alert
                  severity={n.status === "sent" ? "success" : "warning"}
                  key={i}
                >
                  {n.channel} / {status(n.status)}
                  {n.errorCode && ` / ${t(errorKey(n.errorCode))}`}
                </Alert>
              ))}
            </Stack>
          )}
        </DialogContent>
        <DialogActions>
          <Button
            disabled={pending || detail?.entry.status !== "completed"}
            onClick={() => {
              if (!detail) return;
              setPending(true);
              void api
                .ExportHistorySBOM(detail.entry.id)
                .catch((e) => setError(errorKey(e)))
                .finally(() => setPending(false));
            }}
          >
            {t("exportSBOM")}
          </Button>
          <Button onClick={() => setDetail(null)}>{t("close")}</Button>
        </DialogActions>
      </Dialog>
    </Stack>
  );
}
