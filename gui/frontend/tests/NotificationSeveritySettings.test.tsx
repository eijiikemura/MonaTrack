// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { useState } from "react";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import {
  NotificationSeveritySettings,
  defaultNotificationFilters,
} from "../src/NotificationSeveritySettings";
function Harness({
  language = "ja",
  disabled = false,
}: {
  language?: string;
  disabled?: boolean;
}) {
  const [filters, setFilters] = useState(defaultNotificationFilters());
  return (
    <>
      {(["slack", "email"] as const).map((channel) => (
        <NotificationSeveritySettings
          key={channel}
          channel={channel}
          value={filters[channel]}
          language={language}
          disabled={disabled}
          onChange={(filter) => setFilters({ ...filters, [channel]: filter })}
        />
      ))}
    </>
  );
}
it("defaults to four scored levels and keeps Slack and email independent", async () => {
  render(<Harness />);
  const groups = screen.getAllByRole("group");
  for (const group of groups) {
    const boxes = within(group).getAllByRole("checkbox");
    expect(boxes).toHaveLength(6);
    boxes.forEach((b, i) =>
      i < 4 ? expect(b).toBeChecked() : expect(b).not.toBeChecked(),
    );
  }
  await userEvent.click(within(groups[0]).getAllByRole("button")[0]);
  within(groups[0])
    .getAllByRole("checkbox")
    .forEach((b, i) =>
      i === 0 ? expect(b).toBeChecked() : expect(b).not.toBeChecked(),
    );
  expect(
    within(groups[1])
      .getAllByRole("checkbox")
      .filter((b) => (b as HTMLInputElement).checked),
  ).toHaveLength(4);
  await userEvent.click(
    within(groups[1]).getByRole("button", { name: "すべて解除", exact: true }),
  );
  within(groups[1])
    .getAllByRole("checkbox")
    .forEach((b) => expect(b).not.toBeChecked());
  await userEvent.click(within(groups[1]).getAllByRole("checkbox")[5]);
  expect(within(groups[1]).getAllByRole("checkbox")[5]).toBeChecked();
  await userEvent.click(
    within(groups[1]).getByRole("button", {
      name: "0.1以上（既定）",
      exact: true,
    }),
  );
  within(groups[1])
    .getAllByRole("checkbox")
    .forEach((b, i) =>
      i < 4 ? expect(b).toBeChecked() : expect(b).not.toBeChecked(),
    );
});
it("allows none separately and renders English categories", async () => {
  render(<Harness language="en" />);
  const group = screen.getAllByRole("group")[0];
  expect(within(group).getByText(/9.0–10.0 · Critical/)).toBeVisible();
  await userEvent.click(within(group).getAllByRole("checkbox")[4]);
  expect(within(group).getAllByRole("checkbox")[4]).toBeChecked();
  expect(within(group).getAllByRole("checkbox")[5]).not.toBeChecked();
});
it("locks all notification severity controls while busy", () => {
  render(<Harness disabled />);
  screen.getAllByRole("checkbox").forEach((b) => expect(b).toBeDisabled());
  screen.getAllByRole("button").forEach((b) => expect(b).toBeDisabled());
});

it.each([
  ["ja", "7.0以上（重要 / High）", 2],
  ["ja", "4.0以上（警告 / Medium）", 3],
  ["en", "7.0+ (High)", 2],
  ["en", "4.0+ (Medium)", 3],
])(
  "%s preset %s includes all higher categories",
  async (language, label, count) => {
    render(<Harness language={language as string} />);
    const groups = screen.getAllByRole("group");
    await userEvent.click(within(groups[0]).getAllByRole("checkbox")[5]);
    await userEvent.click(
      within(groups[0]).getByRole("button", {
        name: label as string,
        exact: true,
      }),
    );
    within(groups[0])
      .getAllByRole("checkbox")
      .forEach((box, i) =>
        i < (count as number)
          ? expect(box).toBeChecked()
          : expect(box).not.toBeChecked(),
      );
    expect(
      within(groups[1])
        .getAllByRole("checkbox")
        .filter((box) => (box as HTMLInputElement).checked),
    ).toHaveLength(4);
  },
);
