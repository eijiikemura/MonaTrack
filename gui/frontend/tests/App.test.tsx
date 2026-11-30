// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import App from "../src/App";
import { calls, setPlatform } from "./mock-api";
describe("desktop workflows", () => {
  it("opens Help with version, copyright and the bundled application license", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(
      screen.getByRole("button", { name: "ヘルプ", exact: true }),
    );
    expect(await screen.findByText("0.5.0-dev")).toBeInTheDocument();
    expect(
      screen.getByText("Copyright 2026 eiji ikemura", { exact: true }),
    ).toBeInTheDocument();
    expect(
      screen.getByText("Apache License 2.0", { exact: true }),
    ).toBeInTheDocument();
    await user.click(
      screen.getByRole("button", { name: "Apache License 2.0の全文を表示" }),
    );
    expect(screen.getByText(/Version 2.0, January 2004/)).toBeVisible();
    expect(calls.scan).toHaveLength(0);
    expect(calls.check).toHaveLength(0);
  });
  it.each(["windows", "linux"])(
    "collects system inventory on %s without starting network diagnosis",
    async (platform) => {
      setPlatform(platform);
      const user = userEvent.setup();
      render(<App />);
      await user.click(
        screen.getByRole("button", { name: "フォルダスキャン", exact: true }),
      );
      const button = screen.getByRole("button", {
        name: "このPCのインストール済みソフトを収集",
        exact: true,
      });
      await waitFor(() => expect(button).toBeEnabled());
      await user.click(button);
      await waitFor(() => expect(calls.scan).toHaveLength(1));
      expect(calls.scan[0]).toEqual({
        system: true,
        target: "",
        excludedDirectories: [],
      });
      expect(calls.check).toHaveLength(0);
    },
  );
  it("disables system inventory on unsupported development hosts", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(
      screen.getByRole("button", { name: "フォルダスキャン", exact: true }),
    );
    expect(
      screen.getByRole("button", {
        name: "このPCのインストール済みソフトを収集",
        exact: true,
      }),
    ).toBeDisabled();
    expect(screen.getByText(/PC全体の収集はWindows/)).toBeInTheDocument();
    expect(calls.scan).toHaveLength(0);
  });
  (it("scans with exclusions, exports, requires consent and shows findings", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(
      screen.getByRole("button", { name: "フォルダスキャン", exact: true }),
    );
    const choose = screen.getByRole("button", {
      name: "フォルダを選択",
      exact: true,
    });
    await waitFor(() => expect(choose).toBeEnabled());
    await user.click(choose);
    expect(screen.getByLabelText("対象フォルダ")).toHaveValue("/test/project");
    await user.type(screen.getByLabelText("除外フォルダ"), "archive\nvideo");
    await user.click(
      screen.getByRole("button", { name: "スキャンを開始", exact: true }),
    );
    await waitFor(() =>
      expect(screen.getByText("package-lock.json")).toBeInTheDocument(),
    );
    expect(calls.scan[0]).toEqual({
      system: false,
      target: "/test/project",
      excludedDirectories: ["archive", "video"],
    });
    expect(calls.check).toHaveLength(0);
    await user.click(screen.getByRole("button", { name: "SBOMを保存" }));
    expect(calls.exports).toBe(1);
    await user.click(
      screen.getByRole("button", { name: "このスキャンを診断" }),
    );
    await user.click(screen.getByRole("button", { name: "診断を開始" }));
    expect(screen.getByRole("dialog")).toHaveTextContent("OSV.devへ照合します");
    expect(calls.check).toHaveLength(0);
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", {
        name: "同意して開始",
      }),
    );
    await waitFor(() =>
      expect(screen.getByText("example-package")).toBeInTheDocument(),
    );
    expect(calls.check).toHaveLength(1);
    await user.click(
      screen.getByRole("button", { name: "詳細: example-package" }),
    );
    expect(screen.getByRole("dialog")).toHaveTextContent("GHSA-test-example");
  }),
    it("saves language and default scope locally through the service", async () => {
      const user = userEvent.setup();
      render(<App />);
      await user.click(
        screen.getByRole("button", { name: "設定", exact: true }),
      );
      await waitFor(() =>
        expect(
          screen.getByRole("button", { name: "設定を保存" }),
        ).toBeEnabled(),
      );
      await user.click(screen.getByLabelText("表示言語"));
      await user.click(await screen.findByRole("option", { name: "English" }));
      await user.type(screen.getByLabelText("対象フォルダ"), "/saved");
      await user.type(screen.getByLabelText("除外フォルダ"), "archive");
      await user.click(screen.getByRole("button", { name: "設定を保存" }));
      await waitFor(() =>
        expect(
          screen.getByRole("heading", { name: "Settings" }),
        ).toBeInTheDocument(),
      );
      expect(calls.saves[0]).toMatchObject({
        language: "en",
        defaultTarget: "/saved",
        excludedDirectories: ["archive"],
      });
      await user.click(
        screen.getByRole("button", { name: "Folder scan", exact: true }),
      );
      expect(screen.getByLabelText("Target folder")).toHaveValue("/saved");
    }),
    it("does not start a network query when the consent dialog is dismissed", async () => {
      const user = userEvent.setup();
      render(<App />);
      await user.click(
        screen.getByRole("button", { name: "脆弱性診断", exact: true }),
      );
      await waitFor(() =>
        expect(
          screen.getByRole("button", { name: "SBOMファイルを使う" }),
        ).toBeEnabled(),
      );
      await user.click(
        screen.getByRole("button", { name: "SBOMファイルを使う" }),
      );
      await user.click(screen.getByRole("button", { name: "SBOMを選択" }));
      await user.click(screen.getByRole("button", { name: "診断を開始" }));
      await user.click(
        within(screen.getByRole("dialog")).getByRole("button", {
          name: "キャンセル",
        }),
      );
      expect(calls.check).toHaveLength(0);
    }));
});

it("removes GUI scheduling controls and keeps secrets out of settings", async () => {
  const user = userEvent.setup();
  render(<App />);
  await user.click(screen.getByRole("button", { name: "設定", exact: true }));
  await waitFor(() =>
    expect(screen.getByRole("button", { name: "設定を保存" })).toBeEnabled(),
  );
  await user.type(screen.getByLabelText("対象フォルダ"), "/scheduled");
  expect(
    screen.queryByLabelText("定期診断を有効にする"),
  ).not.toBeInTheDocument();
  expect(
    screen.queryByLabelText("診断間隔（分・5〜10080）"),
  ).not.toBeInTheDocument();
  expect(calls.saves).toHaveLength(0);
  await user.type(
    screen.getByLabelText("Slack Incoming Webhook URL"),
    "https://hooks.slack.com/services/TEST/ONLY/NOTREAL",
  );
  await user.click(screen.getByRole("button", { name: "Webhookを保存" }));
  await waitFor(() =>
    expect(screen.getByLabelText("Slack Incoming Webhook URL")).toHaveValue(""),
  );
  await user.click(screen.getByRole("button", { name: "設定を保存" }));
  await waitFor(() => expect(calls.saves).toHaveLength(1));
  expect(calls.saves[0]).toMatchObject({
    defaultTarget: "/scheduled",
  });
  expect(JSON.stringify(calls.saves)).not.toContain("hooks.slack.com");
  expect(calls.saves[0]).not.toHaveProperty("scheduleEnabled");
  expect(calls.saves[0]).not.toHaveProperty("scheduleIntervalMinutes");
});

it("saves SMTP settings and secrets separately, with explicit test-send confirmation", async () => {
  const user = userEvent.setup();
  render(<App />);
  await user.click(screen.getByRole("button", { name: "設定", exact: true }));
  await waitFor(() =>
    expect(screen.getByRole("button", { name: "設定を保存" })).toBeEnabled(),
  );
  await user.click(screen.getByLabelText("SMTPメール通知を有効にする"));
  await user.type(screen.getByLabelText("SMTPホスト"), "smtp.example.test");
  await user.type(
    screen.getByLabelText("送信元メールアドレス"),
    "sender@example.test",
  );
  await user.type(
    screen.getByLabelText("送信先メールアドレス"),
    "one@example.test\ntwo@example.test",
  );
  await user.type(
    screen.getByLabelText("SMTPパスワード"),
    "TEST-SECRET-NOT-A-PASSWORD",
  );
  expect(screen.getByLabelText("SMTPパスワード")).toHaveAttribute(
    "type",
    "password",
  );
  await user.click(
    screen.getByRole("button", { name: "SMTPパスワードを保存" }),
  );
  await waitFor(() =>
    expect(screen.getByLabelText("SMTPパスワード")).toHaveValue(""),
  );
  await user.click(screen.getByRole("button", { name: "設定を保存" }));
  await waitFor(() => expect(calls.saves).toHaveLength(1));
  expect(JSON.stringify(calls.saves)).not.toContain("TEST-SECRET");
  expect(calls.saves[0]).toMatchObject({
    emailEnabled: true,
    smtp: { to: ["one@example.test", "two@example.test"] },
    notificationConditions: { new: true, failure: true, success: false },
  });
  await user.click(screen.getByRole("button", { name: "テスト通知を送信" }));
  expect(screen.getByRole("dialog")).toHaveTextContent("two@example.test");
  await user.click(
    within(screen.getByRole("dialog")).getByRole("button", {
      name: "送信する",
      exact: true,
    }),
  );
  await waitFor(() => expect(screen.getByText(/email:/)).toBeInTheDocument());
});
