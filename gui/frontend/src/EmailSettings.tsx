// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { useState } from "react";
import {
  Alert,
  Button,
  Checkbox,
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
import {
  NotificationSeveritySettings,
  defaultNotificationFilters,
} from "./NotificationSeveritySettings";
import type { Settings } from "./contracts";
import { errorKey } from "./i18n";
import type { Key } from "./i18n";
export function EmailSettings({
  draft,
  setDraft,
  saved,
  t,
  disabled,
}: {
  draft: Settings;
  setDraft: React.Dispatch<React.SetStateAction<Settings>>;
  saved: Settings;
  t: (key: Key) => string;
  disabled: boolean;
}) {
  const [password, setPassword] = useState(""),
    [pending, setPending] = useState(false),
    [message, setMessage] = useState<Key | null>(null),
    [configured, setConfigured] = useState<boolean | null>(null),
    [confirm, setConfirm] = useState(false),
    [results, setResults] = useState<
      { channel: string; status: string; errorCode: string }[]
    >([]);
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
  const change = (
    key: keyof Settings["smtp"],
    value: string | number | string[],
  ) => setDraft((d) => ({ ...d, smtp: { ...d.smtp, [key]: value } }));
  const lock = disabled || pending;
  return (
    <Stack spacing={2}>
      <Typography variant="h6">{t("notificationConditions")}</Typography>
      {(["new", "failure", "success"] as const).map((key) => (
        <FormControlLabel
          key={key}
          control={
            <Checkbox
              checked={draft.notificationConditions[key]}
              disabled={lock}
              onChange={(_, v) =>
                setDraft((d) => ({
                  ...d,
                  notificationConditions: {
                    ...d.notificationConditions,
                    [key]: v,
                  },
                }))
              }
            />
          }
          label={t(
            (
              {
                new: "notifyNew",
                failure: "notifyFailure",
                success: "notifySuccess",
              } as const
            )[key],
          )}
        />
      ))}
      <Alert severity="info">{t("firstDetectionPolicy")}</Alert>
      <Typography variant="h6">{t("emailSettings")}</Typography>
      <FormControlLabel
        control={
          <Checkbox
            checked={draft.emailEnabled}
            disabled={lock}
            onChange={(_, v) => setDraft((d) => ({ ...d, emailEnabled: v }))}
          />
        }
        label={t("emailEnabled")}
      />
      <NotificationSeveritySettings
        channel="email"
        value={draft.notificationSeverity?.email}
        language={saved.language}
        disabled={lock}
        onChange={(value) =>
          setDraft((d) => ({
            ...d,
            notificationSeverity: {
              ...(d.notificationSeverity ?? defaultNotificationFilters()),
              email: value,
            },
          }))
        }
      />
      <TextField
        label={t("smtpHost")}
        value={draft.smtp.host}
        onChange={(e) => change("host", e.target.value)}
      />
      <TextField
        label={t("smtpPort")}
        type="number"
        value={draft.smtp.port}
        onChange={(e) => change("port", Number(e.target.value))}
        slotProps={{ htmlInput: { min: 1, max: 65535 } }}
      />
      <TextField
        select
        label={t("smtpEncryption")}
        value={draft.smtp.encryption}
        onChange={(e) => change("encryption", e.target.value)}
      >
        <MenuItem value="starttls">STARTTLS</MenuItem>
        <MenuItem value="tls">TLS</MenuItem>
      </TextField>
      <TextField
        select
        label={t("smtpAuth")}
        value={draft.smtp.auth}
        onChange={(e) => change("auth", e.target.value)}
      >
        <MenuItem value="none">{t("smtpNoAuth")}</MenuItem>
        <MenuItem value="plain">AUTH PLAIN</MenuItem>
        <MenuItem value="login">AUTH LOGIN</MenuItem>
      </TextField>
      <TextField
        autoComplete="off"
        label={t("smtpUsername")}
        value={draft.smtp.username}
        onChange={(e) => change("username", e.target.value)}
      />
      <TextField
        type="password"
        autoComplete="new-password"
        label={t("smtpPassword")}
        value={password}
        onChange={(e) => setPassword(e.target.value)}
      />
      <Typography variant="body2">{t("smtpSecretHelp")}</Typography>
      <Stack direction="row" spacing={1} sx={{ flexWrap: "wrap" }}>
        <Button
          disabled={lock || !password}
          onClick={() =>
            void run(async () => {
              await api.SaveSMTPPassword(password);
              setPassword("");
              setConfigured(true);
              setMessage("secretSaved");
            })
          }
        >
          {t("saveSMTPPassword")}
        </Button>
        <Button
          disabled={lock}
          onClick={() =>
            void run(async () => {
              const s = await api.GetSMTPPasswordStatus();
              if (!s.available) throw Error("secret_unavailable");
              setConfigured(s.configured);
            })
          }
        >
          {t("secretStatus")}
        </Button>
        <Button
          disabled={lock}
          onClick={() =>
            void run(async () => {
              await api.DeleteSMTPPassword();
              setPassword("");
              setConfigured(false);
            })
          }
        >
          {t("deleteSMTPPassword")}
        </Button>
      </Stack>
      {configured !== null && (
        <Typography variant="body2">
          {t(configured ? "smtpPasswordConfigured" : "smtpPasswordMissing")}
        </Typography>
      )}
      <TextField
        label={t("smtpFrom")}
        value={draft.smtp.from}
        onChange={(e) => change("from", e.target.value)}
      />
      <TextField
        label={t("smtpFromName")}
        value={draft.smtp.fromName}
        onChange={(e) => change("fromName", e.target.value)}
      />
      <TextField
        multiline
        minRows={2}
        label={t("smtpTo")}
        value={(draft.smtp.to ?? []).join("\n")}
        onChange={(e) => change("to", e.target.value.split("\n"))}
        helperText={t("smtpToHelp")}
      />
      <Alert severity="info">{t("smtpSecurityHelp")}</Alert>
      <Button
        variant="outlined"
        disabled={lock || JSON.stringify(draft) !== JSON.stringify(saved)}
        onClick={() => setConfirm(true)}
      >
        {t("sendTestNotification")}
      </Button>
      <Typography variant="body2">{t("testNotificationHelp")}</Typography>
      {message && (
        <Alert severity={message === "secretSaved" ? "success" : "warning"}>
          {t(message)}
        </Alert>
      )}
      {results.map((r, i) => (
        <Alert key={i} severity={r.status === "sent" ? "success" : "warning"}>
          {r.channel}:{" "}
          {t(
            r.status === "sent"
              ? "notificationSent"
              : r.status === "unknown"
                ? "notificationUnknown"
                : "requestFailed",
          )}{" "}
          {r.errorCode && t(errorKey(r.errorCode))}
        </Alert>
      ))}
      <Dialog open={confirm} onClose={() => setConfirm(false)}>
        <DialogTitle>{t("sendTestNotification")}</DialogTitle>
        <DialogContent>
          <Typography>{t("testNotificationConfirm")}</Typography>
          <Typography>
            {[
              saved.slackEnabled ? "Slack" : "",
              saved.desktopNotifications ? t("desktopNotifications") : "",
              saved.emailEnabled
                ? `SMTP: ${(saved.smtp.to ?? []).join(", ")}`
                : "",
            ]
              .filter(Boolean)
              .join(" / ")}
          </Typography>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setConfirm(false)}>{t("cancel")}</Button>
          <Button
            onClick={() => {
              setConfirm(false);
              void run(async () => {
                setResults(await api.SendTestNotification());
              });
            }}
          >
            {t("sendTestConfirm")}
          </Button>
        </DialogActions>
      </Dialog>
    </Stack>
  );
}
