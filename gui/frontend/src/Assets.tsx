// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { FindingStatus, HeldToggle, triageText } from "./Triage";
import { CVSSDetails, CVSSLegend } from "./CVSS";
import { useEffect, useState } from "react";
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Checkbox,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControlLabel,
  MenuItem,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TablePagination,
  TextField,
  Typography,
} from "@mui/material";
import { api } from "@/api";
import type {
  Asset,
  AssetInput,
  Overview,
  HistoryDetail,
  HistorySummary,
} from "./contracts";
import { assetTranslator, type AssetKey } from "./assets-i18n";

const types = [
  "local-pc",
  "windows-server",
  "linux-server",
  "application",
  "other",
] as const;
const empty = (): AssetInput => ({
  id: "",
  name: "",
  type: "other",
  description: "",
  enabled: true,
});
const date = (s: string | null | undefined, language: string) =>
  s && Number.isFinite(Date.parse(s))
    ? new Date(s).toLocaleString(language === "ja" ? "ja-JP" : "en-US")
    : "—";

function DiagnosisDetail({
  d,
  language,
  onChanged,
  disabled,
  editable = true,
}: {
  d: HistoryDetail;
  language: string;
  onChanged: () => Promise<void>;
  disabled: boolean;
  editable?: boolean;
}) {
  const [page, setPage] = useState(0);
  const [showHeld, setShowHeld] = useState(false);
  const t = assetTranslator(language);
  const stateLabel = (s: string) =>
    t(
      (s === "completed" || s === "failed" || s === "cancelled"
        ? s
        : "none") as AssetKey,
    );
  return (
    <Box>
      <Typography variant="body2">
        {d.entry.source} · {date(d.entry.completedAt, language)} ·{" "}
        {stateLabel(d.entry.status)}
      </Typography>
      {!editable && (
        <Alert severity="info">{triageText(language)("historical")}</Alert>
      )}
      <CVSSLegend language={language} />
      <HeldToggle
        language={language}
        count={d.report.summary?.suppressed ?? 0}
        checked={showHeld}
        onChange={setShowHeld}
      />
      {(d.report.packages ?? [])
        .slice(page * 25, page * 25 + 25)
        .map((p, i) => (
          <Box key={i} sx={{ mt: 1 }}>
            <Typography>
              {p.name} {p.version}
            </Typography>
            {p.skipReason && <Alert severity="warning">{p.skipReason}</Alert>}
            {(p.findings ?? [])
              .filter((f) => showHeld || !f.suppressed)
              .map((f) => (
                <Box key={f.id}>
                  <Typography
                    color={f.suppressed ? "warning.main" : "text.primary"}
                  >
                    {f.id} · {f.summary}
                  </Typography>
                  <CVSSDetails assessment={f.cvss} language={language} />
                  {editable && (
                    <FindingStatus
                      language={language}
                      assetId={d.report.summary?.assetId || "local"}
                      ecosystem={p.ecosystem}
                      name={p.name}
                      version={p.version}
                      finding={f}
                      disabled={disabled}
                      onChanged={onChanged}
                    />
                  )}
                </Box>
              ))}
          </Box>
        ))}
      <TablePagination
        component="div"
        count={d.report.packages?.length ?? 0}
        page={page}
        rowsPerPage={25}
        rowsPerPageOptions={[25]}
        onPageChange={(_, v) => setPage(v)}
      />
    </Box>
  );
}

export function AssetsOverview({
  language,
  revision,
  open,
}: {
  language: string;
  revision: string;
  open: () => void;
}) {
  const [overview, setOverview] = useState<Overview | null>(null);
  const [error, setError] = useState(false);
  const t = assetTranslator(language);
  useEffect(() => {
    let alive = true;
    api
      .GetAssets()
      .then((v) => {
        if (alive) {
          setOverview(v);
          setError(false);
        }
      })
      .catch(() => {
        if (alive) setError(true);
      });
    return () => {
      alive = false;
    };
  }, [revision]);
  if (error) return <Alert severity="error">{t("error")}</Alert>;
  if (!overview) return null;
  const metrics: [AssetKey, number][] = [
    ["assets", overview.catalog.assets?.length ?? 0],
    ["active", overview.activeSboms],
    ["suppressed", overview.suppressed ?? 0],
    ["unique", overview.uniqueVulnerabilities],
    ["findings", overview.findings],
    ["affected", overview.affectedAssets],
    ["staleAssets", overview.staleAssets],
  ];
  return (
    <Card sx={{ mb: 3 }}>
      <CardContent>
        <Stack direction="row" sx={{ justifyContent: "space-between" }}>
          <Typography variant="h6">{t("title")}</Typography>
          <Button onClick={open}>{t("detail")}</Button>
        </Stack>
        <Box
          sx={{
            display: "grid",
            gridTemplateColumns: "repeat(3, 1fr)",
            gap: 2,
          }}
        >
          {metrics.map(([key, value]) => (
            <Box key={key}>
              <Typography color="text.secondary" variant="body2">
                {t(key)}
              </Typography>
              <Typography variant="h5">{value}</Typography>
            </Box>
          ))}
        </Box>
        <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
          {t("actionCountsHelp")}
        </Typography>
        <Typography variant="body2" sx={{ mt: 2 }}>
          {t("batchAt")}: {date(overview.catalog.lastBatchAt, language)}
        </Typography>
        <Alert severity="info" sx={{ mt: 2 }}>
          {t("freshnessHelp")}
        </Alert>
      </CardContent>
    </Card>
  );
}
export function AssetsPage({
  language,
  disabled,
  revision,
}: {
  language: string;
  disabled: boolean;
  revision: string;
}) {
  const t = assetTranslator(language);
  const [data, setData] = useState<Overview | null>(null);
  const [selected, setSelected] = useState("local");
  const [edit, setEdit] = useState<AssetInput | null>(null);
  const [remove, setRemove] = useState<Asset | null>(null);
  const [upload, setUpload] = useState(false);
  const [form, setForm] = useState({ name: "", collection: "", file: "" });
  const [raw, setRaw] = useState<string | null>(null);
  const [history, setHistory] = useState<HistorySummary[]>([]);
  const [results, setResults] = useState<HistoryDetail[]>([]);
  const [record, setRecord] = useState<HistoryDetail | null>(null);
  const [intent, setIntent] = useState<{
    assetId: string;
    sbomId: string;
    all: boolean;
  } | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState(false);
  const [days, setDays] = useState(30);
  const blocked = disabled || pending;
  async function refresh() {
    const v = await api.GetAssets();
    setData(v);
    setDays(v.catalog.staleDays);
    const [h, r] = await Promise.all([
      api.ListAssetHistory(selected),
      api.GetAssetResults(selected),
    ]);
    setHistory(h);
    setResults(r);
  }
  useEffect(() => {
    let alive = true;
    Promise.all([
      api.GetAssets(),
      api.ListAssetHistory(selected),
      api.GetAssetResults(selected),
    ])
      .then(([v, h, r]) => {
        if (alive) {
          setData(v);
          setDays(v.catalog.staleDays);
          setHistory(h);
          setResults(r);
          setError(false);
        }
      })
      .catch(() => {
        if (alive) setError(true);
      });
    return () => {
      alive = false;
    };
  }, [selected, revision]);
  async function perform(work: () => Promise<void>) {
    setPending(true);
    setError(false);
    try {
      await work();
      await refresh();
    } catch {
      setError(true);
    } finally {
      setPending(false);
    }
  }
  const asset = (data?.catalog.assets ?? []).find((a) => a.id === selected);
  const summary = (data?.summaries ?? []).find((a) => a.asset.id === selected);
  const sboms = (data?.catalog.sboms ?? [])
    .filter((b) => b.assetId === selected)
    .slice()
    .reverse();
  const stateLabel = (s: string) =>
    t(
      (s in
      {
        no_sbom: 1,
        fresh: 1,
        stale: 1,
        unknown: 1,
        not_checked: 1,
        completed: 1,
        partial: 1,
        failed: 1,
        cancelled: 1,
      }
        ? s
        : "none") as AssetKey,
    );
  const details = (d: HistoryDetail, editable = true) => (
    <DiagnosisDetail
      key={d.entry.id}
      d={d}
      language={language}
      disabled={blocked}
      onChanged={refresh}
      editable={editable}
    />
  );
  return (
    <Stack spacing={2.5}>
      <Typography component="h1" variant="h4">
        {t("title")}
      </Typography>
      <Typography>{t("description")}</Typography>
      {error && <Alert severity="error">{t("error")}</Alert>}
      <Stack direction="row" spacing={2}>
        <Button
          disabled={blocked}
          variant="contained"
          onClick={() => setEdit(empty())}
        >
          {t("add")}
        </Button>
        <Button
          disabled={blocked}
          variant="outlined"
          onClick={() => setIntent({ all: true, assetId: "", sbomId: "" })}
        >
          {t("all")}
        </Button>
      </Stack>
      <Card sx={{ overflowX: "auto" }}>
        <Table size="small">
          <TableHead>
            <TableRow>
              {[
                "name",
                "type",
                "count",
                "generated",
                "registered",
                "checked",
                "findings",
                "freshness",
                "state",
              ].map((k) => (
                <TableCell key={k}>{t(k as AssetKey)}</TableCell>
              ))}
            </TableRow>
          </TableHead>
          <TableBody>
            {(data?.summaries ?? []).map((row) => (
              <TableRow key={row.asset.id} selected={selected === row.asset.id}>
                <TableCell>
                  <Button onClick={() => setSelected(row.asset.id)}>
                    {row.asset.name}
                  </Button>
                </TableCell>
                <TableCell>
                  {types.includes(row.asset.type as (typeof types)[number])
                    ? t(row.asset.type as AssetKey)
                    : row.asset.type}
                </TableCell>
                <TableCell>
                  {row.activeSboms} / {row.sboms}
                </TableCell>
                <TableCell>{date(row.lastGeneratedAt, language)}</TableCell>
                <TableCell>{date(row.lastRegisteredAt, language)}</TableCell>
                <TableCell>{date(row.lastCheckAt, language)}</TableCell>
                <TableCell>{row.findings}</TableCell>
                <TableCell>{stateLabel(row.freshness)}</TableCell>
                <TableCell>{stateLabel(row.status)}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </Card>
      <Stack direction="row" spacing={2}>
        <TextField
          type="number"
          label={t("staleDays")}
          sx={{ width: 240 }}
          value={days}
          onChange={(e) => setDays(Number(e.target.value))}
          slotProps={{ htmlInput: { min: 1, max: 3650 } }}
        />
        <Button
          disabled={blocked}
          onClick={() => void perform(() => api.SetSBOMStaleDays(days))}
        >
          {t("save")}
        </Button>
      </Stack>
      <Alert severity="info">{t("freshnessHelp")}</Alert>
      {asset && (
        <>
          <Card>
            <CardContent>
              <Typography variant="h6">{asset.name}</Typography>
              {!asset.enabled && <Chip size="small" label={t("disabled")} />}
              <Typography>{asset.description}</Typography>
              <Typography variant="body2">
                {asset.id} · {t("registered")}:{" "}
                {date(asset.createdAt, language)}
              </Typography>
              <Stack direction="row" spacing={1} sx={{ mt: 2 }}>
                <Button
                  disabled={blocked}
                  onClick={() => setEdit({ ...asset })}
                >
                  {t("edit")}
                </Button>
                <Button
                  disabled={blocked || asset.id === "local"}
                  color="error"
                  onClick={() => setRemove(asset)}
                >
                  {t("remove")}
                </Button>
                <Button
                  disabled={blocked}
                  onClick={() => {
                    setForm({ name: "", collection: "", file: "" });
                    setUpload(true);
                  }}
                >
                  {t("import")}
                </Button>
                <Button
                  disabled={blocked || !summary?.activeSboms}
                  variant="outlined"
                  onClick={() =>
                    setIntent({ all: false, assetId: asset.id, sbomId: "" })
                  }
                >
                  {t("check")}
                </Button>
              </Stack>
              {asset.id === "local" && (
                <Alert severity="info" sx={{ mt: 2 }}>
                  {t("local")}
                </Alert>
              )}
            </CardContent>
          </Card>
          <Typography variant="h6">{t("sboms")}</Typography>
          {sboms.map((b) => (
            <Card key={b.id}>
              <CardContent>
                <Stack direction="row" spacing={1}>
                  <Typography variant="h6">{b.name}</Typography>
                  <Chip
                    size="small"
                    label={t(b.active ? "latest" : "archived")}
                  />
                  <Chip
                    size="small"
                    color={
                      !b.generatedAt ||
                      Date.now() - Date.parse(b.generatedAt) > days * 86400000
                        ? "warning"
                        : "default"
                    }
                    label={
                      !b.generatedAt
                        ? t("unknown")
                        : Date.now() - Date.parse(b.generatedAt) >
                            days * 86400000
                          ? t("stale")
                          : t("fresh")
                    }
                  />
                </Stack>
                <Typography variant="body2">
                  {b.id} · {b.collection} · {b.format} · {t("packages")}:{" "}
                  {b.packages}
                </Typography>
                <Typography variant="body2">
                  {t("generated")}: {date(b.generatedAt, language)} /{" "}
                  {t("registered")}: {date(b.registeredAt, language)}
                </Typography>
                <Typography variant="body2">
                  {t("tool")}: {b.tool || "—"}
                </Typography>
                <Stack direction="row" spacing={1}>
                  <Button
                    disabled={blocked}
                    onClick={() =>
                      void perform(async () => {
                        const d = await api.GetAssetSBOM(b.id);
                        setRaw(d.json);
                      })
                    }
                  >
                    {t("view")}
                  </Button>
                  <Button
                    disabled={blocked}
                    onClick={() =>
                      void perform(async () => {
                        await api.ExportAssetSBOM(b.id);
                      })
                    }
                  >
                    {t("export")}
                  </Button>
                  <Button
                    disabled={blocked}
                    onClick={() =>
                      setIntent({ all: false, assetId: "", sbomId: b.id })
                    }
                  >
                    {t("checkSBOM")}
                  </Button>
                </Stack>
              </CardContent>
            </Card>
          ))}
          <Typography variant="h6">{t("results")}</Typography>
          {!results.length && <Alert severity="info">{t("noResults")}</Alert>}
          {results.map((d) => (
            <Card key={d.entry.id}>
              <CardContent>{details(d)}</CardContent>
            </Card>
          ))}
          <Typography variant="h6">{t("history")}</Typography>
          {history.map((h) => (
            <Box key={h.id}>
              <Button
                onClick={() =>
                  void perform(async () =>
                    setRecord(await api.GetHistory(h.id)),
                  )
                }
              >
                {t("record")}: {date(h.completedAt, language)}
              </Button>{" "}
              · {stateLabel(h.status)} · {h.findings}
            </Box>
          ))}
        </>
      )}
      <Dialog
        open={edit !== null}
        onClose={() => !pending && setEdit(null)}
        fullWidth
      >
        <DialogTitle>{edit?.id ? t("edit") : t("add")}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            {edit && (
              <>
                <TextField
                  label={t("name")}
                  value={edit.name}
                  onChange={(e) => setEdit({ ...edit, name: e.target.value })}
                />
                <TextField
                  select
                  label={t("type")}
                  value={edit.type}
                  onChange={(e) => setEdit({ ...edit, type: e.target.value })}
                >
                  {types.map((type) => (
                    <MenuItem key={type} value={type}>
                      {t(type)}
                    </MenuItem>
                  ))}
                </TextField>
                <TextField
                  label={t("descriptionLabel")}
                  multiline
                  value={edit.description}
                  onChange={(e) =>
                    setEdit({ ...edit, description: e.target.value })
                  }
                />
                <FormControlLabel
                  control={
                    <Checkbox
                      checked={edit.enabled}
                      onChange={(_, v) => setEdit({ ...edit, enabled: v })}
                    />
                  }
                  label={t("enabled")}
                />
              </>
            )}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setEdit(null)} disabled={pending}>
            {t("cancel")}
          </Button>
          <Button
            disabled={blocked || !edit?.name.trim()}
            onClick={() =>
              void perform(async () => {
                if (edit) {
                  await api.SaveAsset(edit);
                  setEdit(null);
                }
              })
            }
          >
            {t("save")}
          </Button>
        </DialogActions>
      </Dialog>
      <Dialog
        open={upload}
        onClose={() => !pending && setUpload(false)}
        fullWidth
      >
        <DialogTitle>{t("import")}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField
              label={t("sbomName")}
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
            />
            <TextField
              label={t("collection")}
              value={form.collection}
              helperText={t("collectionHelp")}
              onChange={(e) => setForm({ ...form, collection: e.target.value })}
            />
            <TextField
              label={t("file")}
              value={form.file}
              onChange={(e) => setForm({ ...form, file: e.target.value })}
            />
            <Button
              disabled={pending}
              onClick={() =>
                void perform(async () => {
                  const file = await api.ChooseSBOM();
                  if (file) setForm((f) => ({ ...f, file }));
                })
              }
            >
              {t("choose")}
            </Button>
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setUpload(false)} disabled={pending}>
            {t("cancel")}
          </Button>
          <Button
            disabled={blocked || !form.file || !form.name || !form.collection}
            onClick={() =>
              void perform(async () => {
                await api.ImportAssetSBOM({ ...form, assetId: selected });
                setUpload(false);
              })
            }
          >
            {t("import")}
          </Button>
        </DialogActions>
      </Dialog>
      <Dialog
        open={remove !== null}
        onClose={() => !pending && setRemove(null)}
      >
        <DialogTitle>
          {t("remove")}: {remove?.name}
        </DialogTitle>
        <DialogContent>{t("removeHelp")}</DialogContent>
        <DialogActions>
          <Button disabled={pending} onClick={() => setRemove(null)}>
            {t("cancel")}
          </Button>
          <Button
            disabled={blocked}
            color="error"
            onClick={() =>
              void perform(async () => {
                if (remove) {
                  await api.DeleteAsset(remove.id);
                  setRemove(null);
                  setSelected("local");
                }
              })
            }
          >
            {t("remove")}
          </Button>
        </DialogActions>
      </Dialog>
      <Dialog open={intent !== null} onClose={() => setIntent(null)}>
        <DialogTitle>{t("consent")}</DialogTitle>
        <DialogContent>
          {t("privacy")}
          <Typography sx={{ mt: 2 }}>
            {intent?.all
              ? t("all")
              : intent?.assetId
                ? asset?.name
                : sboms.find((b) => b.id === intent?.sbomId)?.name}
          </Typography>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setIntent(null)}>{t("cancel")}</Button>
          <Button
            disabled={blocked}
            onClick={() =>
              void perform(async () => {
                if (intent) {
                  await api.StartAssetCheck({ ...intent, allowNetwork: true });
                  setIntent(null);
                }
              })
            }
          >
            {t("consent")}
          </Button>
        </DialogActions>
      </Dialog>
      <Dialog
        open={raw !== null}
        onClose={() => setRaw(null)}
        fullWidth
        maxWidth="md"
      >
        <DialogTitle>SBOM</DialogTitle>
        <DialogContent>
          <Box
            component="pre"
            sx={{
              whiteSpace: "pre-wrap",
              overflowWrap: "anywhere",
              fontSize: 12,
            }}
          >
            {raw}
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setRaw(null)}>{t("close")}</Button>
        </DialogActions>
      </Dialog>
      <Dialog
        open={record !== null}
        onClose={() => setRecord(null)}
        fullWidth
        maxWidth="md"
      >
        <DialogTitle>{t("results")}</DialogTitle>
        <DialogContent>{record && details(record, false)}</DialogContent>
        <DialogActions>
          <Button onClick={() => setRecord(null)}>{t("close")}</Button>
        </DialogActions>
      </Dialog>
    </Stack>
  );
}
