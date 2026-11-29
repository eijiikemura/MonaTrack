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

## GUI以外で定期実行する

必要な場合だけタスクスケジューラへ登録します。実行ファイルはフルパス、引数は引数欄へ指定し、通常の実行ユーザーを選びます。そのユーザーの保存先・秘密情報を非対話で参照できるか確認し、同じ条件で試してください。自動登録やWindowsサービスの導入は行いません。

GUIの定期診断はGUIを開いておく必要があり、最小化中は継続します。構成が変わったら再収集します。デスクトップ通知はGUI設定とOSの通知許可で設定します。CLIの通知はSlack/SMTPで、デスクトップ通知ではありません。

既定データ先は`%LOCALAPPDATA%\MonaTrack`です。企業CA・プロキシ・ACL・WebView2版・スリープ復帰も運用環境で確認してください。
