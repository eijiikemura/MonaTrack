// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { test, expect } from "@playwright/test";
test("scan, check, filter and change language", async ({ page }) => {
  const external: string[] = [];
  page.on("request", (r) => {
    if (
      !r.url().startsWith("http://127.0.0.1:9246") &&
      !r.url().startsWith("data:")
    )
      external.push(r.url());
  });
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "ソフトウェア構成を、見える形に。" }),
  ).toBeVisible();
  await page
    .getByRole("button", { name: "フォルダスキャン", exact: true })
    .click();
  await page
    .getByRole("button", { name: "フォルダを選択", exact: true })
    .click();
  await page
    .getByLabel("除外フォルダ")
    .fill("local/publication\nmonabase-video");
  await page
    .getByRole("button", { name: "スキャンを開始", exact: true })
    .click();
  await expect(
    page.getByText("package-lock.json", { exact: true }),
  ).toBeVisible();
  await page.screenshot({
    path: "../../bin/validation/gui-scan.png",
    fullPage: true,
  });
  await page.getByRole("button", { name: "このスキャンを診断" }).click();
  await page.getByRole("button", { name: "診断を開始" }).click();
  await expect(page.getByRole("dialog")).toContainText("OSV.devへ照合します");
  await page.getByRole("button", { name: "同意して開始" }).click();
  await expect(
    page.getByText("example-package", { exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "未照合", exact: true }).click();
  await expect(page.getByText("example-package", { exact: true })).toHaveCount(
    0,
  );
  await expect(page.getByText("main", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "すべて", exact: true }).click();
  await page.getByRole("button", { name: "詳細: example-package" }).click();
  await expect(page.getByRole("dialog")).toContainText("GHSA-test-example");
  await page.getByRole("button", { name: "閉じる", exact: true }).click();
  await page.screenshot({
    path: "../../bin/validation/gui-results.png",
    fullPage: true,
  });
  await page.getByRole("button", { name: "設定", exact: true }).click();
  await page.getByLabel("表示言語").click();
  await page.getByRole("option", { name: "English" }).click();
  await page.getByRole("button", { name: "設定を保存" }).click();
  await expect(
    page.getByRole("heading", { name: "Settings", exact: true }),
  ).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await page.getByRole("button", { name: "Help", exact: true }).click();
  await page.getByRole("button", { name: "Open-source licenses" }).click();
  await expect(page.getByRole("dialog")).toContainText("@mui/material");
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await page.getByRole("button", { name: "Settings", exact: true }).click();
  await page.screenshot({
    path: "../../bin/validation/gui-settings.png",
    fullPage: true,
  });
  expect(external).toEqual([]);
});
test("scan-and-check starts only after consent", async ({ page }) => {
  await page.goto("/");
  await page
    .getByRole("button", { name: "フォルダスキャン", exact: true })
    .click();
  await page
    .getByRole("button", { name: "フォルダを選択", exact: true })
    .click();
  await page.getByLabel("スキャン後にOSV.devで診断する").check();
  await page
    .getByRole("button", { name: "スキャンして診断", exact: true })
    .click();
  await page.getByRole("button", { name: "同意して開始" }).click();
  await expect(
    page.getByText("example-package", { exact: true }),
  ).toBeVisible();
});

test("cancel stops a scan without publishing results", async ({ page }) => {
  await page.goto("/");
  await page
    .getByRole("button", { name: "フォルダスキャン", exact: true })
    .click();
  await page
    .getByRole("button", { name: "フォルダを選択", exact: true })
    .click();
  await page
    .getByRole("button", { name: "スキャンを開始", exact: true })
    .click();
  await page.getByRole("button", { name: "キャンセル", exact: true }).click();
  await expect(page.getByText("処理をキャンセルしました")).toBeVisible();
  await expect(
    page.getByText("package-lock.json", { exact: true }),
  ).toHaveCount(0);
});

test("schedule consent and persisted history view", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "設定", exact: true }).click();
  await page.getByLabel("対象フォルダ").fill("/test/project");
  await page.getByLabel("定期診断を有効にする").click();
  await expect(page.getByRole("dialog")).toContainText("OSV.dev");
  await page.getByRole("button", { name: "同意して有効にする" }).click();
  await page.getByLabel("診断間隔（分・5〜10080）").fill("30");
  await page.getByRole("button", { name: "設定を保存" }).click();
  await expect(
    page.getByText("設定を保存しました", { exact: true }),
  ).toBeVisible();
  await page.screenshot({
    path: "../../bin/validation/gui-phase4-settings.png",
    fullPage: true,
  });
  await page
    .getByRole("button", { name: "フォルダスキャン", exact: true })
    .click();
  await page
    .getByRole("button", { name: "スキャンを開始", exact: true })
    .click();
  await expect(
    page.getByText("package-lock.json", { exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "このスキャンを診断" }).click();
  await page.getByRole("button", { name: "診断を開始", exact: true }).click();
  await page.getByRole("button", { name: "同意して開始" }).click();
  await expect(
    page.getByText("example-package", { exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "診断履歴", exact: true }).click();
  await expect(
    page.getByRole("cell", { name: "/test/project 手動診断", exact: true }),
  ).toBeVisible();
  await page.screenshot({
    path: "../../bin/validation/gui-phase4-history.png",
    fullPage: true,
  });
  await page
    .getByRole("cell")
    .filter({ has: page.getByRole("button") })
    .first()
    .getByRole("button")
    .click();
  await expect(page.getByRole("dialog")).toContainText("GHSA-test-example");
});

test("SMTP settings, conditions and explicit mock test notification", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "設定", exact: true }).click();
  await page.getByLabel("SMTPメール通知を有効にする").check();
  await page
    .getByLabel("SMTPホスト", { exact: true })
    .fill("smtp.example.test");
  await page
    .getByLabel("送信元メールアドレス", { exact: true })
    .fill("sender@example.test");
  await page
    .getByLabel("送信先メールアドレス", { exact: true })
    .fill("one@example.test\ntwo@example.test");
  await page.getByLabel("診断成功時にも通知").check();
  await page.getByRole("button", { name: "設定を保存", exact: true }).click();
  await expect(
    page.getByText("設定を保存しました", { exact: true }),
  ).toBeVisible();
  await page
    .getByRole("button", { name: "テスト通知を送信", exact: true })
    .click();
  await expect(page.getByRole("dialog")).toContainText("two@example.test");
  await page.getByRole("button", { name: "送信する", exact: true }).click();
  await expect(page.getByText(/email:/)).toBeVisible();
  await page.screenshot({
    path: "../../bin/validation/gui-smtp-settings.png",
    fullPage: true,
  });
});

test("asset registration, multiple SBOM collections and batch consent", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "管理対象", exact: true }).click();
  await page
    .getByRole("button", { name: "管理対象を追加", exact: true })
    .click();
  await page.getByLabel("管理対象名").fill("Web Server A");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "保存", exact: true })
    .click();
  await page.getByRole("button", { name: "Web Server A", exact: true }).click();
  for (const key of ["OS", "Web application"]) {
    await page.getByRole("button", { name: "SBOMを登録", exact: true }).click();
    await page.getByLabel("SBOM名").fill(key);
    await page.getByLabel("収集対象キー").fill(key);
    await page
      .getByLabel("SPDX 2.3 JSONファイル")
      .fill("/test/server.spdx.json");
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "SBOMを登録", exact: true })
      .click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
  }
  await expect(page.getByText("生成日時不明", { exact: true })).toHaveCount(4);
  await page.getByRole("button", { name: "すべて診断", exact: true }).click();
  await expect(page.getByRole("dialog")).toContainText("OSV.dev");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "OSV.devへの送信に同意して診断" })
    .click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.screenshot({
    path: "../../bin/validation/gui-assets.png",
    fullPage: true,
  });
});

test("defer a vulnerability with a reason and reopen it", async ({ page }) => {
  await page.goto("/");
  await page
    .getByRole("button", { name: "フォルダスキャン", exact: true })
    .click();
  await page
    .getByRole("button", { name: "フォルダを選択", exact: true })
    .click();
  await page.getByLabel("スキャン後にOSV.devで診断する").check();
  await page
    .getByRole("button", { name: "スキャンして診断", exact: true })
    .click();
  await page.getByRole("button", { name: "同意して開始" }).click();
  await page.getByRole("button", { name: "詳細: example-package" }).click();
  await page
    .getByRole("button", { name: "対応ステータスを変更: GHSA-test-example" })
    .click();
  const editor = page.getByRole("dialog").last();
  await editor.getByLabel("対応ステータス").click();
  await page.getByRole("option", { name: "保留", exact: true }).click();
  await expect(
    editor.getByRole("button", { name: "保存", exact: true }),
  ).toBeDisabled();
  await editor
    .getByLabel(/判断理由・代替対策/)
    .fill("バージョン更新が困難。外部アクセスを制限して管理。");
  await editor.getByRole("button", { name: "保存", exact: true }).click();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await expect(
    page.getByRole("button", {
      name: "対応ステータスを変更: GHSA-test-example",
    }),
  ).toHaveCount(0);
  await page.getByLabel("保留・リスク受容も表示").check();
  await expect(
    page.getByText("バージョン更新が困難。外部アクセスを制限して管理。", {
      exact: true,
    }),
  ).toBeVisible();
  await page.screenshot({
    path: "../../bin/validation/gui-triage.png",
    fullPage: true,
  });
  await page
    .getByRole("button", { name: "対応ステータスを変更: GHSA-test-example" })
    .click();
  const restore = page.getByRole("dialog").last();
  await expect(restore).toContainText("変更履歴");
  await restore.getByLabel("対応ステータス").click();
  await page.getByRole("option", { name: "未対応", exact: true }).click();
  await restore.getByRole("button", { name: "保存", exact: true }).click();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await expect(
    page.getByRole("dialog").getByText("未対応", { exact: true }),
  ).toBeVisible();
});

test("Help shows app information and both application and third-party licenses", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "ヘルプ", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "ヘルプ", exact: true }),
  ).toBeVisible();
  await expect(page.getByText("0.5.0-dev", { exact: true })).toBeVisible();
  await expect(
    page.getByText("Copyright 2026 eiji ikemura", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: "オンラインマニュアル" }),
  ).toHaveAttribute("href", "https://eijiikemura.github.io/MonaTrack/ja/");
  await expect(
    page.getByRole("link", { name: "GitHub", exact: true }),
  ).toHaveAttribute("href", "https://github.com/eijiikemura/MonaTrack");
  await expect(
    page.getByRole("link", { name: "X", exact: true }),
  ).toHaveAttribute("href", "https://x.com/eijiikemura");
  await expect(
    page.getByRole("link", { name: "お問い合わせ", exact: true }),
  ).toHaveAttribute(
    "href",
    "https://eijiikemura.github.io/MonaTrack/ja/start/contact/",
  );
  await page
    .getByRole("button", { name: "その他の非公開相談 — XのDM（@eijiikemura）" })
    .click();
  await expect(
    page.getByText(
      "フォロー関係にかかわらず、すべてのアカウントからのメッセージリクエストを受け付けています。",
      { exact: true },
    ),
  ).toBeVisible();
  await page.screenshot({
    path: "../../bin/validation/gui-help.png",
    fullPage: true,
  });
  await page
    .getByRole("button", { name: "Apache License 2.0の全文を表示" })
    .click();
  await expect(page.locator("pre")).toContainText("Version 2.0, January 2004");
  await page
    .getByRole("button", { name: "オープンソースライセンス", exact: true })
    .click();
  await expect(page.getByRole("dialog")).toContainText("@mui/material");
});
