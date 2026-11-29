---
title: "脆弱性診断と結果の読み方"
description: "診断は、対応するエコシステム・パッケージ名・確定した版でOSV.devへ照会します。攻撃コードの実行、ポートスキャン、実環境での到達可能性の確認を行うものではありません。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

診断は、対応するエコシステム・パッケージ名・確定した版でOSV.devへ照会します。攻撃コードの実行、ポートスキャン、実環境での到達可能性の確認を行うものではありません。

## 診断対象を1つ選ぶ

```sh
monatrack check --sbom app.spdx.json --config config.yaml --json
monatrack check --asset <asset-id> --config config.yaml --json
monatrack check --sbom-id <sbom-id> --config config.yaml --json
monatrack check --all --config config.yaml --json
```

対象指定は排他的です。再収集してから診断する`--system`も選べます。資産単位・全資産の診断は保存済みSBOMを使い、そのコンピューターを遠隔収集するわけではありません。

## 確認する順序

1. 実行完了・失敗・中断・部分取得の状態を確認します。
2. 未照合の項目と、元の収集範囲を確認します。
3. 要対応の検出、脆弱性ID、参照先を確認します。
4. 前回の同じ範囲との差分を確認し、保留項目と理由も確認します。

検出と未照合が混在する場合もあります。終了1は要対応の検出を意味し、未照合を含む場合があります。要対応なしでも照合・取得が不完全なら終了3です。通知失敗は別のビットで示します。[CLIリファレンス](../../reference/cli/)を参照してください。

## 照合できる範囲

入力purlの言語エコシステムはnpm・PyPI・Go・Maven・NuGet・crates.io・RubyGemsなどに対応し、識別子や属性を確認して照合します。OSパッケージは配布版とsource情報も必要です。Debian/Ubuntuではbinaryとsourceの版が異なることがあり、照合用のsource版とインストール済みの版を結果データへ保持します。Alpineはoriginを使用します。RPMやWindowsの未対応識別子は未照合です。

SCALIBRの集約用`main`には照合purlがなく、実パッケージの照会が完了しても部分結果になる場合があります。

## 失敗時の扱い

タイムアウト・回数を制限した再試行・ページネーションに対応します。通信失敗を検出ゼロとは扱いません。失敗履歴とエラーコードを残し、原因を修正して再実行します。完了して要対応の検出がなくても、保留項目を除いた照合範囲内で見つからなかったという意味です。
