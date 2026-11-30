# MonaTrack

**日本語** | [English](README.en.md)

Windows PCやLinuxサーバーのソフトウェア構成を収集し、SBOMと既知のOSS脆弱性を管理する、無料・オープンソースのアプリです。GUIとCLIで同じGo製の診断エンジンを利用します。専用サーバーや有料アカウントは不要です。

[ダウンロード](https://github.com/eijiikemura/MonaTrack/releases) · [ホームページ・マニュアル](https://eijiikemura.github.io/MonaTrack/ja/) · [お問い合わせ](https://eijiikemura.github.io/MonaTrack/ja/start/contact/)

> **v0.5.3の変更**：CVSSスコア表示、メール・Slackの重大度フィルター（9.0以上／7.0以上／4.0以上、既定0.1以上）、GUI定期監視の廃止に対応しました。定期実行はCLIをcron・タスクスケジューラ等から実行してください。

## 動作イメージ

![MonaTrack：フォルダ収集、脆弱性診断、CVSS詳細、通知する重大度の選択](assets/readme/monatrack-demo-ja.gif)

約23秒のループ。開発版の実UIをサンプルデータで操作したデモです。実際の端末の診断結果ではなく、OSV.devへの問い合わせやメール・Slack送信も行っていません。

## できること

- **構成を収集**：指定フォルダ、Windowsの登録済みアプリ、Linuxのパッケージ管理情報を収集します。
- **SBOMを管理**：SPDX 2.3 JSONの生成・インポート・エクスポート。資産ごとに複数のSBOMと世代を管理します。
- **脆弱性を診断**：OSV.devと照合し、新規・既知・解消済み・未照合を区別。CVSSの基本スコア・評価元・元ベクターを確認できます。
- **対応の判断を残す**：未対応・対応中・保留・リスク受容を記録。保留・受容には理由を必須とし、要対応表示と脆弱性通知から除外します。検出記録は保持します。
- **必要な検出を通知**：SMTPメール・Slackを個別に設定し、重大度で絞り込めます。Windows GUIではデスクトップ通知も利用できます。
- **CLIで定期診断**：cron / systemd timer / Windowsタスクスケジューラから実行できます。GUIの定期監視機能はありません。

## 対応環境・配布物

| 環境 | 配布物・主な要件 |
| --- | --- |
| Windows 11 x64 | GUI＋CLI。ユーザー単位のインストーラー `*-setup.exe` とポータブル版 `*-portable.zip`。GUIはWebView2が必要です。 |
| Linux x64 / arm64 | CLI単独版とGUI同梱版。GUIはGTK4 / WebKitGTK 6.0が必要です。 |
| macOS Apple Silicon arm64 | macOS 13以降。GUI＋CLI。Intel / Universal版は配布しません。システム全体の収集は非対応です。 |

[GitHub Releases](https://github.com/eijiikemura/MonaTrack/releases)からOS・CPUに合う配布物を選びます。Windowsポータブル版は展開後に `MonaTrack-GUI.exe`、CLIは `monatrack.exe` を起動します。macOSは `MonaTrack.app`、Linux CLIは `monatrack` です。

配布物のSHA256SUMSと[GitHub Artifact Attestations](packaging/README.md)による検証に対応します。現状、WindowsのAuthenticode署名・Appleの公証は未対応です。Windows/Linux実機の受入状況はリリースごとに確認してください。

[インストール手順](https://eijiikemura.github.io/MonaTrack/ja/start/install/) · [Windows](https://eijiikemura.github.io/MonaTrack/ja/platforms/windows/) · [Linux](https://eijiikemura.github.io/MonaTrack/ja/platforms/linux/) · [macOS](https://eijiikemura.github.io/MonaTrack/ja/platforms/macos/)

## 最初の診断

GUIでは「フォルダスキャン」で対象を選び、収集結果を確認して「このスキャンを診断」へ進みます。Windows/Linuxでは「このPCのインストール済みソフトを収集」も使えます。外部で作成したSBOMはインポートして診断できます。

CLIは1回の処理が完了すると終了します。以下はPATHに配置したCLIの例です。Windowsでは `monatrack.exe`、カレントフォルダから実行する場合は `./monatrack` 等に読み替えます。

```sh
monatrack version
monatrack doctor --json
# フォルダを収集し、SBOMを新規保存
monatrack scan --target ./project --output app.spdx.json
# 既存のSBOMを診断
monatrack check --sbom app.spdx.json
# Windows/Linuxのシステム構成を毎回取り直して診断
monatrack check --system --config config.yaml --notify --json
```

`scan`はオフライン処理です。`check`は照合に必要なパッケージ識別子をOSV.devへ送信します。スキャン対象のファイルは実行せず、依存関係をインストールしません。出力SBOMは既存ファイルを上書きしません。

フォルダ収集はGoの `go.mod`、npmのlockfile、Pythonのrequirementsを対象とします。`--exclude <対象フォルダからの相対ディレクトリ>`を繰り返して除外を追加できます。[収集範囲・上限・部分失敗の扱い](https://eijiikemura.github.io/MonaTrack/ja/features/folder-scan/)も確認してください。

### 複数の資産・SBOM

```sh
monatrack assets add --name "Web Server A" --type linux-server --config config.yaml
monatrack sbom import --asset <asset-id> --name OS --collection os --file server.spdx.json --config config.yaml
monatrack check --asset <asset-id> --config config.yaml --notify
monatrack check --all --config config.yaml --notify
monatrack history list --config config.yaml --json
```

同じ資産カタログを使う各コマンドでは、同じ `--config` / `data_dir` を指定してください。GUI設定JSONとCLI設定は別形式です。SBOMの生成日時と診断日時は別に管理し、診断だけで構成情報が更新されたとは扱いません。[資産管理ガイド](https://eijiikemura.github.io/MonaTrack/ja/features/assets/)

## CVSSスコアと通知

| 基本スコア | カテゴリ | 表示色 | メール・Slackの既定 |
| --- | --- | --- | --- |
| 9.0〜10.0 | 緊急 / Critical | 赤 | ON |
| 7.0〜8.9 | 重要 / High | オレンジ | ON |
| 4.0〜6.9 | 警告 / Medium | 黄 | ON |
| 0.1〜3.9 | 注意 / Low | 青 | ON |
| 0.0 | なし / None | グレー | OFF |
| 未提供・不正・未対応 | CVSS情報なし | グレー・別表示 | OFF |

SMTPメール・Slackごとに、**9.0以上／7.0以上／4.0以上／0.1以上（既定）**を一括選択でき、カテゴリを個別にON/OFFにすることもできます。CVSS情報なしは0.0と区別します。0.0も安全の保証ではありません。

CLI設定例：Slackは7.0以上、メールは4.0以上を通知します。宛先・有効化・秘密情報の参照先は[完全な設定例](examples/config.yaml)に従って別途設定します。

```yaml
notifications:
  slack:
    severity:
      levels: [critical, high]
      include_unknown: false
  email:
    severity:
      levels: [critical, high, medium]
      include_unknown: false
```

- 通知方式は既定OFF。通知なしでも収集・診断できます。通知条件は新規検出ON、診断失敗ON、診断成功OFFです。
- 既知の検出を毎回通知せず、初回はフィルターに合う検出を新規としてまとめて通知します。保留・リスク受容は除外します。
- フィルターを緩めても過去の既知の検出を一括再通知しません。診断成功・失敗・テスト通知とWindowsデスクトップ通知は重大度フィルターの対象外です。
- SMTPはSTARTTLS/TLSと証明書検証が必須。認証none/plain/login、複数宛先に対応します。GUIの秘密情報はOS資格情報ストア、CLIは環境変数または権限制限した秘密ファイルから取得します。
- 通知失敗と診断失敗を区別し、チャネルごとの送信履歴を保存します。

[通知設定の詳細](https://eijiikemura.github.io/MonaTrack/ja/features/notifications/) · [保留・リスク受容](https://eijiikemura.github.io/MonaTrack/ja/features/triage/)

## 定期実行はCLIで

GUIの定期監視・起動時やスリープ復帰時の自動診断は廃止しました。旧設定がONでも実行しません。手動診断・通知設定・保存済みSBOM・履歴は引き継ぎます。

Linuxのcron例：毎日3時に再収集・診断し、設定した通知先へ通知します。

```cron
0 3 * * * /opt/monatrack/monatrack check --system --config /home/operator/.config/monatrack/config.yaml --timeout 10m --notify --json > /home/operator/monatrack-result.json 2> /home/operator/monatrack-errors.log
```

WindowsタスクスケジューラではCLIの絶対パスを「プログラム」に、以下を「引数」に指定します。

```text
check --system --config "C:\MonaTrack\config.yaml" --timeout 10m --notify --json
```

実行ユーザーが非対話で設定・秘密情報を読めるようにし、多重実行を避けます。GUIを開く必要はありません。タスクの自動登録は行いません。保存済みSBOMだけを再診断する場合は `--system` を `--sbom <file>` または `--all` に置き換えます。

[Linux cron / systemd timer](https://eijiikemura.github.io/MonaTrack/ja/workflows/server/) · [Windowsタスクの設定例](https://eijiikemura.github.io/MonaTrack/ja/platforms/windows/)

### CLIの終了コード

| 基本コード | `check`の結果 |
| --- | --- |
| 0 | 全件照合・要対応の検出なし |
| 1 | 要対応の脆弱性あり |
| 2 | 実行・診断失敗 |
| 3 | 未照合・空・部分結果あり（要対応の検出なし） |

通知失敗・送信結果不明は4を加算して4〜7で表します。`scan`は0=選択範囲完了、2=失敗、3=部分取得です。診断結果はstdout、警告・通知成否はstderrに出力します。

## 取得範囲と制約

Windowsの収集は実験的で、登録情報だけでは全アプリや埋込OSSを識別できません。Linuxはdpkg/APK/RPMの管理情報を読み取り、Debian/Ubuntu/Alpineは元パッケージ情報等に基づき照合します。RPMのOSV照合、識別できないWindowsアプリ、Ubuntu Pro/FIPS等は未照合です。必要に応じてフォルダやベンダー提供SBOMを追加してください。

全ディスク走査・SSH/WinRMによる遠隔収集・クラウドへの自動アップロードは行いません。現行SBOM形式はSPDX 2.3 JSONで、CycloneDX入出力は未対応です。未照合・部分取得を「安全」と扱わず、検出ゼロも安全を保証しません。

## 開発

CLI/CoreはGo **1.27.1以降**。GUIは独立したGo moduleのWails v3＋React/TypeScript/MUI/Viteです。Linux CLIにWails/WebView依存を持ち込みません。

```sh
go test ./...
go build -o bin/monatrack ./cmd/monatrack
./bin/monatrack check --sbom sample.spdx.json
```

`go run`の終了コードをCLI自体の終了コード判定に使わないでください。通常テストではOSV・SMTP・Slackをモック化し、実通知を送りません。

[GUIの開発・ビルド](gui/README.md) · [Webサイトの開発](website/README.md) · [配布・証明の手順](packaging/README.md) · [デモGIFの再生成](assets/readme/README.md)

## ライセンス・サポート

[Apache License 2.0](LICENSE) · Copyright 2026 eiji ikemura。
[Core依存ライセンス](THIRD_PARTY_NOTICES.md) · [GUI依存ライセンス](gui/THIRD_PARTY_NOTICES.md)。GUIの「ヘルプ」にバージョン・ライセンス・オンラインマニュアルを掲載しています。

バグは[Issues](https://github.com/eijiikemura/MonaTrack/issues)、質問・要望は[Discussions](https://github.com/eijiikemura/MonaTrack/discussions)、セキュリティ問題は[非公開報告](https://github.com/eijiikemura/MonaTrack/security)、その他の非公開相談は[X DM](https://x.com/eijiikemura)をご利用ください。[お問い合わせ方針](https://eijiikemura.github.io/MonaTrack/ja/start/contact/)
