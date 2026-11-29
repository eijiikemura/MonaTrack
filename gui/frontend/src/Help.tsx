// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { useEffect, useState, type MouseEvent } from "react";
import { ContactSupport } from "./ContactSupport";
import GitHub from "@mui/icons-material/GitHub";
import MenuBookOutlined from "@mui/icons-material/MenuBookOutlined";
import { helpLinks } from "./help-links";
import {
  Accordion,
  AccordionDetails,
  AccordionSummary,
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  CircularProgress,
  Stack,
  Typography,
} from "@mui/material";
import ExpandMore from "@mui/icons-material/ExpandMore";
import { api } from "@/api";
import type { Key } from "./i18n";
import type { AppInfo } from "../bindings/monatrack/internal/desktop/models";

export function HelpPage({
  t,
  language,
  onLicenses,
}: {
  t: (key: Key) => string;
  language: string;
  onLicenses: () => void;
}) {
  const [info, setInfo] = useState<AppInfo | null>(null);
  const [failed, setFailed] = useState(false);
  const [linkFailed, setLinkFailed] = useState(false);
  const openLink = async (
    event: MouseEvent<HTMLAnchorElement>,
    url: string,
  ) => {
    event.preventDefault();
    setLinkFailed(false);
    try {
      await api.OpenExternal(url);
    } catch {
      setLinkFailed(true);
    }
  };
  useEffect(() => {
    let active = true;
    api
      .GetAppInfo()
      .then((value) => {
        if (active) setInfo(value);
      })
      .catch(() => {
        if (active) setFailed(true);
      });
    return () => {
      active = false;
    };
  }, []);
  return (
    <Stack spacing={3}>
      <Box>
        <Typography variant="h4" component="h1">
          {t("help")}
        </Typography>
        <Typography color="text.secondary" sx={{ mt: 1 }}>
          {t("helpSubtitle")}
        </Typography>
      </Box>
      <Card>
        <CardContent>
          <Stack spacing={2}>
            <Typography variant="h6">{t("helpLinks")}</Typography>
            <Stack
              direction="row"
              useFlexGap
              sx={{ flexWrap: "wrap", gap: 1.5 }}
            >
              <Button
                component="a"
                href={helpLinks.manual(language)}
                variant="contained"
                startIcon={<MenuBookOutlined />}
                onClick={(event) =>
                  void openLink(event, helpLinks.manual(language))
                }
              >
                {t("onlineManual")}
              </Button>
              <Button
                component="a"
                href={helpLinks.github}
                variant="outlined"
                startIcon={<GitHub />}
                onClick={(event) => void openLink(event, helpLinks.github)}
              >
                {t("github")}
              </Button>
              <Button
                component="a"
                href={helpLinks.x}
                variant="outlined"
                onClick={(event) => void openLink(event, helpLinks.x)}
              >
                {t("xProfile")}
              </Button>
              <Button
                component="a"
                href={helpLinks.contact(language)}
                variant="outlined"
                onClick={(event) =>
                  void openLink(event, helpLinks.contact(language))
                }
              >
                {t("contact")}
              </Button>
            </Stack>
            <Typography variant="body2" color="text.secondary">
              {t("openInBrowser")}
            </Typography>
            {linkFailed && (
              <Alert severity="error" onClose={() => setLinkFailed(false)}>
                {t("external_link_failed")}
              </Alert>
            )}
          </Stack>
        </CardContent>
      </Card>
      <ContactSupport language={language} t={t} />
      <Card>
        <CardContent>
          <Stack spacing={2}>
            <Typography variant="h6">{t("aboutApp")}</Typography>
            <Typography>{t("appDescription")}</Typography>
            {failed ? (
              <Alert severity="error">{t("appInfoFailed")}</Alert>
            ) : !info ? (
              <CircularProgress size={24} />
            ) : (
              <>
                <Typography variant="h5">{info.name}</Typography>
                <Box
                  component="dl"
                  sx={{
                    m: 0,
                    display: "grid",
                    gridTemplateColumns: { xs: "1fr", sm: "max-content 1fr" },
                    gap: 1,
                  }}
                >
                  <Typography component="dt" color="text.secondary">
                    {t("version")}
                  </Typography>
                  <Typography component="dd" sx={{ m: 0 }}>
                    {info.version}
                  </Typography>
                  <Typography component="dt" color="text.secondary">
                    {t("appLicense")}
                  </Typography>
                  <Typography component="dd" sx={{ m: 0 }}>
                    {info.license}
                  </Typography>
                  <Typography component="dt" color="text.secondary">
                    {t("appCopyright")}
                  </Typography>
                  <Typography component="dd" sx={{ m: 0 }}>
                    {info.copyright}
                  </Typography>
                </Box>
                <Accordion disableGutters>
                  <AccordionSummary expandIcon={<ExpandMore />}>
                    {t("viewAppLicense")}
                  </AccordionSummary>
                  <AccordionDetails>
                    <Box
                      component="pre"
                      sx={{
                        whiteSpace: "pre-wrap",
                        overflowWrap: "anywhere",
                        fontSize: ".8rem",
                        maxHeight: 480,
                        overflowY: "auto",
                      }}
                    >
                      {info.licenseText}
                    </Box>
                  </AccordionDetails>
                </Accordion>
              </>
            )}
            <Typography color="text.secondary">
              {t("thirdPartyHelp")}
            </Typography>
            <Button variant="outlined" onClick={onLicenses}>
              {t("licenses")}
            </Button>
          </Stack>
        </CardContent>
      </Card>
      <Card>
        <CardContent>
          <Typography variant="h6">{t("quickStart")}</Typography>
          <Box component="ol" sx={{ pl: 3, "& li": { my: 2 } }}>
            {(["helpCollect", "helpCheck", "helpManage"] as Key[]).map(
              (key) => (
                <Typography component="li" key={key}>
                  {t(key)}
                </Typography>
              ),
            )}
          </Box>
          <Alert severity="info">{t("helpLimits")}</Alert>
        </CardContent>
      </Card>
    </Stack>
  );
}
