---
title: "設定とデータ保存"
description: "GUI設定とCLI設定は異なる形式です。`data_dir`を共通にすると履歴・資産を共有できますが、GUI設定JSONをそのままCLI設定として指定できるわけではありません。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

GUI設定とCLI設定は異なる形式です。`data_dir`を共通にすると履歴・資産を共有できますが、GUI設定JSONをそのままCLI設定として指定できるわけではありません。

## GUI設定

言語・テーマ・既定の対象と除外・タイムアウト・走査上限を設定し、保存して次の操作から適用します。タイムアウトは1〜3600秒、履歴保持は1〜200件です。GUIの定期診断設定はありません。定期実行はCLIをcron・タスクスケジューラへ登録してください。Slack・SMTP・デスクトップ通知は専用項目で設定します。

右の「ネットワークと保存」は通信・保存の説明です。ライセンスは「ヘルプ」で確認します。実行中の進捗や中断操作は右上の準備完了表示ではなく、本文の実行パネルに表示します。

## CLI設定

```yaml
schema_version: 1
language: ja
data_dir: ./monatrack-data
history_limit: 100
```

`--config /absolute/path/config.yaml`で指定します。相対保存先・秘密ファイル参照は設定ファイルのあるフォルダから解決します。不明な項目や不正な値はエラーになります。通知を追加する場合は[完全な設定例](../../../config.example.yaml)も確認してください。

## 既定のデータ保存先

| OS | 診断・カタログの保存先 |
| --- | --- |
| Windows | `%LOCALAPPDATA%\MonaTrack` |
| Linux | 絶対パスの`$XDG_DATA_HOME/monatrack`、未指定時は`~/.local/share/monatrack` |
| macOS | ユーザーのApplication Support / MonaTrack |

GUI設定はOS標準のユーザー設定先を使います。GUIを`--config <settings.json>`で起動した別プロファイルでは、データを`<settings.json>.data`へ保存します。共有する場合だけCLIの`data_dir`を同じ場所へ向けてください。

## バックアップと移行

設定、`assets.json`、保存SBOM、結果、`history.json`、`triage.json`をまとめて保護します。OS資格情報ストアはファイルバックアップとは別であり、秘密情報をSBOMへ書き出さないでください。整合したバックアップには、書き込み処理を終了してからコピーします。資産管理への初回移行でも既存履歴を削除せずバックアップします。

アトミック置換・ファイルロックで中断や同時更新の影響を抑えます。破損・ロック取得不能が出た場合は、履歴を消して無理に再実行せず、エラーとバックアップを確認してください。
