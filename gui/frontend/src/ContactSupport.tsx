// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { useState, type MouseEvent } from "react";
import {
  Accordion,
  AccordionSummary,
  AccordionDetails,
  Alert,
  Button,
  Card,
  CardContent,
  Stack,
  Typography,
} from "@mui/material";
import ExpandMore from "@mui/icons-material/ExpandMore";
import policy from "../../../shared/contact.json";
import { api } from "@/api";
import { helpLinks } from "./help-links";
import type { Key } from "./i18n";

export function ContactSupport({
  language,
  t,
}: {
  language: string;
  t: (key: Key) => string;
}) {
  const content = language === "ja" ? policy.ja : policy.en;
  const [failed, setFailed] = useState(false);
  const open = async (event: MouseEvent<HTMLAnchorElement>, url: string) => {
    event.preventDefault();
    setFailed(false);
    try {
      await api.OpenExternal(url);
    } catch {
      setFailed(true);
    }
  };
  return (
    <Card>
      <CardContent>
        <Stack spacing={2}>
          <Typography variant="h6">{content.title}</Typography>
          <Typography>{content.intro}</Typography>
          {failed && (
            <Alert severity="error" onClose={() => setFailed(false)}>
              {t("external_link_failed")}
            </Alert>
          )}
          <div>
            {content.channels.map((channel) => (
              <Accordion key={channel.id} disableGutters>
                <AccordionSummary expandIcon={<ExpandMore />}>
                  <Typography sx={{ fontWeight: 600 }}>
                    {channel.title} — {channel.label}
                  </Typography>
                </AccordionSummary>
                <AccordionDetails>
                  <Stack spacing={1.5}>
                    {channel.body.map((text, i) => (
                      <div key={i}>
                        <Typography>{text}</Typography>
                        {i === 0 && channel.emphasis && (
                          <Typography sx={{ fontWeight: 700, mt: 1 }}>
                            {channel.emphasis}
                          </Typography>
                        )}
                      </div>
                    ))}
                    <Button
                      component="a"
                      href={channel.url}
                      variant="outlined"
                      onClick={(event) => void open(event, channel.url)}
                    >
                      {channel.label}
                    </Button>
                  </Stack>
                </AccordionDetails>
              </Accordion>
            ))}
          </div>
          <Accordion disableGutters>
            <AccordionSummary expandIcon={<ExpandMore />}>
              {content.details}
            </AccordionSummary>
            <AccordionDetails>
              <Stack spacing={1.5}>
                <Typography variant="subtitle1" sx={{ fontWeight: 700 }}>
                  {content.reportTitle}
                </Typography>
                {content.report.map((text) => (
                  <Typography key={text}>{text}</Typography>
                ))}
                <Typography variant="subtitle1" sx={{ fontWeight: 700 }}>
                  {content.privacyTitle}
                </Typography>
                {content.privacy.map((text) => (
                  <Typography key={text}>{text}</Typography>
                ))}
                <Typography variant="subtitle1" sx={{ fontWeight: 700 }}>
                  {content.supportTitle}
                </Typography>
                <Typography>{content.support}</Typography>
              </Stack>
            </AccordionDetails>
          </Accordion>
          <Button
            component="a"
            href={helpLinks.contact(language)}
            onClick={(event) => void open(event, helpLinks.contact(language))}
          >
            {content.readMore}
          </Button>
        </Stack>
      </CardContent>
    </Card>
  );
}
