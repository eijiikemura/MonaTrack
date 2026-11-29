---
title: "Linuxで使う"
description: "Linux x64・arm64ではWails/WebViewに依存しない独立したGo CLIを使います。OS管理情報を現在のユーザー権限で読み取り、必要なパッケージ管理ツールを勝手に導入しません。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Linux x64・arm64ではWails/WebViewに依存しない独立したGo CLIを使います。OS管理情報を現在のユーザー権限で読み取り、必要なパッケージ管理ツールを勝手に導入しません。

## CPUに合うものを選ぶ

```sh
uname -m
# x86_64: monatrack-linux-amd64 / aarch64: monatrack-linux-arm64
./monatrack-linux-arm64 version
./monatrack-linux-arm64 doctor --json
```

チェックサム確認後、実行権限を付けます。`Exec format error`はCPUの不一致、`Permission denied`は実行権限や`noexec`マウントなども確認します。いずれも無差別な権限昇格で解決する前提にしないでください。

## 配布元ごとの動作

| 系統 | ローカル入力 | 制約 |
| --- | --- | --- |
| Debian/Ubuntu | `var/lib/dpkg/status`とOS情報 | sourceパッケージと確認済みの配布版が必要。 |
| Alpine | `lib/apk/db/installed`とOS情報 | originとAlpine版で照合。 |
| RPM | `/usr/bin/rpm`または`/bin/rpm`を固定引数でquery | rpm不在・失敗は取得漏れ。アドバイザリ照合は未対応。 |

```sh
monatrack scan --system --output system.spdx.json --json
monatrack check --system --config config.yaml --timeout 10m --json
monatrack scan --target /srv/app --output app.spdx.json --exclude cache
```

管理外アプリ・ソース・埋込依存は、フォルダスキャンや外部SBOMで補います。非対応の管理方式を完全取得の成功扱いにはしません。コンテナ内ではコンテナ自身の構成であり、ホスト全体とは限りません。

## 画面なしで使う

[cron/systemd](../../workflows/server/)では実行ファイル・設定に絶対パスを使い、書き込める保存先を選びます。JSON・標準エラー・終了コードを分けて確認します。秘密値を非対話で参照できれば、Slack/SMTPはデスクトップセッションなしでも利用できます。

Linux GUIは実験的purego版で、クロスビルド成功をデスクトップでの受入確認とはしません。ネイティブWebKit/GTK等が必要な場合があります。無人運用はCLIを使用し、Windowsデスクトップ通知をLinux CLIの機能として扱わないでください。
