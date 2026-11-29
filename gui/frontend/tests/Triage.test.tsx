// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import App from "../src/App";
import { api } from "./mock-api";

describe("finding handling", () => {
  it("requires a deferral reason, hides held findings and allows reopening", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(
      screen.getByRole("button", { name: "脆弱性診断", exact: true }),
    );
    // Invoke the mock backend to seed an ordinary completed diagnosis.
    await api.StartCheck({
      sbom: "/test/sample.spdx.json",
      allowNetwork: true,
    });
    await user.click(
      await screen.findByRole("button", { name: "詳細: example-package" }),
    );
    await user.click(
      screen.getByRole("button", {
        name: "対応ステータスを変更: GHSA-test-example",
      }),
    );
    const dialogs = screen.getAllByRole("dialog");
    const editor = within(dialogs[dialogs.length - 1]);
    await user.click(editor.getByLabelText("対応ステータス"));
    await user.click(screen.getByRole("option", { name: "保留", exact: true }));
    expect(
      editor.getByRole("button", { name: "保存", exact: true }),
    ).toBeDisabled();
    await user.type(
      editor.getByLabelText(/判断理由・代替対策/),
      "アクセス制限で制御済み",
    );
    await user.click(editor.getByRole("button", { name: "保存", exact: true }));
    await waitFor(() => expect(screen.getAllByRole("dialog")).toHaveLength(1));
    expect(
      screen.queryByRole("button", {
        name: "対応ステータスを変更: GHSA-test-example",
      }),
    ).not.toBeInTheDocument();
    await user.click(screen.getByLabelText("保留・リスク受容も表示"));
    expect(screen.getByText("アクセス制限で制御済み")).toBeInTheDocument();
    const r = await api.GetReport();
    expect(r.summary?.findings).toBe(0);
    expect(r.summary?.suppressed).toBe(1);
    await user.click(
      screen.getByRole("button", {
        name: "対応ステータスを変更: GHSA-test-example",
      }),
    );
    const all = screen.getAllByRole("dialog");
    const restore = within(all[all.length - 1]);
    await user.click(restore.getByLabelText("対応ステータス"));
    await user.click(
      screen.getByRole("option", { name: "未対応", exact: true }),
    );
    await user.click(
      restore.getByRole("button", { name: "保存", exact: true }),
    );
    await waitFor(async () =>
      expect((await api.GetReport()).summary?.findings).toBe(1),
    );
    expect((await api.ListFindingStatuses()).history).toHaveLength(2);
  });
});
