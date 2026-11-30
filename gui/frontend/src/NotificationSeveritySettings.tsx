// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import {
  Box,
  Button,
  Checkbox,
  FormControlLabel,
  Stack,
  Typography,
} from "@mui/material";
import type { Settings } from "./contracts";
import { severityColors } from "./CVSS";
import { severityCopy } from "./severity-i18n";
import { notificationSeverityCopy } from "./notification-severity-i18n";

type Filters = Settings["notificationSeverity"];
type Filter = Filters["slack"];
export const defaultNotificationLevels = () => [
  "critical",
  "high",
  "medium",
  "low",
];
export const defaultNotificationFilters = (): Filters => ({
  slack: { levels: defaultNotificationLevels(), includeUnknown: false },
  email: { levels: defaultNotificationLevels(), includeUnknown: false },
});
const categories = [
  ["critical", "9.0–10.0"],
  ["high", "7.0–8.9"],
  ["medium", "4.0–6.9"],
  ["low", "0.1–3.9"],
  ["none", "0.0"],
] as const;

export function NotificationSeveritySettings({
  channel,
  value,
  onChange,
  language,
  disabled,
}: {
  channel: "slack" | "email";
  value?: Filter;
  onChange: (filter: Filter) => void;
  language: string;
  disabled: boolean;
}) {
  const t = notificationSeverityCopy(language),
    rating = severityCopy(language);
  const current: Filter = {
    levels: value?.levels ?? defaultNotificationLevels(),
    includeUnknown: value?.includeUnknown ?? false,
  };
  const title = channel === "slack" ? t.slack : t.email;
  return (
    <Box
      component="fieldset"
      aria-label={title}
      sx={{
        border: "1px solid",
        borderColor: "divider",
        borderRadius: 2,
        p: 2,
        m: 0,
      }}
    >
      <Box component="legend" sx={{ px: 1 }}>
        {title}
      </Box>
      <Stack spacing={1}>
        <Typography variant="body2" color="text.secondary">
          {t.help}
        </Typography>
        <Stack direction="row" spacing={1} sx={{ flexWrap: "wrap" }}>
          <Button
            size="small"
            disabled={disabled}
            onClick={() =>
              onChange({ levels: ["critical"], includeUnknown: false })
            }
          >
            {t.criticalOnly}
          </Button>
          <Button
            size="small"
            disabled={disabled}
            onClick={() =>
              onChange({ levels: ["critical", "high"], includeUnknown: false })
            }
          >
            {t.highAndAbove}
          </Button>
          <Button
            size="small"
            disabled={disabled}
            onClick={() =>
              onChange({
                levels: ["critical", "high", "medium"],
                includeUnknown: false,
              })
            }
          >
            {t.mediumAndAbove}
          </Button>
          <Button
            size="small"
            disabled={disabled}
            onClick={() =>
              onChange({
                levels: defaultNotificationLevels(),
                includeUnknown: false,
              })
            }
          >
            {t.defaults}
          </Button>
          <Button
            size="small"
            disabled={disabled}
            onClick={() => onChange({ levels: [], includeUnknown: false })}
          >
            {t.clear}
          </Button>
        </Stack>
        {categories.map(([level, range]) => (
          <FormControlLabel
            key={level}
            sx={{ m: 0, alignItems: "flex-start" }}
            control={
              <Checkbox
                disabled={disabled}
                checked={current.levels!.includes(level)}
                sx={{
                  color: severityColors[level].border,
                  "&.Mui-checked": { color: severityColors[level].border },
                }}
                onChange={(_, on) =>
                  onChange({
                    ...current,
                    levels: categories
                      .map(([key]) => key)
                      .filter((key) =>
                        key === level ? on : current.levels!.includes(key),
                      ),
                  })
                }
              />
            }
            label={
              <Box sx={{ py: 0.5 }}>
                <Typography variant="body2" sx={{ fontWeight: 700 }}>
                  {range} · {rating.levels[level][0]}
                </Typography>
                <Typography variant="caption">
                  {rating.levels[level][1]}
                </Typography>
              </Box>
            }
          />
        ))}
        <FormControlLabel
          control={
            <Checkbox
              disabled={disabled}
              checked={current.includeUnknown}
              onChange={(_, on) => onChange({ ...current, includeUnknown: on })}
            />
          }
          label={t.unknown}
        />
        <Typography variant="caption">{t.unknownHelp}</Typography>
        <Typography variant="caption">{t.historyHelp}</Typography>
      </Stack>
    </Box>
  );
}
