// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import contactPolicy from "../../../shared/contact.json";
export const helpLinks = {
  github: "https://github.com/eijiikemura/MonaTrack",
  x: "https://x.com/eijiikemura",
  contact: (language: string) =>
    `https://eijiikemura.github.io/MonaTrack/${language === "ja" ? "ja/" : ""}start/contact/`,
  manual: (language: string) =>
    `https://eijiikemura.github.io/MonaTrack/${language === "ja" ? "ja/" : ""}`,
};
export function isHelpURL(url: string): boolean {
  return [
    helpLinks.github,
    helpLinks.x,
    helpLinks.manual("ja"),
    helpLinks.manual("en"),
    helpLinks.contact("ja"),
    helpLinks.contact("en"),
    ...contactPolicy.en.channels.map((channel) => channel.url),
  ].includes(url);
}
