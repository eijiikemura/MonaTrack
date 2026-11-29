---
title: "IT資産とSBOMの世代管理"
description: "資産はPC・サーバー・アプリなどをまとめる単位です。1資産に複数の収集対象を持ち、対象ごとにSBOMの世代を保持します。資産登録はローカルでの管理であり、エージェント配布や遠隔収集ではありません。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

資産はPC・サーバー・アプリなどをまとめる単位です。1資産に複数の収集対象を持ち、対象ごとにSBOMの世代を保持します。資産登録はローカルでの管理であり、エージェント配布や遠隔収集ではありません。

## 資産を追加して構成を登録する

```sh
monatrack assets add --name "Production API" --type linux-server --config config.yaml
monatrack assets list --config config.yaml
monatrack sbom import --asset <asset-id> --collection api-deps \
  --name "API dependency inventory" --file api.spdx.json --config config.yaml
monatrack check --asset <asset-id> --config config.yaml --json
```

種別は`local-pc`、`windows-server`、`linux-server`、`application`、`other`です。組み込みのローカル資産IDは`local`で、削除できません。スクリプトでは表示名ではなく、結果に返る不変IDを使用します。

GUIでは「管理対象」で資産を追加・選択し、収集対象名を指定してSBOMを取り込みます。世代を確認し、選択資産・有効な全資産の診断を同意後に実行します。

## 収集対象を一定にする

収集対象は「OS管理パッケージ」「あるアプリの依存」など、繰り返し取得できる範囲を示します。同じ収集対象へ登録した新世代を有効にし、旧世代も残します。別の範囲には別のcollectionを使います。旧世代を個別診断しても、現行世代の比較基準は更新しません。

## 鮮度と診断日時は別

生成日時はSBOMに記録された値を使い、登録日時とは区別します。生成日時がない場合は不明のままです。鮮度の既定期限は30日です。毎日の照合が成功しても、古い構成が更新されたことにはなりません。

```sh
monatrack assets settings --stale-days 14 --config config.yaml
monatrack check --all --config config.yaml --json
```

一括診断は1件が失敗しても残りを試し、個別結果を保存します。全体の終了コードと各結果を確認し、一部失敗を完全な成功と扱わないでください。

## 共有と削除

GUI/CLIが同じデータを使うには、同じ`data_dir`と互換性のある版が必要です。カタログ変更と診断は実行ロックで保護します。資産を削除しても過去の診断結果や保存原本をすべて消去するわけではありません。管理上の整理前にデータをバックアップしてください。
