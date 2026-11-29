---
title: "最初の脆弱性診断"
description: "自分の環境を収集する前に、サンプルSBOMで結果の分類を確認します。この手順ではOSV.devへ通信します。サンプルの検出は、あなたのPCに存在する脆弱性を示すものではありません。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

自分の環境を収集する前に、サンプルSBOMで結果の分類を確認します。この手順ではOSV.devへ通信します。サンプルの検出は、あなたのPCに存在する脆弱性を示すものではありません。

## CLIで診断する

[sample.spdx.json](../../../sample.spdx.json)を取得し、同じフォルダでターミナルを開きます。例ではCLIのコマンド名を`monatrack`として記載します。

```sh
monatrack version
monatrack check --sbom sample.spdx.json --timeout 2m
monatrack check --sbom sample.spdx.json --json --timeout 2m
```

PowerShellで現在のフォルダの実行ファイルを使う場合は`./monatrack-windows-amd64.exe`などで起動します。Linuxでは`./monatrack-linux-amd64`、またはPATH上へ配置した任意のコマンド名を使います。

## 結果を見る

- `CHECKED`：照会可能な識別子で問い合わせた項目です。件数だけでなく検出内容を確認します。
- `UNMATCHED`：確実な照合ができなかった項目です。安全と確認できたわけではありません。
- 要対応の検出：未対応・対応中の項目です。保留・リスク受容分は別に扱います。
- 終了コードが0以外でも、検出あり・範囲が部分的という結果の場合があります。必ずしも実行失敗ではありません。

実行直後の終了コードを確認します。POSIXシェルでは`$?`、PowerShellでは`$LASTEXITCODE`です。自動処理へ組み込む前に[終了コード](../../reference/cli/)を確認してください。

## GUIで試す

1. GUIを起動して「脆弱性診断」を開きます。
2. 診断対象にファイルのインポートを選び、サンプルSPDX JSONを指定します。
3. ネットワーク同意の内容を確認し、照合対象の識別子をOSV.devへ送信してよければ開始します。
4. パッケージの詳細を開き、脆弱性ID・参照先を確認します。
5. 「診断履歴」で実行結果を確認します。バージョンとライセンスは「ヘルプ」で確認できます。

次に自分の[フォルダ](../../features/folder-scan/)や[OS管理情報](../../features/system-scan/)を収集します。検出内容だけでなく、取得できなかった範囲も記録してください。

## 継続して履歴を残す

[config.example.yaml](../../../config.example.yaml)の`data_dir`を利用者が管理できる保存先へ変更して実行します。

```sh
monatrack check --sbom sample.spdx.json --config config.yaml --json
monatrack history list --config config.yaml --json
```

同じ設定を使うと、繰り返した診断を同じローカルカタログに保存できます。通知の設定は必須ではありません。通知先を確認・設定した後に`--notify`を付けてください。
