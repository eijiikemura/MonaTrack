---
title: "Slack・SMTP・デスクトップ通知"
description: "通知は任意です。通知先が未設定でも診断・SBOM生成を利用できます。各方式を個別に有効化し、送信失敗と診断失敗を区別します。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

通知は任意です。通知先が未設定でも診断・SBOM生成を利用できます。各方式を個別に有効化し、送信失敗と診断失敗を区別します。

## 条件と初回の扱い

既定は新規検出・診断失敗がON、診断成功がOFFです。初回の正常診断で見つかった項目は新規として扱います。既知の検出を毎回通知せず、保留・リスク受容も脆弱性通知から除外します。複数の検出はまとめて送信できます。

## CLIで設定する

[完全な設定例](../../../config.example.yaml)をもとに、宛先と秘密情報の参照先を設定して実行します。

```sh
monatrack check --system --config config.yaml --notify --timeout 10m --json
```

`--notify`なしではCLIは通知しません。定期実行ユーザーが対話なしで資格情報を読める必要があります。環境変数・権限制限した秘密ファイルを使い、コミットする設定へパスワードやWebhook URLを貼り付けないでください。

```yaml
schema_version: 1
language: ja
data_dir: ./monatrack-data
notifications:
  conditions: { new: true, failure: true, success: false }
  email:
    enabled: true
    smtp:
      host: smtp.example.com
      port: 587
      encryption: starttls
      auth: plain
      username: monatrack@example.com
      from: monatrack@example.com
      from_name: MonaTrack
      to: [security@example.com]
    password:
      env: MONATRACK_SMTP_PASSWORD
```

## SMTP・Slack

SMTPはSTARTTLSまたはTLS、証明書検証、`none`・`plain`・`login`認証に対応します。保護されていない通信へ認証情報を送らず、認証なしのリレーでもTLSが必要です。OAuth 2.0や証明書検証無効化は未対応です。宛先アドレスを確認し、複数宛先も指定できます。

SlackはIncoming Webhookを使います。完全な設定例で`notifications.slack.enabled`とWebhookの環境変数・ファイル参照を設定します。通知先へ対象や検出情報を送るため、宛先・ワークスペース・チャンネルの管理者も確認してください。

## GUI設定と送信結果

「設定」で方式・条件・SMTP項目を設定して保存します。パスワードやWebhookは専用の保存操作を使い、保存済みの秘密値をフロントエンドへ平文で読み戻しません。保存後、明示的なテスト通知で確認します。Windowsデスクトップ通知はWindows GUI向けで、OS側の許可も必要です。

通知履歴を方式ごとに確認してください。診断成功・通知失敗は別の結果です。明確な失敗は再試行対象になりますが、送信結果不明は無条件に再送しません。ネットワーク障害時の厳密な一度だけの配送は保証しません。
