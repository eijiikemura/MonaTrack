// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
// Render the real frontend with its existing mock backend; no external services.
import { createRequire } from "node:module";
import { spawn, spawnSync } from "node:child_process";
import { mkdir, writeFile, stat } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import path from "node:path";
import assert from "node:assert/strict";
const root = fileURLToPath(new URL("../", import.meta.url));
const frontend = path.join(root, "gui/frontend");
const require = createRequire(path.join(frontend, "package.json"));
const { chromium, expect } = require("@playwright/test");
const port = 9247;
const origin = `http://127.0.0.1:${port}`;
const output = path.join(root, "assets/readme");
const work = path.join(root, "bin/readme-demo");
const chrome =
  process.env.MONATRACK_CHROME_PATH ||
  "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const ffmpeg = process.env.MONATRACK_FFMPEG || "ffmpeg";
const copy = {
  ja: {
    badge: "開発版・サンプルデータ / 実通信なし",
    captions: [
      "構成を知る。脆弱性を見える化。",
      "対象を選んで、SBOMを生成",
      "既知の脆弱性と未照合を確認",
      "CVSSスコアで緊急度を把握",
      "通知する重大度をメール・Slack別に選択",
      "定期診断はCLIをcron・タスクスケジューラから",
    ],
    settings: "設定",
    scan: "フォルダスキャン",
    choose: "フォルダを選択",
    startScan: "スキャンを開始",
    diagnose: "このスキャンを診断",
    startCheck: "診断を開始",
    agree: "同意して開始",
    details: "詳細: example-package",
    close: "閉じる",
    slack: "Slack通知の重大度",
    email: "メール通知の重大度",
    high: "7.0以上（重要 / High）",
    medium: "4.0以上（警告 / Medium）",
    footer: "GUIは手動操作。定期実行はCLIで。",
    example: "CLIの実行例",
  },
  en: {
    badge: "DEVELOPMENT UI / SAMPLE DATA / NO EXTERNAL CALLS",
    captions: [
      "Know your software. See its vulnerabilities.",
      "Choose a folder and generate an SBOM",
      "Review known vulnerabilities and unmatched packages",
      "Understand urgency with CVSS scores",
      "Choose email and Slack notification severities separately",
      "Schedule the CLI with cron or Windows Task Scheduler",
    ],
    settings: "Settings",
    scan: "Folder scan",
    choose: "Choose folder",
    startScan: "Start scan",
    diagnose: "Check this scan",
    startCheck: "Start check",
    agree: "Agree and start",
    details: "Details: example-package",
    close: "Close",
    slack: "Slack notification severity",
    email: "Email notification severity",
    high: "7.0+ (High)",
    medium: "4.0+ (Medium)",
    footer: "Manual GUI checks. Recurring CLI runs.",
    example: "CLI example",
  },
};
await mkdir(output, { recursive: true });
await mkdir(work, { recursive: true });
const server = spawn(
  "npm",
  ["run", "dev", "--", "--port", String(port), "--mode", "e2e"],
  { cwd: frontend, detached: true, stdio: ["ignore", "pipe", "pipe"] },
);
let log = "";
for (const stream of [server.stdout, server.stderr])
  stream.on("data", (chunk) => {
    log = (log + chunk).slice(-8000);
  });
let browser;
try {
  for (let i = 0; ; i++) {
    if (server.exitCode !== null) throw new Error(`Preview exited: ${log}`);
    try {
      if ((await fetch(origin)).ok) break;
    } catch {}
    if (i >= 100) throw new Error(`Preview timeout: ${log}`);
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  browser = await chromium.launch({ executablePath: chrome, headless: true });
  for (const language of ["ja", "en"]) {
    const t = copy[language];
    const folder = path.join(work, language);
    await mkdir(folder, { recursive: true });
    const context = await browser.newContext({
      viewport: { width: 1280, height: 882 },
      deviceScaleFactor: 1,
      reducedMotion: "reduce",
    });
    const blocked = [];
    await context.route("**/*", (route) => {
      const url = route.request().url();
      if (url.startsWith(origin + "/") || url.startsWith("data:"))
        return route.continue();
      blocked.push(url);
      return route.abort();
    });
    const page = await context.newPage();
    await page.setContent(`<!doctype html><html lang="${language}"><head><meta charset="utf-8"><style>
      *{box-sizing:border-box}body{margin:0;background:#f4f7fb;font-family:Arial,'Hiragino Kaku Gothic ProN',Meiryo,sans-serif}
      header{height:82px;background:#14283c;color:#fff;display:flex;align-items:center;gap:18px;padding:12px 26px}
      header img{width:46px;height:46px;border-radius:10px}#caption{font-size:25px;font-weight:700;line-height:1.3}#badge{font-size:12px;color:#b7d5d0;margin-top:5px;letter-spacing:.03em}
      #step{margin-left:auto;white-space:nowrap;color:#bce7dd;font-size:18px;font-weight:bold}
      iframe{border:0;width:1280px;height:800px;display:block}#cursor{position:fixed;width:18px;height:18px;border:3px solid #123c4e;background:#64ead2;border-radius:50%;z-index:99999;box-shadow:0 0 0 5px #64ead244;pointer-events:none;left:1120px;top:800px}
      #ending{display:none;height:800px;padding:100px 130px;background:linear-gradient(140deg,#edf9f5,#f4f7fb)}#ending h1{font-size:40px;color:#162d42}#ending p{font-size:24px;color:#355269;line-height:1.6}pre{background:#14283c;color:#d3f9ee;padding:32px;border-radius:18px;font-size:25px;line-height:1.8;white-space:pre-wrap}#ending small{font-size:17px;color:#355269}
    </style></head><body><header><img src="${origin}/icon.svg" alt="MonaTrack"><div><div id="caption"></div><div id="badge">${t.badge}</div></div><div id="step"></div></header><iframe src="${origin}/" title="MonaTrack"></iframe><div id="cursor"></div><section id="ending"><h1>MonaTrack</h1><p>${t.footer}</p><pre>monatrack check --system \\\n  --config config.yaml \\\n  --notify --json</pre><small>${t.example} · SPDX 2.3 JSON · Go · Apache-2.0</small></section></body></html>`);
    const frame = await (
      await page.locator("iframe").elementHandle()
    ).contentFrame();
    await expect(
      frame.getByRole("button", { name: "設定", exact: true }),
    ).toBeVisible();
    if (language === "en") {
      await frame.getByRole("button", { name: "設定", exact: true }).click();
      await frame.getByLabel("表示言語").click();
      await frame.getByRole("option", { name: "English", exact: true }).click();
      await frame
        .getByRole("button", { name: "設定を保存", exact: true })
        .click();
      await expect(
        frame.getByRole("heading", { name: "Settings", exact: true }),
      ).toBeVisible();
      await frame
        .getByRole("button", { name: "Dashboard", exact: true })
        .click();
    }
    const frames = [];
    let index = 0;
    let cursor = { x: 1120, y: 800 };
    const capture = async (duration) => {
      const file = path.join(folder, `${String(index++).padStart(3, "0")}.png`);
      await page.screenshot({ path: file, animations: "disabled" });
      frames.push({ file, duration });
    };
    const caption = async (step) =>
      page.evaluate(
        ({ step, title }) => {
          document.querySelector("#caption").textContent = title;
          document.querySelector("#step").textContent = `${step + 1} / 6`;
        },
        { step, title: t.captions[step] },
      );
    const click = async (locator) => {
      await locator.scrollIntoViewIfNeeded();
      const b = await locator.boundingBox();
      assert.ok(b);
      const target = { x: b.x + b.width / 2, y: b.y + b.height / 2 };
      const old = cursor;
      for (let i = 1; i <= 3; i++) {
        cursor = {
          x: old.x + ((target.x - old.x) * i) / 3,
          y: old.y + ((target.y - old.y) * i) / 3,
        };
        await page.evaluate((p) => {
          const c = document.querySelector("#cursor");
          c.style.left = `${p.x - 9}px`;
          c.style.top = `${p.y - 9}px`;
        }, cursor);
        await capture(0.125);
      }
      await locator.click();
    };
    await caption(0);
    await capture(1.7);
    await caption(1);
    await click(frame.getByRole("button", { name: t.scan, exact: true }));
    await click(frame.getByRole("button", { name: t.choose, exact: true }));
    await capture(1.1);
    await click(frame.getByRole("button", { name: t.startScan, exact: true }));
    await expect(
      frame.getByText("package-lock.json", { exact: true }),
    ).toBeVisible();
    await capture(1.8);
    await caption(2);
    await click(frame.getByRole("button", { name: t.diagnose, exact: true }));
    await click(frame.getByRole("button", { name: t.startCheck, exact: true }));
    await capture(0.8);
    await click(frame.getByRole("button", { name: t.agree, exact: true }));
    await expect(
      frame.getByText("example-package", { exact: true }),
    ).toBeVisible();
    await capture(2.1);
    await caption(3);
    await click(frame.getByRole("button", { name: t.details, exact: true }));
    await expect(
      frame.getByRole("dialog").locator(".cvss-critical").first(),
    ).toContainText("9.8");
    await capture(2.8);
    await click(frame.getByRole("button", { name: t.close, exact: true }));
    await caption(4);
    await click(frame.getByRole("button", { name: t.settings, exact: true }));
    const slack = frame.getByRole("group", { name: t.slack, exact: true });
    await click(slack.getByRole("button", { name: t.high, exact: true }));
    await slack.scrollIntoViewIfNeeded();
    await capture(1.7);
    const email = frame.getByRole("group", { name: t.email, exact: true });
    await click(email.getByRole("button", { name: t.medium, exact: true }));
    await email.scrollIntoViewIfNeeded();
    await capture(1.8);
    assert.equal(await slack.getByRole("checkbox").nth(1).isChecked(), true);
    assert.equal(await slack.getByRole("checkbox").nth(2).isChecked(), false);
    assert.equal(await email.getByRole("checkbox").nth(2).isChecked(), true);
    await caption(5);
    await page.evaluate(() => {
      document.querySelector("iframe").style.display = "none";
      document.querySelector("#ending").style.display = "block";
      document.querySelector("#cursor").style.display = "none";
    });
    await capture(2.7);
    assert.deepEqual(blocked, [], "Demo must not contact external services");
    const list = path.join(folder, "frames.txt");
    await writeFile(
      list,
      frames
        .map(
          (f) =>
            `file '${f.file.replaceAll("'", "'\\''")}'\nduration ${f.duration}\n`,
        )
        .join("") + `file '${frames.at(-1).file}'\n`,
    );
    const destination = path.join(output, `monatrack-demo-${language}.gif`);
    const encoded = spawnSync(
      ffmpeg,
      [
        "-hide_banner",
        "-loglevel",
        "error",
        "-y",
        "-f",
        "concat",
        "-safe",
        "0",
        "-i",
        list,
        "-vf",
        "fps=8,scale=1024:-1:flags=lanczos,split[a][b];[a]palettegen=max_colors=192:stats_mode=diff[p];[b][p]paletteuse=dither=sierra2_4a:diff_mode=rectangle",
        "-loop",
        "0",
        "-final_delay",
        "5",
        destination,
      ],
      { encoding: "utf8" },
    );
    if (encoded.status !== 0)
      throw new Error(encoded.stderr || "GIF encoding failed");
    const metadata = {
      language,
      seconds: frames.reduce((n, f) => n + f.duration, 0),
      sourceFrames: frames.length,
      bytes: (await stat(destination)).size,
    };
    await writeFile(
      path.join(folder, "metadata.json"),
      JSON.stringify(metadata, null, 2),
    );
    console.log(JSON.stringify(metadata));
    await context.close();
  }
} finally {
  if (browser) await browser.close();
  try {
    process.kill(-server.pid, "SIGTERM");
  } catch {}
}
