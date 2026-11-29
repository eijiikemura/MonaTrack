// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import App from "../src/App";
import { api, assetCalls } from "./mock-api";

describe("asset management", () => {
  it("registers multiple collections, keeps generations and requires diagnosis consent", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(
      screen.getByRole("button", { name: "管理対象", exact: true }),
    );
    const add = screen.getByRole("button", { name: "管理対象を追加" });
    await waitFor(() => expect(add).toBeEnabled());
    await user.click(add);
    await user.type(screen.getByLabelText("管理対象名"), "Web Server A");
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", {
        name: "保存",
        exact: true,
      }),
    );
    await user.click(
      await screen.findByRole("button", { name: "Web Server A", exact: true }),
    );
    for (const key of ["OS", "Application", "OS"]) {
      await user.click(
        screen.getByRole("button", { name: "SBOMを登録", exact: true }),
      );
      const d = within(screen.getByRole("dialog"));
      await user.type(d.getByLabelText("SBOM名"), key);
      await user.type(d.getByLabelText("収集対象キー"), key);
      await user.type(
        d.getByLabelText("SPDX 2.3 JSONファイル"),
        "/test/sample.spdx.json",
      );
      await user.click(
        d.getByRole("button", { name: "SBOMを登録", exact: true }),
      );
      await waitFor(() =>
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
      );
    }
    const v = await api.GetAssets();
    expect(v.catalog.sboms).toHaveLength(3);
    expect(v.catalog.sboms?.filter((b) => b.active)).toHaveLength(2);
    expect(screen.getAllByText("生成日時不明").length).toBeGreaterThan(0);
    await user.click(
      screen.getByRole("button", { name: "この資産を診断", exact: true }),
    );
    expect(assetCalls).toHaveLength(0);
    await user.click(
      within(screen.getByRole("dialog")).getByRole("button", {
        name: "OSV.devへの送信に同意して診断",
      }),
    );
    await waitFor(() => expect(assetCalls).toHaveLength(1));
    expect(assetCalls[0]).toMatchObject({
      assetId: "asset-1",
      allowNetwork: true,
      all: false,
    });
  });
  it("shows separate unique-ID and asset/package totals on the dashboard", async () => {
    render(<App />);
    expect(
      await screen.findByText("脆弱性ID数（重複除外）"),
    ).toBeInTheDocument();
    expect(
      screen.getByText("影響資産・パッケージ・版の検出件数"),
    ).toBeInTheDocument();
  });
});
