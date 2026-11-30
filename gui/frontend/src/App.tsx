// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { FindingStatus, HeldToggle, triageText } from "./Triage";
import { CVSSDetails, CVSSLegend, PackageCVSS } from "./CVSS";
import { severityCopy } from "./severity-i18n";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Checkbox,
  Chip,
  CssBaseline,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  FormControlLabel,
  IconButton,
  LinearProgress,
  MenuItem,
  Paper,
  Snackbar,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TablePagination,
  TableRow,
  TextField,
  ThemeProvider,
  ToggleButton,
  ToggleButtonGroup,
  Tooltip,
  Typography,
  createTheme,
  useMediaQuery,
} from "@mui/material";
import { jaJP, enUS } from "@mui/material/locale";
import HelpOutlined from "@mui/icons-material/HelpOutlined";
import { HelpPage } from "./Help";
import DashboardOutlined from "@mui/icons-material/DashboardOutlined";
import FolderOutlined from "@mui/icons-material/FolderOutlined";
import HistoryOutlined from "@mui/icons-material/HistoryOutlined";
import PolicyOutlined from "@mui/icons-material/PolicyOutlined";
import SettingsOutlined from "@mui/icons-material/SettingsOutlined";
import ShieldOutlined from "@mui/icons-material/ShieldOutlined";
import Inventory2Outlined from "@mui/icons-material/Inventory2Outlined";
import FileDownloadOutlined from "@mui/icons-material/FileDownloadOutlined";
import UploadFileOutlined from "@mui/icons-material/UploadFileOutlined";
import Close from "@mui/icons-material/Close";
import Search from "@mui/icons-material/Search";
import CheckCircleOutline from "@mui/icons-material/CheckCircleOutlined";
import PrivacyTipOutlined from "@mui/icons-material/PrivacyTipOutlined";
import { api } from "@/api";
import type { CheckReport, PackageResult, Settings, State } from "./contracts";
import { errorKey, reasonKey, translator } from "./i18n";
import type { Key } from "./i18n";
import "./styles.css";
import { defaultNotificationFilters } from "./NotificationSeveritySettings";
import { AutomationSettings, HistoryPage } from "./Automation";
import { AssetsPage, AssetsOverview } from "./Assets";
type Page =
  | "assets"
  | "dashboard"
  | "scan"
  | "diagnosis"
  | "history"
  | "settings"
  | "help";
const defaults = (): Settings => ({
  notificationSeverity: defaultNotificationFilters(),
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
  theme: "system",
  defaultTarget: "",
  excludedDirectories: [],
  scanTimeoutSeconds: 300,
  checkTimeoutSeconds: 600,
  maxFileSizeMB: 16,
  maxInodes: 100000,
});
const lines = (value: string) =>
  value
    .split(/\r?\n/)
    .map((s) => s.trim())
    .filter(Boolean);
const idle: State = {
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
    desktopAvailable: false,
    platform: "",
  },
  settingsProblem: "",
};
export default function App() {
  const [page, setPage] = useState<Page>("dashboard");
  const [settings, setSettings] = useState<Settings>(defaults);
  const [draft, setDraft] = useState<Settings>(defaults);
  const [loaded, setLoaded] = useState(false);
  const [connectionError, setConnectionError] = useState(false);
  const [snapshot, setSnapshot] = useState<State>(idle);
  const [report, setReport] = useState<CheckReport>({
    summary: null,
    packages: [],
  });
  const [target, setTarget] = useState("");
  const [excludes, setExcludes] = useState("");
  const [autoCheck, setAutoCheck] = useState(false);
  const [mode, setMode] = useState<"scan" | "file">("scan");
  const [sbomFile, setSBOMFile] = useState("");
  const [intent, setIntent] = useState<"scan" | "check" | null>(null);
  const [actionPending, setActionPending] = useState(false);
  const [error, setError] = useState<Key | null>(null);
  const [toast, setToast] = useState("");
  const [licenses, setLicenses] = useState<string | null>(null);
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState("all");
  const [resultPage, setResultPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(10);
  const [showHeld, setShowHeld] = useState(false);
  const [selected, setSelected] = useState<PackageResult | null>(null);
  const pendingAuto = useRef<number | null>(null);
  const reportToken = useRef("");
  const t = translator(settings.language);
  const prefersDark = useMediaQuery("(prefers-color-scheme: dark)");
  const dark =
    settings.theme === "dark" || (settings.theme === "system" && prefersDark);
  const theme = useMemo(
    () =>
      createTheme(
        {
          palette: {
            mode: dark ? "dark" : "light",
            primary: {
              main: dark ? "#64d7bd" : "#127b69",
            },
            secondary: {
              main: "#4c6ba0",
            },
            background: {
              default: dark ? "#101926" : "#f4f6fa",
              paper: dark ? "#192638" : "#ffffff",
            },
            text: {
              primary: dark ? "#edf3fb" : "#203149",
              secondary: dark ? "#a3b3c9" : "#65758c",
            },
          },
          typography: {
            fontFamily:
              '"Segoe UI", "Yu Gothic UI", -apple-system, BlinkMacSystemFont, sans-serif',
            fontSize: 14,
            h4: {
              fontSize: "1.85rem",
              fontWeight: 700,
              letterSpacing: "-.025em",
            },
            h5: {
              fontWeight: 700,
            },
            h6: {
              fontSize: "1.04rem",
              fontWeight: 650,
            },
            button: {
              textTransform: "none",
              fontWeight: 650,
            },
            body2: {
              fontSize: ".88rem",
              lineHeight: 1.75,
            },
          },
          shape: {
            borderRadius: 12,
          },
          components: {
            MuiCard: {
              defaultProps: {
                variant: "outlined",
              },
              styleOverrides: {
                root: {
                  borderColor: dark ? "#2a3c53" : "#e0e6ee",
                  boxShadow: "none",
                },
              },
            },
            MuiButton: {
              defaultProps: {
                disableElevation: true,
              },
              styleOverrides: {
                root: {
                  borderRadius: 8,
                  minHeight: 40,
                  paddingInline: 18,
                },
              },
            },
            MuiTableCell: {
              styleOverrides: {
                head: {
                  color: dark ? "#b9c9dc" : "#60718a",
                  fontSize: ".8rem",
                  backgroundColor: dark ? "#1e2d42" : "#f8fafc",
                  fontWeight: 650,
                },
              },
            },
            MuiTextField: {
              defaultProps: {
                size: "small",
              },
            },
          },
        },
        settings.language === "ja" ? jaJP : enUS,
      ),
    [dark, settings.language],
  );
  useEffect(() => {
    document.documentElement.lang = settings.language;
  }, [settings.language]);
  useEffect(() => {
    let disposed = false;
    let initialized = false;
    let timer: ReturnType<typeof setTimeout>;
    const poll = async () => {
      try {
        if (!initialized) {
          const value = await api.GetSettings();
          if (disposed) return;
          setSettings(value);
          setDraft(value);
          setTarget(value.defaultTarget);
          setExcludes(value.excludedDirectories.join("\n"));
          setLoaded(true);
          initialized = true;
        }
        const state = await api.GetState();
        if (disposed) return;
        setSnapshot(state);
        setConnectionError(false);
        const token = state.check
          ? `${state.job.id}:${state.check.completedAt}:${state.check.handlingRevision || ""}`
          : "";
        if (token && token !== reportToken.current) {
          const value = await api.GetReport();
          if (!disposed) {
            setReport(value);
            setSelected((previous) =>
              previous
                ? (value.packages.find(
                    (p) =>
                      p.name === previous.name &&
                      p.version === previous.version &&
                      p.ecosystem === previous.ecosystem,
                  ) ?? null)
                : null,
            );
            setResultPage(0);
            reportToken.current = token;
          }
        }
        if (disposed) return;
        if (pendingAuto.current === state.job.id && state.job.kind === "scan") {
          if (state.job.status === "completed") {
            pendingAuto.current = null;
            await api.StartCheck({
              sbom: "",
              allowNetwork: true,
            });
            if (!disposed) setPage("diagnosis");
          } else if (
            state.job.status === "failed" ||
            state.job.status === "cancelled"
          )
            pendingAuto.current = null;
        }
      } catch (e) {
        if (!disposed) {
          setConnectionError(true);
          if (pendingAuto.current !== null) {
            pendingAuto.current = null;
            setError(errorKey(e));
          }
        }
      } finally {
        if (!disposed) timer = setTimeout(poll, 500);
      }
    };
    void poll();
    return () => {
      disposed = true;
      clearTimeout(timer);
    };
  }, []);
  const busy =
    snapshot.job.status === "running" || snapshot.job.status === "cancelling";
  const disabled = busy || actionPending || !loaded || connectionError;
  const perform = async (work: () => Promise<void>) => {
    setActionPending(true);
    setError(null);
    try {
      await work();
    } catch (e) {
      setError(errorKey(e));
    } finally {
      setActionPending(false);
    }
  };
  const openLicenses = () =>
    perform(async () => {
      const response = await fetch("/licenses.txt");
      if (!response.ok) throw Error("requestFailed");
      setLicenses(await response.text());
    });
  const refresh = async () => setSnapshot(await api.GetState());
  const startSystemScan = () =>
    perform(async () => {
      pendingAuto.current = null;
      await api.StartScan({
        system: true,
        target: "",
        excludedDirectories: [],
      });
      setSnapshot(await api.GetState());
      setPage("scan");
    });
  const startScan = (after: boolean) =>
    perform(async () => {
      pendingAuto.current = null;
      await api.StartScan({
        system: false,
        target,
        excludedDirectories: lines(excludes),
      });
      const state = await api.GetState();
      setSnapshot(state);
      if (after) pendingAuto.current = state.job.id;
      setPage("scan");
    });
  const startCheck = () =>
    perform(async () => {
      await api.StartCheck({
        sbom: mode === "file" ? sbomFile : "",
        allowNetwork: true,
      });
      await refresh();
      setPage("diagnosis");
    });
  const chooseFolder = (preferences = false) =>
    perform(async () => {
      const value = await api.ChooseFolder();
      if (value) {
        if (preferences)
          setDraft((d) => ({
            ...d,
            defaultTarget: value,
          }));
        else setTarget(value);
      }
    });
  const exportSBOM = () =>
    perform(async () => {
      const path = await api.ExportSBOM();
      if (path) setToast(`${t("exported")}: ${path}`);
    });
  const date = (value: string) =>
    value
      ? new Intl.DateTimeFormat(
          settings.language === "ja" ? "ja-JP" : "en-US",
          {
            dateStyle: "medium",
            timeStyle: "short",
          },
        ).format(new Date(value))
      : t("noData");
  const jobLabel = busy
    ? t(
        snapshot.job.status === "cancelling"
          ? "cancelRequested"
          : snapshot.job.kind === "scan"
            ? "runningScan"
            : "runningCheck",
      )
    : t("ready");
  const hasPrevious =
    (snapshot.job.status === "failed" || snapshot.job.status === "cancelled") &&
    (snapshot.scan || snapshot.check);
  const filtered = useMemo(
    () =>
      report.packages.filter(
        (p) =>
          (filter === "all" ||
            (filter === "findings" && p.findings.some((f) => !f.suppressed)) ||
            (filter === "unmatched" && !!p.skipReason)) &&
          (!query ||
            p.name.toLowerCase().includes(query.toLowerCase()) ||
            p.findings.some((f) =>
              f.id.toLowerCase().includes(query.toLowerCase()),
            )),
      ),
    [report, filter, query],
  );
  const nav: {
    page: Page;
    icon: React.ReactNode;
  }[] = [
    {
      page: "dashboard",
      icon: <DashboardOutlined />,
    },
    {
      page: "scan",
      icon: <FolderOutlined />,
    },
    {
      page: "diagnosis",
      icon: <PolicyOutlined />,
    },
    { page: "assets", icon: <Inventory2Outlined /> },
    { page: "history", icon: <HistoryOutlined /> },
    {
      page: "settings",
      icon: <SettingsOutlined />,
    },
    { page: "help", icon: <HelpOutlined /> },
  ];
  const metric = (
    label: Key,
    value: number | undefined,
    icon: React.ReactNode,
    note?: string,
  ) => (
    <Card>
      <CardContent>
        <Stack
          direction="row"
          sx={{
            justifyContent: "space-between",
            alignItems: "center",
          }}
        >
          <Typography variant="body2" color="text.secondary">
            {t(label)}
          </Typography>
          <Box
            className="metric-icon"
            sx={{
              color: "primary.main",
              bgcolor: dark ? "#203c3b" : "#eaf6f1",
            }}
          >
            {icon}
          </Box>
        </Stack>
        <Typography className="metric-value">
          {value === undefined ? "—" : value.toLocaleString(settings.language)}
        </Typography>
        {note && (
          <Typography variant="body2" color="text.secondary">
            {note}
          </Typography>
        )}
      </CardContent>
    </Card>
  );
  const title = (heading: Key, subtitle: Key, action?: React.ReactNode) => (
    <Stack
      className="page-heading"
      direction="row"
      sx={{
        justifyContent: "space-between",
        alignItems: "flex-start",
        gap: 2,
      }}
    >
      <Box>
        <Typography component="h1" variant="h4">
          {t(heading)}
        </Typography>
        <Typography
          color="text.secondary"
          sx={{
            mt: 1,
            lineHeight: 1.8,
          }}
        >
          {t(subtitle)}
        </Typography>
      </Box>
      {action}
    </Stack>
  );
  const scanResult = snapshot.scan;
  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <Box className="app-shell">
        <Box component="aside" className="sidebar">
          <Box className="brand">
            <Box className="brand-symbol">
              <Box
                component="img"
                src="/icon.svg"
                alt="MonaTrack"
                sx={{ width: "100%", height: "100%", objectFit: "contain" }}
              />
            </Box>
            <Box>
              <Typography
                sx={{
                  fontSize: "1.3rem",
                  fontWeight: 750,
                  letterSpacing: "-.04em",
                }}
              >
                MonaTrack
              </Typography>
              <Typography
                color="#a9bbc9"
                sx={{
                  fontSize: ".76rem",
                }}
              >
                {t("brandSubtitle")}
              </Typography>
            </Box>
          </Box>
          <Typography className="nav-label">{t("workspace")}</Typography>
          <Box
            component="nav"
            aria-label={t("workspace")}
            className="navigation"
          >
            {nav.map((item) => (
              <Button
                key={item.page}
                onClick={() => setPage(item.page)}
                startIcon={item.icon}
                className={
                  page === item.page ? "nav-button active" : "nav-button"
                }
                aria-current={page === item.page ? "page" : undefined}
              >
                {t(item.page)}
              </Button>
            ))}
          </Box>
        </Box>
        <Box className="content-shell">
          <Box
            component="header"
            className="topbar"
            sx={{
              borderColor: "divider",
              bgcolor: "background.paper",
            }}
          >
            <Typography variant="body2" color="text.secondary">
              MonaTrack{" "}
              <Box
                component="span"
                sx={{
                  mx: 1.5,
                  opacity: 0.5,
                }}
              >
                /
              </Box>
              {t(page)}
            </Typography>
            {import.meta.env.MODE === "e2e" && (
              <Chip label={t("testPreview")} size="small" color="warning" />
            )}
          </Box>
          <Box component="main" className="main-content">
            {connectionError && (
              <Alert
                severity="error"
                sx={{
                  mb: 2,
                }}
              >
                {t("connection_failed")}
              </Alert>
            )}
            {snapshot.automation?.notificationProblem && (
              <Alert severity="warning">
                {t("notificationProblem")}:{" "}
                {t(errorKey(snapshot.automation.notificationProblem))}
              </Alert>
            )}
            {snapshot.automation?.historyProblem && (
              <Alert severity="error">{t("history_load_failed")}</Alert>
            )}
            {snapshot.settingsProblem && (
              <Alert
                severity="warning"
                sx={{
                  mb: 2,
                }}
              >
                {t("settingsCorrupt")}
              </Alert>
            )}
            {error && (
              <Alert
                severity="error"
                onClose={() => setError(null)}
                sx={{
                  mb: 2,
                }}
              >
                {t(error)}
              </Alert>
            )}
            {snapshot.job.status === "failed" && (
              <Alert
                severity="error"
                sx={{
                  mb: 2,
                }}
              >
                {t(errorKey(snapshot.job.errorCode))}
                {hasPrevious && (
                  <Box
                    sx={{
                      mt: 0.5,
                    }}
                  >
                    {t("previousResult")}
                  </Box>
                )}
              </Alert>
            )}
            {snapshot.job.status === "cancelled" && (
              <Alert
                severity="info"
                sx={{
                  mb: 2,
                }}
              >
                {t("jobCancelled")}
                {hasPrevious && (
                  <Box
                    sx={{
                      mt: 0.5,
                    }}
                  >
                    {t("previousResult")}
                  </Box>
                )}
              </Alert>
            )}
            {busy && (
              <Paper variant="outlined" className="job-panel">
                <Stack
                  direction="row"
                  sx={{
                    justifyContent: "space-between",
                    alignItems: "center",
                  }}
                >
                  <Box>
                    <Typography
                      sx={{
                        fontWeight: 650,
                      }}
                    >
                      {jobLabel}
                    </Typography>
                    {snapshot.job.kind === "check" &&
                      snapshot.job.total > 0 && (
                        <Typography variant="body2" color="text.secondary">
                          {t("queryProgress")}: {snapshot.job.done} /{" "}
                          {snapshot.job.total}
                        </Typography>
                      )}
                  </Box>
                  <Button
                    variant="outlined"
                    disabled={snapshot.job.status === "cancelling"}
                    onClick={() =>
                      void perform(async () => {
                        pendingAuto.current = null;
                        await api.Cancel();
                        await refresh();
                      })
                    }
                  >
                    {t("cancel")}
                  </Button>
                </Stack>
                <LinearProgress
                  variant={
                    snapshot.job.kind === "check" && snapshot.job.total > 0
                      ? "determinate"
                      : "indeterminate"
                  }
                  value={
                    snapshot.job.total
                      ? (snapshot.job.done / snapshot.job.total) * 100
                      : 0
                  }
                  sx={{
                    mt: 2,
                    borderRadius: 2,
                  }}
                />
              </Paper>
            )}

            {page === "dashboard" && (
              <>
                {title(
                  "overviewTitle",
                  "overviewSubtitle",
                  <Button
                    variant="contained"
                    startIcon={<FolderOutlined />}
                    onClick={() => setPage("scan")}
                  >
                    {t("newScan")}
                  </Button>,
                )}
                <AssetsOverview
                  language={settings.language}
                  revision={`${snapshot.job.id}:${snapshot.job.status}:${snapshot.check?.handlingRevision || ""}`}
                  open={() => setPage("assets")}
                />
                <Box className="metrics-grid">
                  {metric(
                    "packageCount",
                    scanResult?.packages,
                    <Inventory2Outlined />,
                  )}
                  {metric(
                    "uniqueCount",
                    scanResult?.unique,
                    <FolderOutlined />,
                  )}
                  {metric(
                    "findingCount",
                    snapshot.check?.uniqueVulnerabilities,
                    <PolicyOutlined />,
                  )}
                  {metric(
                    "unmatchedCount",
                    snapshot.check?.unmatched,
                    <Search />,
                  )}
                </Box>
                {!scanResult ? (
                  <Card className="empty-card">
                    <CardContent>
                      <Box className="empty-icon">
                        <FolderOutlined
                          sx={{
                            fontSize: 36,
                          }}
                        />
                      </Box>
                      <Typography
                        variant="h6"
                        sx={{
                          mt: 2,
                        }}
                      >
                        {t("noScanTitle")}
                      </Typography>
                      <Typography
                        variant="body2"
                        color="text.secondary"
                        sx={{
                          mt: 1,
                          mb: 3,
                        }}
                      >
                        {t("noScanBody")}
                      </Typography>
                      <Button
                        variant="contained"
                        onClick={() => setPage("scan")}
                      >
                        {t("chooseFolder")}
                      </Button>
                    </CardContent>
                  </Card>
                ) : (
                  <Box className="two-column">
                    <Card>
                      <CardContent>
                        <Typography variant="h6">{t("recentScan")}</Typography>
                        <Typography
                          className="file-path"
                          sx={{
                            my: 2,
                          }}
                        >
                          {scanResult.target}
                        </Typography>
                        <Chip
                          size="small"
                          color={
                            scanResult.status === "complete"
                              ? "success"
                              : "warning"
                          }
                          label={t(
                            scanResult.status === "complete"
                              ? "complete"
                              : "partial",
                          )}
                        />
                        <Typography
                          variant="body2"
                          color="text.secondary"
                          sx={{
                            mt: 2,
                          }}
                        >
                          {date(scanResult.completedAt)}
                        </Typography>
                        <Button
                          onClick={() => setPage("scan")}
                          sx={{
                            mt: 2,
                          }}
                        >
                          {t("targetSummary")}
                        </Button>
                      </CardContent>
                    </Card>
                    <Card>
                      <CardContent>
                        <Typography variant="h6">{t("recentCheck")}</Typography>
                        <Typography
                          variant="body2"
                          color="text.secondary"
                          sx={{
                            my: 2,
                          }}
                        >
                          {snapshot.check
                            ? date(snapshot.check.completedAt)
                            : t("noReportBody")}
                        </Typography>
                        <Button
                          variant="outlined"
                          onClick={() => setPage("diagnosis")}
                        >
                          {t(snapshot.check ? "details" : "diagnoseScan")}
                        </Button>
                      </CardContent>
                    </Card>
                  </Box>
                )}
                <Alert
                  icon={<PrivacyTipOutlined />}
                  severity="info"
                  sx={{
                    mt: 3,
                  }}
                >
                  {t("folderScope")}
                </Alert>
              </>
            )}

            {page === "help" && (
              <HelpPage
                t={t}
                language={settings.language}
                onLicenses={() => void openLicenses()}
              />
            )}
            {page === "scan" && (
              <>
                {title("scanTitle", "scanSubtitle")}
                <Card sx={{ mb: 3 }}>
                  <CardContent>
                    <Stack spacing={2}>
                      <Typography variant="h6">{t("systemScan")}</Typography>
                      <Typography color="text.secondary">
                        {t("systemScanHelp")}
                      </Typography>
                      <Button
                        variant="contained"
                        disabled={
                          disabled ||
                          !["windows", "linux"].includes(
                            snapshot.automation.platform,
                          )
                        }
                        onClick={() => void startSystemScan()}
                      >
                        {t("systemScan")}
                      </Button>
                      {!["windows", "linux"].includes(
                        snapshot.automation.platform,
                      ) && (
                        <Alert severity="info">
                          {t("system_scan_unsupported")}
                        </Alert>
                      )}
                    </Stack>
                  </CardContent>
                </Card>
                <Box className="scan-layout">
                  <Card>
                    <CardContent className="form-card">
                      <Typography
                        variant="h6"
                        sx={{
                          mb: 2.5,
                        }}
                      >
                        {t("targetFolder")}
                      </Typography>
                      <Stack
                        direction="row"
                        sx={{
                          gap: 1.5,
                          alignItems: "flex-start",
                        }}
                      >
                        <TextField
                          fullWidth
                          label={t("targetFolder")}
                          value={target}
                          onChange={(e) => setTarget(e.target.value)}
                          disabled={disabled}
                          helperText={t("targetHelp")}
                        />
                        <Button
                          variant="outlined"
                          startIcon={<FolderOutlined />}
                          disabled={disabled}
                          onClick={() => void chooseFolder()}
                          sx={{
                            whiteSpace: "nowrap",
                          }}
                        >
                          {t("chooseFolder")}
                        </Button>
                      </Stack>
                      <TextField
                        fullWidth
                        multiline
                        minRows={3}
                        label={t("exclusions")}
                        value={excludes}
                        disabled={disabled}
                        onChange={(e) => setExcludes(e.target.value)}
                        helperText={t("exclusionHelp")}
                        sx={{
                          mt: 3,
                        }}
                      />
                      <Divider
                        sx={{
                          my: 2.5,
                        }}
                      />
                      <Stack
                        sx={{
                          gap: 2,
                        }}
                      >
                        <FormControlLabel
                          control={
                            <Checkbox
                              checked={autoCheck}
                              onChange={(e) => setAutoCheck(e.target.checked)}
                              disabled={disabled}
                            />
                          }
                          label={t("autoCheck")}
                        />
                        <Button
                          variant="contained"
                          size="large"
                          startIcon={<Search />}
                          onClick={() =>
                            autoCheck
                              ? setIntent("scan")
                              : void startScan(false)
                          }
                          disabled={disabled || !target.trim()}
                          sx={{
                            alignSelf: "flex-start",
                          }}
                        >
                          {t(autoCheck ? "scanAndCheck" : "startScan")}
                        </Button>
                      </Stack>
                    </CardContent>
                  </Card>
                  <Card>
                    <CardContent>
                      <Box className="section-icon">
                        <ShieldOutlined />
                      </Box>
                      <Typography
                        variant="h6"
                        sx={{
                          my: 2,
                        }}
                      >
                        {t("scopeCard")}
                      </Typography>
                      <Typography
                        variant="body2"
                        sx={{
                          mb: 2,
                        }}
                      >
                        {t("supportedFiles")}
                      </Typography>
                      <Divider
                        sx={{
                          my: 2,
                        }}
                      />
                      <Typography variant="body2" color="text.secondary">
                        {t("excludedDefault")}
                      </Typography>
                      <Typography
                        variant="body2"
                        color="text.secondary"
                        sx={{
                          mt: 2,
                        }}
                      >
                        {t("offlineScan")}
                      </Typography>
                    </CardContent>
                  </Card>
                </Box>
                {scanResult && (
                  <Box
                    sx={{
                      mt: 3,
                    }}
                  >
                    <Box className="metrics-grid scan-metrics">
                      {metric(
                        "packageCount",
                        scanResult.packages,
                        <Inventory2Outlined />,
                      )}
                      {metric(
                        "uniqueCount",
                        scanResult.unique,
                        <FolderOutlined />,
                      )}
                      {metric(
                        "issuesCount",
                        scanResult.issues.length,
                        <PolicyOutlined />,
                      )}
                    </Box>
                    <Stack
                      direction="row"
                      sx={{
                        justifyContent: "space-between",
                        alignItems: "center",
                        flexWrap: "wrap",
                        gap: 2,
                        mb: 2,
                      }}
                    >
                      <Box>
                        <Typography variant="h6">
                          {t("targetSummary")}
                        </Typography>
                        <Typography
                          className="file-path"
                          variant="body2"
                          color="text.secondary"
                        >
                          {scanResult.target} · {date(scanResult.completedAt)}
                        </Typography>
                      </Box>
                      <Stack
                        direction="row"
                        sx={{
                          gap: 1.5,
                        }}
                      >
                        <Tooltip title={t("exportHelp")}>
                          <span>
                            <Button
                              startIcon={<FileDownloadOutlined />}
                              variant="outlined"
                              disabled={disabled}
                              onClick={() => void exportSBOM()}
                            >
                              {t("exportSBOM")}
                            </Button>
                          </span>
                        </Tooltip>
                        <Button
                          variant="contained"
                          disabled={disabled}
                          onClick={() => {
                            setMode("scan");
                            setPage("diagnosis");
                          }}
                        >
                          {t("diagnoseScan")}
                        </Button>
                      </Stack>
                    </Stack>
                    {scanResult.status === "partial" && (
                      <Alert
                        severity="warning"
                        sx={{
                          mb: 2,
                        }}
                      >
                        {t("partialNote")}
                      </Alert>
                    )}
                    <TableContainer component={Paper} variant="outlined">
                      <Table size="small" aria-label={t("targetSummary")}>
                        <TableHead>
                          <TableRow>
                            <TableCell>{t("inputFile")}</TableCell>
                            <TableCell>{t("extractor")}</TableCell>
                            <TableCell align="right">{t("packages")}</TableCell>
                            <TableCell align="right">{t("unique")}</TableCell>
                            <TableCell align="right">{t("warnings")}</TableCell>
                          </TableRow>
                        </TableHead>
                        <TableBody>
                          {scanResult.targets.map((row, i) => (
                            <TableRow key={`${row.path}:${i}`}>
                              <TableCell className="file-path">
                                {row.path}
                              </TableCell>
                              <TableCell>{row.extractor || "—"}</TableCell>
                              <TableCell align="right">
                                {row.packages}
                              </TableCell>
                              <TableCell align="right">{row.unique}</TableCell>
                              <TableCell align="right">{row.issues}</TableCell>
                            </TableRow>
                          ))}
                        </TableBody>
                      </Table>
                      {!scanResult.targets.length && (
                        <Typography
                          variant="body2"
                          color="text.secondary"
                          sx={{
                            p: 3,
                          }}
                        >
                          {t("noTargets")}
                        </Typography>
                      )}
                    </TableContainer>
                    <Typography
                      variant="body2"
                      color="text.secondary"
                      sx={{
                        mt: 1,
                      }}
                    >
                      {t("scopeOnly")}
                    </Typography>
                    {scanResult.issues.length > 0 && (
                      <Card
                        sx={{
                          mt: 2,
                        }}
                      >
                        <CardContent>
                          <Typography
                            variant="h6"
                            sx={{
                              mb: 1,
                            }}
                          >
                            {t("scanIssues")}
                          </Typography>
                          {scanResult.issues.map((issue, i) => (
                            <Box
                              key={i}
                              sx={{
                                py: 1,
                              }}
                            >
                              <Typography className="file-path" variant="body2">
                                {issue.path}
                              </Typography>
                              <Typography
                                variant="body2"
                                color="text.secondary"
                              >
                                {t(reasonKey(issue.reason))}
                              </Typography>
                            </Box>
                          ))}
                        </CardContent>
                      </Card>
                    )}
                  </Box>
                )}
              </>
            )}

            {page === "diagnosis" && (
              <>
                {title("diagnosisTitle", "diagnosisSubtitle")}
                <Card
                  sx={{
                    mb: 3,
                  }}
                >
                  <CardContent>
                    <Typography
                      variant="h6"
                      sx={{
                        mb: 2,
                      }}
                    >
                      {t("chooseSource")}
                    </Typography>
                    <ToggleButtonGroup
                      exclusive
                      value={mode}
                      onChange={(_, value: "scan" | "file" | null) => {
                        if (value) setMode(value);
                      }}
                      size="small"
                      disabled={disabled}
                    >
                      <ToggleButton value="scan">
                        {t("latestScan")}
                      </ToggleButton>
                      <ToggleButton value="file">
                        {t("importedSBOM")}
                      </ToggleButton>
                    </ToggleButtonGroup>
                    <Stack
                      direction="row"
                      sx={{
                        gap: 2,
                        alignItems: "flex-start",
                        mt: 2,
                      }}
                    >
                      {mode === "file" ? (
                        <>
                          <TextField
                            fullWidth
                            label={t("sbomFile")}
                            value={sbomFile}
                            disabled={disabled}
                            onChange={(e) => setSBOMFile(e.target.value)}
                          />
                          <Button
                            variant="outlined"
                            startIcon={<UploadFileOutlined />}
                            disabled={disabled}
                            sx={{
                              whiteSpace: "nowrap",
                            }}
                            onClick={() =>
                              void perform(async () => {
                                const value = await api.ChooseSBOM();
                                if (value) setSBOMFile(value);
                              })
                            }
                          >
                            {t("chooseSBOM")}
                          </Button>
                        </>
                      ) : (
                        <Typography
                          className="file-path"
                          color="text.secondary"
                          sx={{
                            flex: 1,
                          }}
                        >
                          {scanResult?.target || t("scan_required")}
                        </Typography>
                      )}
                      <Button
                        variant="contained"
                        startIcon={<PolicyOutlined />}
                        sx={{
                          whiteSpace: "nowrap",
                        }}
                        disabled={
                          disabled ||
                          (mode === "scan" ? !scanResult : !sbomFile.trim())
                        }
                        onClick={() => setIntent("check")}
                      >
                        {t("startCheck")}
                      </Button>
                    </Stack>
                  </CardContent>
                </Card>
                {!report.summary ? (
                  <Card className="empty-card">
                    <CardContent>
                      <Box className="empty-icon">
                        <PolicyOutlined
                          sx={{
                            fontSize: 36,
                          }}
                        />
                      </Box>
                      <Typography
                        variant="h6"
                        sx={{
                          mt: 2,
                        }}
                      >
                        {t("noReportTitle")}
                      </Typography>
                      <Typography
                        variant="body2"
                        color="text.secondary"
                        sx={{
                          mt: 1,
                        }}
                      >
                        {t("noReportBody")}
                      </Typography>
                    </CardContent>
                  </Card>
                ) : (
                  <>
                    <Box className="metrics-grid scan-metrics">
                      {metric(
                        "findingCount",
                        report.summary.uniqueVulnerabilities,
                        <PolicyOutlined />,
                      )}
                      {metric(
                        "matchedPackages",
                        report.summary.matched,
                        <CheckCircleOutline />,
                      )}
                      {metric(
                        "unmatchedCount",
                        report.summary.unmatched,
                        <Search />,
                      )}
                    </Box>
                    <Typography
                      className="file-path"
                      variant="body2"
                      color="text.secondary"
                      sx={{
                        mb: 2,
                      }}
                    >
                      {t("source")}: {report.summary.source} ·{" "}
                      {date(report.summary.completedAt)}
                    </Typography>
                    {(report.summary.suppressed ?? 0) > 0 && (
                      <Chip
                        color="warning"
                        variant="outlined"
                        label={`${triageText(settings.language)("count")}: ${report.summary.suppressed}`}
                      />
                    )}
                    {report.summary.findings === 0 &&
                      !report.summary.suppressed &&
                      report.summary.matched > 0 && (
                        <Alert
                          severity="info"
                          sx={{
                            mb: 2,
                          }}
                        >
                          {t("noKnown")}
                        </Alert>
                      )}
                    {report.summary.matched === 0 && (
                      <Alert
                        severity="warning"
                        sx={{
                          mb: 2,
                        }}
                      >
                        {t("noMatched")}
                      </Alert>
                    )}
                    {report.summary.unmatched > 0 && (
                      <Alert
                        severity="warning"
                        sx={{
                          mb: 2,
                        }}
                      >
                        {t("unmatchedNote")}
                      </Alert>
                    )}
                    <Card>
                      <CardContent>
                        <Stack
                          className="result-toolbar"
                          direction="row"
                          sx={{
                            gap: 2,
                            justifyContent: "space-between",
                          }}
                        >
                          <TextField
                            label={t("searchPackages")}
                            value={query}
                            onChange={(e) => {
                              setQuery(e.target.value);
                              setResultPage(0);
                            }}
                            sx={{
                              minWidth: 260,
                            }}
                          />
                          <ToggleButtonGroup
                            exclusive
                            size="small"
                            value={filter}
                            onChange={(_, value: string | null) => {
                              if (value) {
                                setFilter(value);
                                setResultPage(0);
                              }
                            }}
                          >
                            <ToggleButton value="all">
                              {t("allPackages")}
                            </ToggleButton>
                            <ToggleButton value="findings">
                              {t("findings")}
                            </ToggleButton>
                            <ToggleButton value="unmatched">
                              {t("unmatched")}
                            </ToggleButton>
                          </ToggleButtonGroup>
                        </Stack>
                      </CardContent>
                      <CVSSLegend language={settings.language} />
                      <TableContainer>
                        <Table size="small" aria-label={t("packageDetail")}>
                          <TableHead>
                            <TableRow>
                              <TableCell>{t("packageName")}</TableCell>
                              <TableCell>{t("version")}</TableCell>
                              <TableCell>
                                {severityCopy(settings.language).maximum}
                              </TableCell>
                              <TableCell>{t("status")}</TableCell>
                              <TableCell align="right">
                                {t("details")}
                              </TableCell>
                            </TableRow>
                          </TableHead>
                          <TableBody>
                            {filtered
                              .slice(
                                resultPage * rowsPerPage,
                                (resultPage + 1) * rowsPerPage,
                              )
                              .map((p, i) => (
                                <TableRow
                                  key={`${p.name}:${p.version}:${i}`}
                                  hover
                                >
                                  <TableCell
                                    sx={{
                                      maxWidth: 340,
                                    }}
                                  >
                                    <Typography
                                      className="file-path"
                                      variant="body2"
                                      sx={{
                                        fontWeight: 600,
                                      }}
                                    >
                                      {p.name}
                                    </Typography>
                                    <Typography
                                      variant="body2"
                                      color="text.secondary"
                                    >
                                      {p.ecosystem || "—"}
                                    </Typography>
                                  </TableCell>
                                  <TableCell className="file-path">
                                    {p.version || "—"}
                                  </TableCell>
                                  <TableCell>
                                    <PackageCVSS
                                      findings={p.findings}
                                      showHeld={showHeld}
                                      language={settings.language}
                                    />
                                  </TableCell>
                                  <TableCell>
                                    {p.skipReason ? (
                                      <>
                                        <Chip
                                          size="small"
                                          variant="outlined"
                                          color="warning"
                                          label={t("unmatched")}
                                        />
                                        <Typography
                                          variant="body2"
                                          color="text.secondary"
                                          sx={{
                                            mt: 0.5,
                                          }}
                                        >
                                          {t(reasonKey(p.skipReason))}
                                        </Typography>
                                      </>
                                    ) : p.findings.some(
                                        (f) => !f.suppressed,
                                      ) ? (
                                      <Chip
                                        size="small"
                                        color="error"
                                        variant="outlined"
                                        label={`${t("findings")} · ${p.findings.filter((f) => !f.suppressed).length}`}
                                      />
                                    ) : (
                                      <Chip
                                        size="small"
                                        variant="outlined"
                                        label={t("matched")}
                                      />
                                    )}
                                    {(p.suppressed ?? 0) > 0 && (
                                      <Chip
                                        size="small"
                                        color="warning"
                                        variant="outlined"
                                        label={`${triageText(settings.language)("count")}: ${p.suppressed}`}
                                      />
                                    )}
                                  </TableCell>
                                  <TableCell align="right">
                                    <Button
                                      size="small"
                                      onClick={() => setSelected(p)}
                                      aria-label={`${t("details")}: ${p.name}`}
                                    >
                                      {t("details")}
                                    </Button>
                                  </TableCell>
                                </TableRow>
                              ))}
                          </TableBody>
                        </Table>
                        {!filtered.length && (
                          <Typography
                            sx={{
                              p: 3,
                            }}
                            color="text.secondary"
                          >
                            {t("emptyFilter")}
                          </Typography>
                        )}
                      </TableContainer>
                      <TablePagination
                        component="div"
                        count={filtered.length}
                        page={Math.min(
                          resultPage,
                          Math.max(
                            0,
                            Math.ceil(filtered.length / rowsPerPage) - 1,
                          ),
                        )}
                        rowsPerPage={rowsPerPage}
                        rowsPerPageOptions={[10, 25, 50]}
                        onPageChange={(_, value) => setResultPage(value)}
                        onRowsPerPageChange={(e) => {
                          setRowsPerPage(Number(e.target.value));
                          setResultPage(0);
                        }}
                        labelRowsPerPage={t("rowsPerPage")}
                        labelDisplayedRows={({ from, to, count }) =>
                          `${from}–${to} / ${count}`
                        }
                      />
                    </Card>
                  </>
                )}
              </>
            )}

            {page === "assets" && (
              <AssetsPage
                language={settings.language}
                disabled={disabled}
                revision={`${snapshot.job.id}:${snapshot.job.status}:${snapshot.check?.handlingRevision || ""}`}
              />
            )}
            {page === "history" && <HistoryPage language={settings.language} />}
            {page === "settings" && (
              <>
                {title("settingsTitle", "settingsSubtitle")}
                <Box className="settings-layout">
                  <Stack
                    sx={{
                      gap: 2.5,
                    }}
                  >
                    <Card>
                      <CardContent className="form-card">
                        <Typography
                          variant="h6"
                          sx={{
                            mb: 2.5,
                          }}
                        >
                          {t("appearance")}
                        </Typography>
                        <Box className="two-column">
                          <TextField
                            select
                            label={t("language")}
                            value={draft.language}
                            onChange={(e) =>
                              setDraft((d) => ({
                                ...d,
                                language: e.target.value,
                              }))
                            }
                          >
                            <MenuItem value="ja">{t("japanese")}</MenuItem>
                            <MenuItem value="en">{t("english")}</MenuItem>
                          </TextField>
                          <TextField
                            select
                            label={t("theme")}
                            value={draft.theme}
                            onChange={(e) =>
                              setDraft((d) => ({
                                ...d,
                                theme: e.target.value,
                              }))
                            }
                          >
                            {(["system", "light", "dark"] as const).map(
                              (value) => (
                                <MenuItem key={value} value={value}>
                                  {t(value)}
                                </MenuItem>
                              ),
                            )}
                          </TextField>
                        </Box>
                      </CardContent>
                    </Card>
                    <Card>
                      <CardContent className="form-card">
                        <Typography
                          variant="h6"
                          sx={{
                            mb: 2.5,
                          }}
                        >
                          {t("scanDefaults")}
                        </Typography>
                        <Stack
                          direction="row"
                          sx={{
                            gap: 1.5,
                          }}
                        >
                          <TextField
                            fullWidth
                            label={t("targetFolder")}
                            value={draft.defaultTarget}
                            onChange={(e) =>
                              setDraft((d) => ({
                                ...d,
                                defaultTarget: e.target.value,
                              }))
                            }
                          />
                          <Button
                            variant="outlined"
                            disabled={disabled}
                            onClick={() => void chooseFolder(true)}
                            sx={{
                              whiteSpace: "nowrap",
                            }}
                          >
                            {t("chooseFolder")}
                          </Button>
                        </Stack>
                        <TextField
                          fullWidth
                          multiline
                          minRows={3}
                          label={t("exclusions")}
                          value={draft.excludedDirectories.join("\n")}
                          onChange={(e) =>
                            setDraft((d) => ({
                              ...d,
                              excludedDirectories: e.target.value.split("\n"),
                            }))
                          }
                          helperText={t("exclusionHelp")}
                          sx={{
                            my: 3,
                          }}
                        />
                        <Box className="two-column">
                          {(
                            [
                              "scanTimeoutSeconds",
                              "checkTimeoutSeconds",
                              "maxFileSizeMB",
                              "maxInodes",
                            ] as const
                          ).map((field, i) => (
                            <TextField
                              key={field}
                              type="number"
                              label={t(
                                (
                                  [
                                    "scanTimeout",
                                    "checkTimeout",
                                    "maxFileSize",
                                    "maxInodes",
                                  ] as const
                                )[i],
                              )}
                              value={draft[field]}
                              onChange={(e) =>
                                setDraft((d) => ({
                                  ...d,
                                  [field]: Number(e.target.value),
                                }))
                              }
                              slotProps={{
                                htmlInput: {
                                  min: 1,
                                  max:
                                    field === "maxInodes"
                                      ? 1000000
                                      : field === "maxFileSizeMB"
                                        ? 64
                                        : 3600,
                                },
                              }}
                            />
                          ))}
                        </Box>
                      </CardContent>
                    </Card>
                    <AutomationSettings
                      draft={draft}
                      saved={settings}
                      desktopAvailable={snapshot.automation.desktopAvailable}
                      setDraft={setDraft}
                      t={t}
                      disabled={disabled}
                    />
                    <Stack
                      direction="row"
                      sx={{
                        gap: 2,
                      }}
                    >
                      <Button
                        variant="contained"
                        disabled={actionPending || !loaded}
                        onClick={() => {
                          const clean = {
                            ...draft,
                            smtp: {
                              ...draft.smtp,
                              to: (draft.smtp.to ?? [])
                                .map((p) => p.trim())
                                .filter(Boolean),
                            },
                            excludedDirectories: draft.excludedDirectories
                              .map((p) => p.trim())
                              .filter(Boolean),
                          };
                          setDraft(clean);
                          void perform(async () => {
                            await api.SaveSettings(clean);
                            const saved = await api.GetSettings();
                            setSettings(saved);
                            setDraft(saved);
                            setTarget(saved.defaultTarget);
                            setExcludes(saved.excludedDirectories.join("\n"));
                            setToast(
                              translator(saved.language)("settingsSaved"),
                            );
                            await refresh();
                          });
                        }}
                      >
                        {t("saveSettings")}
                      </Button>
                      <Button
                        disabled={actionPending || !loaded}
                        onClick={() => setDraft(defaults())}
                      >
                        {t("resetSettings")}
                      </Button>
                    </Stack>
                    <Typography variant="body2" color="text.secondary">
                      {t("settingsHelp")}
                    </Typography>
                  </Stack>
                  <Card
                    sx={{
                      alignSelf: "start",
                    }}
                  >
                    <CardContent>
                      <PrivacyTipOutlined color="primary" />
                      <Typography
                        variant="h6"
                        sx={{
                          my: 2,
                        }}
                      >
                        {t("privacyTitle")}
                      </Typography>
                      <Typography variant="body2" color="text.secondary">
                        {t("privacyBody")}
                      </Typography>
                    </CardContent>
                  </Card>
                </Box>
              </>
            )}
          </Box>
        </Box>
      </Box>
      <Dialog
        open={intent !== null}
        onClose={() => setIntent(null)}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>{t("networkTitle")}</DialogTitle>
        <DialogContent>
          <Typography
            sx={{
              lineHeight: 1.9,
            }}
          >
            {t("networkBody")}
          </Typography>
          <Typography
            className="file-path"
            color="text.secondary"
            sx={{
              mt: 2,
            }}
          >
            {intent === "scan"
              ? target
              : mode === "file"
                ? sbomFile
                : scanResult?.target}
          </Typography>
        </DialogContent>
        <DialogActions
          sx={{
            p: 2.5,
          }}
        >
          <Button onClick={() => setIntent(null)}>{t("cancel")}</Button>
          <Button
            variant="contained"
            onClick={() => {
              const next = intent;
              setIntent(null);
              if (next === "scan") void startScan(true);
              else void startCheck();
            }}
          >
            {t("networkProceed")}
          </Button>
        </DialogActions>
      </Dialog>
      <Dialog
        open={!!selected}
        onClose={() => setSelected(null)}
        fullWidth
        maxWidth="md"
      >
        <DialogTitle>
          <Stack
            direction="row"
            sx={{
              justifyContent: "space-between",
              alignItems: "center",
            }}
          >
            <Typography component="span" variant="h6">
              {t("packageDetail")}
            </Typography>
            <IconButton
              aria-label={t("close")}
              onClick={() => setSelected(null)}
            >
              <Close />
            </IconButton>
          </Stack>
        </DialogTitle>
        <DialogContent>
          {selected && (
            <>
              <Typography variant="h6" className="file-path">
                {selected.name}
              </Typography>
              <Typography
                color="text.secondary"
                sx={{
                  mb: 3,
                }}
              >
                {selected.version || "—"} · {selected.ecosystem || "—"}
              </Typography>
              <HeldToggle
                language={settings.language}
                count={
                  selected.suppressed ??
                  selected.findings.filter((f) => f.suppressed).length
                }
                checked={showHeld}
                onChange={setShowHeld}
              />
              {selected.skipReason && (
                <Alert severity="warning">
                  {t(reasonKey(selected.skipReason))}
                </Alert>
              )}
              {!selected.skipReason && !selected.findings.length && (
                <Alert severity="info">{t("noKnown")}</Alert>
              )}
              {selected.findings
                .filter((f) => showHeld || !f.suppressed)
                .map((f) => (
                  <Box
                    key={f.id}
                    sx={{
                      mb: 3,
                    }}
                  >
                    <Chip
                      label={f.id}
                      color={f.suppressed ? "warning" : "default"}
                      variant="outlined"
                    />
                    <CVSSDetails
                      assessment={f.cvss}
                      language={settings.language}
                    />
                    <FindingStatus
                      language={settings.language}
                      assetId={report.summary?.assetId || "local"}
                      ecosystem={selected.ecosystem}
                      name={selected.name}
                      version={selected.version}
                      finding={f}
                      disabled={disabled}
                      onChanged={async () => {
                        const next = await api.GetReport();
                        setReport(next);
                        setSelected((previous) =>
                          previous
                            ? (next.packages.find(
                                (p) =>
                                  p.name === previous.name &&
                                  p.version === previous.version &&
                                  p.ecosystem === previous.ecosystem,
                              ) ?? null)
                            : null,
                        );
                        await refresh();
                      }}
                    />
                    <Typography
                      sx={{
                        mt: 1.5,
                        whiteSpace: "pre-wrap",
                        overflowWrap: "anywhere",
                      }}
                    >
                      {f.summary || t("noSummary")}
                    </Typography>
                    {f.aliases.length > 0 && (
                      <Typography
                        variant="body2"
                        color="text.secondary"
                        sx={{
                          mt: 1,
                        }}
                      >
                        {t("aliases")}: {f.aliases.join(", ")}
                      </Typography>
                    )}
                  </Box>
                ))}
            </>
          )}
        </DialogContent>
      </Dialog>
      <Dialog
        open={licenses !== null}
        onClose={() => setLicenses(null)}
        fullWidth
        maxWidth="md"
      >
        <DialogTitle>{t("licenses")}</DialogTitle>
        <DialogContent>
          <Box
            component="pre"
            sx={{
              whiteSpace: "pre-wrap",
              overflowWrap: "anywhere",
              fontSize: ".8rem",
            }}
          >
            {licenses}
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setLicenses(null)}>{t("close")}</Button>
        </DialogActions>
      </Dialog>
      <Snackbar
        open={!!toast}
        autoHideDuration={5500}
        onClose={() => setToast("")}
        message={toast}
        action={
          <IconButton
            color="inherit"
            aria-label={t("close")}
            onClick={() => setToast("")}
          >
            <Close fontSize="small" />
          </IconButton>
        }
      />
    </ThemeProvider>
  );
}
