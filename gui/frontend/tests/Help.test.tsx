// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { HelpPage } from "../src/Help";
import { translator } from "../src/i18n";
import { api, calls } from "./mock-api";
afterEach(() => vi.restoreAllMocks());
it.each(["ja", "en"] as const)(
  "opens language-specific manual and project links using the native browser API (%s)",
  async (language) => {
    const user = userEvent.setup();
    render(
      <HelpPage
        t={translator(language)}
        language={language}
        onLicenses={() => {}}
      />,
    );
    await screen.findByText("0.5.0-dev");
    const manual = screen.getByRole("link", {
      name: language === "ja" ? "オンラインマニュアル" : "Online manual",
    });
    const url = `https://eijiikemura.github.io/MonaTrack/${language === "ja" ? "ja/" : ""}`;
    expect(manual).toHaveAttribute("href", url);
    await user.click(manual);
    const github = screen.getByRole("link", { name: "GitHub" });
    expect(github).toHaveAttribute(
      "href",
      "https://github.com/eijiikemura/MonaTrack",
    );
    await user.click(github);
    const x = screen.getByRole("link", { name: "X", exact: true });
    expect(x).toHaveAttribute("href", "https://x.com/eijiikemura");
    await user.click(x);
    expect(calls.external).toEqual([
      url,
      "https://github.com/eijiikemura/MonaTrack",
      "https://x.com/eijiikemura",
    ]);
  },
);
it("reports a browser-open failure without navigating the app", async () => {
  vi.spyOn(api, "OpenExternal").mockRejectedValue(new Error("native failure"));
  const user = userEvent.setup();
  render(<HelpPage t={translator("ja")} language="ja" onLicenses={() => {}} />);
  await screen.findByText("0.5.0-dev");
  await user.click(screen.getByRole("link", { name: "オンラインマニュアル" }));
  expect(
    (await screen.findByText(/リンクを開けませんでした/)).closest(
      '[role="alert"]',
    ),
  ).toBeInTheDocument();
  expect(
    screen.getByRole("heading", { name: "ヘルプ", exact: true }),
  ).toBeInTheDocument();
});

it.each(["ja", "en"] as const)(
  "shows the shared contact policy and opens the four support destinations (%s)",
  async (language) => {
    const { default: policy } = await import("../../../shared/contact.json");
    const content = language === "ja" ? policy.ja : policy.en;
    const user = userEvent.setup();
    render(
      <HelpPage
        t={translator(language)}
        language={language}
        onLicenses={() => {}}
      />,
    );
    await screen.findByText("0.5.0-dev");
    expect(screen.getByText(content.intro)).toBeInTheDocument();
    for (const channel of content.channels) {
      await user.click(
        screen.getByRole("button", {
          name: `${channel.title} — ${channel.label}`,
        }),
      );
      const link = screen.getByRole("link", {
        name: channel.label,
        exact: true,
      });
      expect(link).toHaveAttribute("href", channel.url);
      await user.click(link);
    }
    expect(calls.external).toEqual(
      content.channels.map((channel) => channel.url),
    );
    expect(screen.getByText(content.channels[3].emphasis)).toBeVisible();
    await user.click(screen.getByRole("button", { name: content.details }));
    expect(screen.getByText(content.support)).toBeVisible();
    const contact = screen.getByRole("link", {
      name: language === "ja" ? "お問い合わせ" : "Contact & support",
      exact: true,
    });
    expect(contact).toHaveAttribute(
      "href",
      `https://eijiikemura.github.io/MonaTrack/${language === "ja" ? "ja/" : ""}start/contact/`,
    );
  },
);
