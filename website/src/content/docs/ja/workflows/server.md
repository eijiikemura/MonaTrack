---
title: "サーバーを定期診断する"
description: "Linux CLIは1回実行して終了します。cron・systemd timerと組み合わせ、最新の構成を取得・診断・必要に応じて通知できます。スケジューラーへの自動登録は行いません。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

Linux CLIは1回実行して終了します。cron・systemd timerと組み合わせ、最新の構成を取得・診断・必要に応じて通知できます。スケジューラーへの自動登録は行いません。

## 実行ユーザーと保存先を用意する

CPUに合うCLIを`/opt/monatrack/monatrack`などの固定パスへ配置します。実行ユーザーが所有する設定に、書き込み可能な絶対パスの`data_dir`を指定します。SMTP・Webhookの秘密値は設定へ直書きせず、非対話で参照できるようにします。最初に同じユーザーで実行確認してください。

```sh
/opt/monatrack/monatrack check --system \
  --config /home/operator/.config/monatrack/config.yaml \
  --timeout 10m --notify --json
```

このコマンドは毎回システム構成を取り直します。アプリのmanifestも調べる場合は、対象フォルダを別の収集対象としてスキャンします。OS管理パッケージだけでは、すべてのアプリ依存を取得できません。

## cronの例

```text
0 3 * * * /opt/monatrack/monatrack check --system --config /home/operator/.config/monatrack/config.yaml --timeout 10m --notify --json > /home/operator/monatrack-result.json 2> /home/operator/monatrack-errors.log
```

例の出力・ログは毎回置換します。保管・ローテーションは別途設定してください。絶対パスを使い、スケジューラーの環境変数を確認します。対話シェルのプロファイルに秘密値があるだけでは、cronから参照できるとは限りません。

## systemd oneshotの例

```ini
[Unit]
Description=MonaTrack inventory diagnosis

[Service]
Type=oneshot
User=operator
ExecStart=/opt/monatrack/monatrack check --system --config /home/operator/.config/monatrack/config.yaml --timeout 10m --notify --json
SuccessExitStatus=1 3
```

対応するtimerに運用上必要な`OnCalendar`、必要なら`Persistent=true`を指定します。この例は終了1・3を実行失敗と分けますが、結果確認は必要です。通知失敗ビット4を含むコードは成功扱いにしません。システム全体のunit配置は管理者の運用判断です。実行環境が整えばユーザー単位のtimerも選べます。

## 運用上の確認

スケジューラーが動いたことだけでなく、JSON・終了コード・通知履歴を確認します。RPMの未対応照合や未照合パッケージは正常に安全確認できた結果ではありません。重複実行を避けてください。共有ロックにより、競合した呼び出しが並行動作せず失敗する場合があります。
