---
title: "Windowsで使う"
description: "初期のWindows対象はWindows 11 x64で、GUIと独立したCLIを提供します。SCALIBRのWindows収集は実験的であり、実機の受入状況はリリースごとに確認してください。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

初期のWindows対象はWindows 11 x64で、GUIと独立したCLIを提供します。SCALIBRのWindows収集は実験的であり、実機の受入状況はリリースごとに確認してください。

## GUIを起動する

通常ユーザーでWindows GUIを起動します。WailsはWebView2を利用するため、ランタイム不足は収集前に解消します。「フォルダスキャン」で対象フォルダかインストール済みソフトの収集を選び、取得漏れを確認してから同意して診断します。

システム収集はHKLMの64/32bit Uninstallと、読み取れるロード済みHKUが対象です。未ロードhive、Store/MSIX、Windows Update、ポータブルソフト、埋込OSSの全件を網羅しません。アクセス拒否や版情報のない項目も取得漏れとして扱います。

## PowerShellで実行する

```powershell
.\monatrack-windows-amd64.exe doctor --json
.\monatrack-windows-amd64.exe scan --system --output system.spdx.json --json
.\monatrack-windows-amd64.exe check --system --config C:\MonaTrack\config.yaml --timeout 10m --json
$LASTEXITCODE
```

パスに空白があれば引用符で囲み、必要に応じてフルパスを使用します。CLIはGUIを開きません。除外にはWindows区切りも利用できますが、対象外参照などの検証は同じです。

## CLIをタスクスケジューラで定期実行する

必要な場合だけタスクスケジューラへ登録します。実行ファイルはフルパス、引数は引数欄へ指定し、通常の実行ユーザーを選びます。そのユーザーの保存先・秘密情報を非対話で参照できるか確認し、同じ条件で試してください。自動登録やWindowsサービスの導入は行いません。

GUIの定期診断は廃止しました。定期実行はタスクスケジューラからCLIを起動します。構成が変わったら再収集します。デスクトップ通知はGUI設定とOSの通知許可で設定します。CLIの通知はSlack/SMTPで、デスクトップ通知ではありません。

既定データ先は`%LOCALAPPDATA%\MonaTrack`です。企業CA・プロキシ・ACL・WebView2版・スリープ復帰も運用環境で確認してください。

### タスクのアクション例

- プログラム: `C:\Tools\MonaTrack\monatrack.exe`（実際のCLI配置先へ変更）
- 引数: `check --system --config "C:\MonaTrack\config.yaml" --timeout 10m --notify --json`
- 開始: `C:\MonaTrack`

トリガーは日次など運用に合わせて選び、多重起動は避けてください。通知秘密は実行ユーザーが非対話で読める環境変数または秘密ファイルを使用します。保存済みSBOMの診断は `--system` を `--sbom "C:\MonaTrack\app.spdx.json"` に置き換えます。終了コード1は要対応脆弱性あり、3は未照合等あり、2は実行失敗、通知失敗時は4を加算します。結果・ログの保存は必要に応じて運用側で設定します。
