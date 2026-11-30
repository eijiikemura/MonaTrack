// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import {
  Accordion,
  AccordionDetails,
  AccordionSummary,
  Box,
  Chip,
  Stack,
  Tooltip,
  Typography,
} from "@mui/material";
import ExpandMore from "@mui/icons-material/ExpandMore";
import ReportProblemOutlined from "@mui/icons-material/ReportProblemOutlined";
import type { Finding } from "./contracts";
import { severityCopy } from "./severity-i18n";

type Assessment = NonNullable<Finding["cvss"]>;
type Level = keyof ReturnType<typeof severityCopy>["levels"];
export const severityColors = {
  critical: { bg: "#b91c1c", fg: "#ffffff", border: "#991b1b" },
  high: { bg: "#ffedd5", fg: "#9a3412", border: "#c2410c" },
  medium: { bg: "#fef9c3", fg: "#854d0e", border: "#a16207" },
  low: { bg: "#dbeafe", fg: "#1d4ed8", border: "#2563eb" },
  none: { bg: "#e2e8f0", fg: "#334155", border: "#64748b" },
  unknown: { bg: "#f1f5f9", fg: "#475569", border: "#64748b" },
} as const;
const valid = (a?: Assessment | null) =>
  a?.score != null &&
  Number.isFinite(a.score) &&
  a.score >= 0 &&
  a.score <= 10 &&
  a.level in severityColors &&
  a.level !== "unknown";

export function CVSSBadge({
  assessment,
  language,
}: {
  assessment?: Assessment | null;
  language: string;
}) {
  const t = severityCopy(language);
  const known = valid(assessment);
  const level: Level = known ? (assessment!.level as Level) : "unknown";
  const color = severityColors[level];
  const label = known
    ? `${assessment!.score!.toFixed(1)} · ${t.levels[level][0]}`
    : t.unknown;
  return (
    <Tooltip
      describeChild
      title={`${t.title}: ${t.levels[level][1]}${known ? ` · CVSS ${assessment!.version}` : ""}`}
    >
      <Chip
        size="small"
        className={`cvss-badge cvss-${level}`}
        label={label}
        icon={level === "critical" ? <ReportProblemOutlined /> : undefined}
        sx={{
          backgroundColor: color.bg,
          color: color.fg,
          border: `${level === "critical" ? 2 : 1}px ${known ? "solid" : "dashed"} ${color.border}`,
          fontWeight: 800,
          fontVariantNumeric: "tabular-nums",
          height: "auto",
          minHeight: 30,
          "& .MuiChip-label": { whiteSpace: "normal", py: 0.5 },
          "& .MuiChip-icon": { color: "inherit" },
        }}
      />
    </Tooltip>
  );
}

export function PackageCVSS({
  findings,
  showHeld,
  language,
}: {
  findings: Finding[];
  showHeld: boolean;
  language: string;
}) {
  const visible = findings.filter((f) => showHeld || !f.suppressed);
  const t = severityCopy(language);
  if (!visible.length)
    return (
      <Typography variant="body2" aria-label={t.noFindings}>
        —
      </Typography>
    );
  const known = visible.map((f) => f.cvss).filter((a) => valid(a));
  const best = known.reduce<Assessment | undefined>(
    (best, a) => (!best || a!.score! > best.score! ? a! : best),
    undefined,
  );
  return (
    <Stack spacing={0.5} sx={{ alignItems: "flex-start" }}>
      <CVSSBadge assessment={best} language={language} />
      {known.length > 0 && known.length < visible.length && (
        <Typography variant="caption">{t.missing}</Typography>
      )}
    </Stack>
  );
}

export function CVSSDetails({
  assessment,
  language,
}: {
  assessment?: Assessment | null;
  language: string;
}) {
  const t = severityCopy(language);
  return (
    <Box sx={{ my: 1 }}>
      <Stack
        direction="row"
        sx={{ gap: 1, alignItems: "center", flexWrap: "wrap" }}
      >
        <Typography variant="body2" sx={{ fontWeight: 700 }}>
          {t.title}
        </Typography>
        <CVSSBadge assessment={assessment} language={language} />
        {valid(assessment) && (
          <Typography variant="body2">CVSS {assessment!.version}</Typography>
        )}
      </Stack>
      <Typography variant="caption" component="p" sx={{ mt: 0.5 }}>
        {t.base}
      </Typography>
      {assessment?.metrics?.length ? (
        <Box component="details" sx={{ mt: 1, overflowWrap: "anywhere" }}>
          <Box component="summary" sx={{ cursor: "pointer" }}>
            {t.all}
          </Box>
          <Typography variant="body2" sx={{ my: 1 }}>
            {t.policy}
          </Typography>
          {assessment.metrics.map((m, i) => (
            <Box
              key={i}
              sx={{
                borderLeft: "3px solid",
                borderColor: "divider",
                pl: 1,
                my: 1,
              }}
            >
              <CVSSBadge
                assessment={{ ...assessment, ...m }}
                language={language}
              />
              <Typography variant="body2">
                {m.version
                  ? `CVSS ${m.version} · `
                  : m.type
                    ? `${m.type} · `
                    : ""}
                {t.source}: {m.source || t.sourceMissing}
              </Typography>
              <Typography
                variant="body2"
                sx={{ fontFamily: "monospace", overflowWrap: "anywhere" }}
              >
                {t.vector}: {m.vector || "—"}
              </Typography>
              {m.reason && (
                <Typography variant="body2">{t.invalidMetric}</Typography>
              )}
            </Box>
          ))}
        </Box>
      ) : (
        <Typography variant="body2">{t.invalid}</Typography>
      )}
      {assessment?.score === 0 && (
        <Typography variant="body2" sx={{ mt: 1 }}>
          {t.noneNote}
        </Typography>
      )}
    </Box>
  );
}

export function CVSSLegend({ language }: { language: string }) {
  const t = severityCopy(language);
  const ranges = [
    ["critical", "9.0–10.0"],
    ["high", "7.0–8.9"],
    ["medium", "4.0–6.9"],
    ["low", "0.1–3.9"],
    ["none", "0.0"],
  ] as const;
  return (
    <Accordion
      disableGutters
      elevation={0}
      sx={{ border: "1px solid", borderColor: "divider", my: 1 }}
    >
      <AccordionSummary expandIcon={<ExpandMore />}>
        <Typography sx={{ fontWeight: 700 }}>{t.legend}</Typography>
      </AccordionSummary>
      <AccordionDetails>
        <Stack spacing={1}>
          {ranges.map(([level, range]) => (
            <Stack
              direction="row"
              sx={{ gap: 1, flexWrap: "wrap", alignItems: "center" }}
              key={level}
            >
              <Box
                sx={{
                  width: 12,
                  height: 12,
                  borderRadius: "50%",
                  backgroundColor: severityColors[level].bg,
                  border: `2px solid ${severityColors[level].border}`,
                }}
              />
              <Typography sx={{ fontWeight: 700 }}>
                {range} · {t.levels[level][0]}
              </Typography>
              <Typography variant="body2">{t.levels[level][1]}</Typography>
            </Stack>
          ))}
          <Typography variant="body2">{t.invalid}</Typography>
          <Typography variant="body2">{t.noneNote}</Typography>
          <Typography variant="body2">{t.policy}</Typography>
        </Stack>
      </AccordionDetails>
    </Accordion>
  );
}
