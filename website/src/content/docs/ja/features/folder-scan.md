---
title: "フォルダスキャン"
description: "調査するプロジェクトやアプリのフォルダを明示して実行します。固定版のGoogle OSV-SCALIBRを使い、対象プログラムの実行や依存ライブラリのインストールは行いません。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

調査するプロジェクトやアプリのフォルダを明示して実行します。固定版のGoogle OSV-SCALIBRを使い、対象プログラムの実行や依存ライブラリのインストールは行いません。

## 読み取れるファイル

現在のフォルダ用Extractorは`go/gomod`、`javascript/packagelockjson`、`python/requirements`です。Go module、npm package-lock、版が固定されたPython requirementsが対象です。別のExtractor名を指定するとエラーになります。外部SBOMで照合できるエコシステムを、すべてローカル収集できるわけではありません。

```sh
monatrack scan --target /srv/app --output app.spdx.json \
  --exclude archive --exclude "build cache" --timeout 5m
monatrack check --sbom app.spdx.json --config config.yaml --json
```

GUIでは「フォルダスキャン」でフォルダを選択し、除外フォルダを1行ずつ入力して開始します。取得範囲を確認してから診断してください。収集から診断まで行う操作でも、ネットワークへの同意が先に必要です。

## 除外と上限

除外は対象からの相対ディレクトリ名です。globではありません。`archive`はその配下を除外しますが、`archive-old`には一致しません。CLIでは`--exclude`を繰り返します。カンマで分割せず、名前に空白があれば引用符で囲みます。絶対パス、対象外への移動、対象ルート自身、symlinkの指定はエラーです。

既定でsymlink・`.git`・`node_modules`を除外します。Pythonの`-r`参照も対象フォルダ内・除外範囲内の制約を守ります。範囲指定からインストール済みの版を推測することはありません。

既定は選択ファイル16MiB、訪問100,000エントリ、5分です。必要な範囲を検討したうえで、正の`--max-file-size`、`--max-inodes`、`--timeout`を指定できます。これらはフォルダ用で、`--system`とは併用できません。

## 完了と部分取得

completeは選択したExtractor・除外内での完了です。構文エラーやサイズ超過では部分取得のSBOMを生成して終了3になる場合があります。走査全体の失敗・キャンセルは終了2で、新規SBOMを公開しません。既存ファイルは上書きしません。

結果には入力別件数と重複除外後の識別子数を表示します。同じ依存を複数manifestで見つけた場合、合計件数とunique件数は異なります。エクスポート時も取得メタデータを残してください。
