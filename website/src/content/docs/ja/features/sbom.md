---
title: "SBOMのインポート・エクスポート"
description: "現在の入出力形式はSPDX 2.3 JSONです。CycloneDXは将来の拡張であり、現時点の対応済み形式ではありません。SBOMは取得時点の構成を記録するもので、それだけで安全性を証明しません。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

現在の入出力形式はSPDX 2.3 JSONです。CycloneDXは将来の拡張であり、現時点の対応済み形式ではありません。SBOMは取得時点の構成を記録するもので、それだけで安全性を証明しません。

## 単独ファイルを使う

```sh
monatrack scan --target /srv/app --output app.spdx.json
monatrack check --sbom app.spdx.json --config config.yaml
```

入力は通常ファイルに限定します。デバイス・FIFO・ディレクトリ・symlinkは受け付けません。16MiB・5000パッケージのほか、JSONの深さやメモリ増幅にも上限があります。大きすぎる場合は、項目を黙って削るのではなく、意味のある収集対象ごとに分割してください。

## 資産へ登録する

```sh
monatrack sbom import --asset local --collection app \
  --name "Application dependencies" --file app.spdx.json --config config.yaml
monatrack sbom list --asset local --config config.yaml
monatrack sbom show --id <sbom-id> --config config.yaml
monatrack sbom export --id <sbom-id> --output exported.spdx.json --config config.yaml
```

山括弧内は結果から取得したIDへ置き換えます。同じ範囲の構成を継続して管理するため、collectionキーを一定にします。同じ資産・collectionへの取り込みは新世代を作り、旧データを保持します。無関係なアプリを同じcollectionへまとめないでください。

## GUIで操作する

「管理対象」で登録先の資産を選び、収集対象名とSBOMを指定します。生成日時・登録日時・世代の状態を確認し、エクスポートでコピーを保存します。ローカルスキャンの結果からも「SBOMを保存」や診断を実行できます。

## 共有前に内容を確認する

SPDXにはパッケージ名・版・ローカル収集パスなどが含まれます。共有前に内容を確認してください。設定のパスワードやWebhookの秘密値を混入させないでください。OSV.devに送るのは照合対象の識別子であり、SBOM全体ではありません。

purl・版がない項目、未対応の属性や矛盾する識別子は未照合です。生成元が正しいSPDXを出力していても、すべての項目をOSVで照合できるとは限りません。
