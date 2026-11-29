---
title: "CLIコマンドと終了コード"
description: "CLIは1回の操作を実行して終了します。例の`monatrack`は環境に合う実行ファイルへ置き換え、山括弧は先行コマンドの結果に返るIDへ置き換えます。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

CLIは1回の操作を実行して終了します。例の`monatrack`は環境に合う実行ファイルへ置き換え、山括弧は先行コマンドの結果に返るIDへ置き換えます。

## 収集・診断

```sh
monatrack version
monatrack doctor --json
monatrack scan --target /srv/app --output app.spdx.json --exclude cache
monatrack scan --system --register --config config.yaml --json
monatrack check --sbom app.spdx.json --config config.yaml --json
monatrack check --system --config config.yaml --timeout 10m --notify --json
monatrack check --asset <asset-id> --config config.yaml --json
monatrack check --sbom-id <sbom-id> --config config.yaml --json
monatrack check --all --config config.yaml --json
```

`scan`は`--target`・`--system`から1つを選び、`--output`か`--register`を指定します。フォルダ用は繰り返し可能な`--exclude`、`--extractors`、`--max-file-size`、`--max-inodes`です。システム専用の`--max-packages`は既定4000、1〜4999です。scanの`--config`・`--asset`には`--register`が必要です。`--timeout`は正数、出力先は新規ファイルです。

`check`の対象指定も排他的です。通知は`--notify`で任意に実行します。`--config`は保存先・通知設定を選ぶCLI形式で、GUI設定JSONとは異なります。

## カタログ・履歴・対応判断

```sh
monatrack assets list --config config.yaml
monatrack assets add --name "API" --type linux-server --config config.yaml
monatrack assets edit --id <asset-id> --disabled --config config.yaml
monatrack assets settings --stale-days 30 --config config.yaml
monatrack sbom import --asset <asset-id> --collection api --file app.spdx.json --config config.yaml
monatrack sbom list --asset <asset-id> --config config.yaml
monatrack sbom show --id <sbom-id> --config config.yaml
monatrack sbom export --id <sbom-id> --output copy.spdx.json --config config.yaml
monatrack history list --config config.yaml --json
monatrack history show --id <diagnosis-id> --config config.yaml
monatrack findings list --asset local --config config.yaml
monatrack findings history --asset local --config config.yaml
```

`findings set`は[対応判断の手順](../../features/triage/)を参照してください。`assets delete --id`は資産の紐づけ削除で、過去ファイルすべての消去ではありません。ローカル資産は削除できません。

## 終了コード

| 基本コード | scan | check |
| --- | --- | --- |
| 0 | 選択範囲の収集・保存が完了 | 要対応なし・未照合なし |
| 1 | 未使用 | 要対応の既知脆弱性あり。未照合を含む場合もある |
| 2 | 入力・収集・保存・中断の失敗 | 入力・API・実行・中断の失敗 |
| 3 | 部分取得 | 要対応なしだが未照合・部分取得・空対象 |

通知の問題はビット4を加算します。4・5・6・7は基本0・1・2・3に通知問題がある結果です。ログ出力やパイプで元のコードを失わないようにします。終了0も安全の保証ではなく、保留は要対応件数から除外します。

## 出力とヘルプ

`scan/check --json`は`schemaVersion: 1`、`command`、`exitCode`とcoverage/record/resultを出力します。内部の診断データは既存モデルを使います。エラー・通知成否は標準エラーです。開始前・入力の失敗でJSONが生成されない場合もあるため、終了コードも確認します。カタログはもともと構造化出力、`history show`は常にJSONです。

`monatrack scan --help`、`monatrack check --help`や各サブコマンドの`--help`で、利用中の版の引数を確認します。処理中のCtrl+Cはキャンセルを要求します。
