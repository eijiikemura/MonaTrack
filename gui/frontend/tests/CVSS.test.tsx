// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { CVSSBadge, CVSSDetails, CVSSLegend, PackageCVSS } from "../src/CVSS";
import type { Finding } from "../src/contracts";
type Assessment = NonNullable<Finding["cvss"]>;
const assessment = (score: number, level: string): Assessment => ({
  score,
  level,
  version: "3.1",
  source: "NVD",
  vector: "CVSS:3.1/AV:N",
  metrics: [],
});
it.each([
  [9.8, "critical", "緊急 / Critical"],
  [8.1, "high", "重要 / High"],
  [5.4, "medium", "警告 / Medium"],
  [2.2, "low", "注意 / Low"],
  [0, "none", "なし / None"],
])(
  "displays %s with the severity class and readable text",
  (score, level, label) => {
    const { container } = render(
      <CVSSBadge
        language="ja"
        assessment={assessment(score as number, level as string)}
      />,
    );
    expect(
      screen.getByText(`${(score as number).toFixed(1)} · ${label}`),
    ).toBeVisible();
    expect(container.querySelector(`.cvss-${level}`)).not.toBeNull();
  },
);
it("distinguishes absent assessments from an actual zero and preserves English labels", () => {
  render(
    <>
      <CVSSBadge language="en" />
      <CVSSBadge language="en" assessment={assessment(0, "none")} />
    </>,
  );
  expect(screen.getByText("Unavailable")).toBeVisible();
  expect(screen.getByText("0.0 · None")).toBeVisible();
});
it("shows original vectors and assessment sources without hiding alternative ratings", async () => {
  const a = assessment(9.8, "critical");
  a.metrics = [
    { ...a, reason: "" },
    {
      ...assessment(0, "none"),
      source: "CNA",
      vector: "CVSS:3.1/AV:L",
      reason: "",
    },
  ];
  render(<CVSSDetails assessment={a} language="ja" />);
  await userEvent.click(screen.getByText("すべての評価"));
  expect(screen.getByText(/評価元: NVD/)).toBeVisible();
  expect(screen.getByText(/評価元: CNA/)).toBeVisible();
  expect(screen.getByText(/元のベクター: CVSS:3.1\/AV:N/)).toBeVisible();
});
it("does not promote suppressed findings into the actionable package score", () => {
  const findings: Finding[] = [
    {
      id: "CVE-held",
      summary: "",
      aliases: [],
      suppressed: true,
      cvss: assessment(10, "critical"),
    },
    {
      id: "CVE-open",
      summary: "",
      aliases: [],
      cvss: assessment(5.4, "medium"),
    },
    { id: "CVE-unknown", summary: "", aliases: [] },
  ];
  const { rerender } = render(
    <PackageCVSS findings={findings} showHeld={false} language="ja" />,
  );
  expect(screen.getByText("5.4 · 警告 / Medium")).toBeVisible();
  expect(screen.getByText("ほかの項目にCVSS情報なし")).toBeVisible();
  expect(screen.queryByText(/10.0/)).toBeNull();
  rerender(<PackageCVSS findings={findings} showHeld={true} language="ja" />);
  expect(screen.getByText("10.0 · 緊急 / Critical")).toBeVisible();
  rerender(<PackageCVSS findings={[]} showHeld={false} language="ja" />);
  expect(screen.getByLabelText("表示対象の脆弱性なし")).toHaveTextContent("—");
});
it("explains thresholds, zero and unavailable data in the legend", async () => {
  render(<CVSSLegend language="ja" />);
  await userEvent.click(
    screen.getByRole("button", { name: "CVSSスコアの見方" }),
  );
  expect(screen.getByText(/9.0–10.0/)).toBeVisible();
  expect(screen.getByText("早急な対応が必要")).toBeVisible();
  expect(screen.getByText(/安全や脆弱性の解消を保証しません/)).toBeVisible();
});

it("identifies non-CVSS assessments as unavailable rather than zero", async () => {
  const a: Assessment = {
    ...assessment(0, "none"),
    score: null,
    level: "unknown",
    version: "",
    metrics: [
      {
        type: "Ubuntu",
        version: "",
        score: null,
        level: "unknown",
        source: "UBUNTU-fixture",
        vector: "high",
        reason: "unsupported_type",
      },
    ],
  };
  render(<CVSSDetails assessment={a} language="ja" />);
  await userEvent.click(screen.getByText("すべての評価"));
  expect(screen.getByText(/Ubuntu · 評価元/)).toBeVisible();
  expect(screen.queryByText(/0.0/)).toBeNull();
});
