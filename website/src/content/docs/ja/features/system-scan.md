---
title: "PC・サーバーの構成収集"
description: "OSの登録情報やパッケージ管理情報を読み取ります。全ディスクを再帰走査する機能ではなく、埋込ライブラリ・ポータブルアプリを含む全ソフトウェアの収集は保証しません。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

OSの登録情報やパッケージ管理情報を読み取ります。全ディスクを再帰走査する機能ではなく、埋込ライブラリ・ポータブルアプリを含む全ソフトウェアの収集は保証しません。

## 通信せず収集する

```sh
monatrack doctor --json
monatrack scan --system --output system.spdx.json --json
```

`doctor`はOS・CPU・収集機能の情報を表示し、外部サービスへ問い合わせません。`scan`は新規SPDXファイルを作成し、既存の出力先は上書きしません。JSONやSBOM内の取得メタデータで`coverage.status`、`targets`、`issues`、制約、日時を確認します。

## 保存・診断まで行う

```sh
# ローカル資産へ世代を登録。出力ファイルは省略可能
monatrack scan --system --register --config config.yaml --json
# 再収集→世代保存→OSV.dev照合を1回で実行
monatrack check --system --config config.yaml --timeout 10m --json
```

`--system`とフォルダ指定・別の診断対象指定は併用できません。既定は4000パッケージ、`--max-packages`は1〜4999です。上限で省略が生じた場合は部分取得であり、省略したパッケージの脆弱性を解消扱いにしません。

## OSごとの範囲

| OS | 収集する情報 | 照合上の制約 |
| --- | --- | --- |
| Windows | HKLMの64/32bit、読めるロード済みHKUのUninstall登録 | 実験的。登録名だけではOSSのエコシステムを確定できない項目があります。 |
| Debian / Ubuntu | dpkg status、OS版、元パッケージ情報 | source名・版と配布版が必要。標準Ubuntu LTS名に対応し、Pro/FIPSや未確認リリース等は未照合。 |
| Alpine | APK DBとorigin | originと配布版が必要です。 |
| RPM系 | 固定引数で読み取り専用のrpm query | 収集に対応。配布元のアドバイザリ照合は未実装です。 |
| macOS | 対象外 | フォルダスキャン・SBOM取り込みを使用します。 |

## GUIで実行する

「フォルダスキャン」から「このPCのインストール済みソフトを収集」を選びます。取得漏れを確認し、必要なら保存して、診断の同意後に照合します。非対応OSではボタンが無効になります。GUIでは手動で収集・診断します。導入・更新の後は再収集し、定期的な再収集・診断にはCLIの `check --system` を使用します。
