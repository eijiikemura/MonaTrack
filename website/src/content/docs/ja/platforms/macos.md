---
title: "macOS Apple Silicon（arm64）"
description: "macOS 13以降のApple Silicon（arm64）向けにGUIとCLIを配布します。Intel版とOS全体の構成収集は対象外です。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

macOS 13以降のApple Silicon（arm64）向けにGUIとCLIを配布します。Intel / Universal版はありません。フォルダスキャン・SBOM取り込み・診断・資産管理を利用できます。OS全体の構成収集は対象外です。

## CLIをビルドして試す

必要なGo環境を用意したソースのルートで実行します。

```sh
go test ./...
go build -o bin/monatrack ./cmd/monatrack
./bin/monatrack version
./bin/monatrack doctor --json
./bin/monatrack scan --target ./testdata/scan-project --output app.spdx.json
./bin/monatrack check --sbom app.spdx.json --timeout 2m
```

出力には未使用のパスを指定します。`scan --system`は`system_scan_unsupported`になり、ホームディレクトリの走査などへ黙って置き換えません。

## GUIを確認する

リリースのarm64アーカイブに含まれる`MonaTrack.app`、またはリポジトリの手順で独立した`gui/` moduleをビルドして使います。開発フォルダの過去のappには最新の画面変更が入っていない場合があります。OS収集ボタンは無効ですが、フォルダ・SBOM取り込み・診断・資産・ヘルプの確認は可能です。

開発用のad-hoc署名は正式な公証ではありません。ローカルビルドがあることだけで組織のソフトウェア制御を回避せず、実際の確認状況とOS要件をビルド記録・リリースノートで確認してください。

## テスト用プロファイルを分ける

```sh
/path/to/MonaTrack.app/Contents/MacOS/monatrack-gui --config /tmp/monatrack-evaluation.json
```

指定した設定の隣に独立した`.data`を作ります。診断履歴・通知の秘密値を通常利用と分け、モック試験で実通知を有効にしないでください。

## この環境では確認できない項目

クロスビルドだけではWindowsのregistry ACL、WebView2、Credential Manager、タスクスケジューラ、デスクトップ通知を確認できません。Linuxのパッケージ管理方式も実Linuxや範囲を明確にしたコンテナで確認します。これらの受入項目は別に記録してください。
