# MonaTrack

Windows PC / LinuxサーバーのSBOM・OSS脆弱性管理を目指す無料OSSです。Apache License 2.0。
現在はフォルダスキャン→SPDX 2.3 JSON生成→OSV.dev診断に対応しています。
Windows・macOS・Linux GUI（Wails v3 + React + MUI）に対応しました。GUI起動中の定期診断、Slack/SMTPメール/Windowsデスクトップ通知、診断履歴を実装しています。Windows/Linuxのインストール済みソフト収集に対応しました（Windowsは実験的）。

GUIはWindows `gui/bin/monatrack-gui.exe`、macOSの今回のビルド `gui/bin/MonaTrack.app`、Linux `gui/bin/monatrack-gui-linux-{amd64,arm64}`です。操作・通知設定・ビルド手順は[GUI README](gui/README.md)、検証結果と制約は[対応環境と制約](https://eijiikemura.github.io/MonaTrack/ja/start/install/)を参照してください。Windows実機の受入確認は未完了です。

## Windows / Linux のPC全体収集

Windowsは登録済みアプリ、Linuxはdpkg/APK/RPMのパッケージ管理情報を読み取ります。管理者権限・常駐サービスは不要です。全ディスクのファイル走査ではないため、ポータブルアプリや埋込ライブラリ等は別途 `scan --target` で収集してください。

```sh
monatrack doctor --json
monatrack scan --system --output system.spdx.json
monatrack scan --system --register --config /etc/monatrack/config.yaml --json
monatrack check --system --config /etc/monatrack/config.yaml --notify --json
monatrack history list --config /etc/monatrack/config.yaml --json
monatrack history show --id <診断ID> --config /etc/monatrack/config.yaml
```

`scan`はオフライン。`check`は照合可能な名前・版をOSV.devへ送信します。`check --system`は毎回再収集し、ローカル資産へ新世代を保存して診断後に終了します。`--max-packages 4000`が既定（1〜4999）。出力ファイルは上書きしません。

Debian/Ubuntu/Alpineの元パッケージ情報を使って照合します。RPMとWindowsの未対応識別子、Ubuntu Pro/FIPS等は未照合のまま保持します。0件の検出を安全とは扱いません。GUIのフォルダスキャン画面にもPC収集ボタンがあります。GUIタイマーは保存済みSBOMを診断するため、構成変更後は再収集してください。Linuxの定期収集はcron/systemd timerから `check --system` を使えます。

終了コードはscan: 0=取得範囲完了、3=部分取得、2=失敗。check: 0=照合範囲で要対応なし、1=要対応脆弱性あり、2=失敗、3=未照合/部分取得あり。通知失敗時は4を加算します。保留・リスク受容は従来どおり要対応・通知から除外します。

[システム収集の手順](https://eijiikemura.github.io/MonaTrack/ja/features/system-scan/) / [OS別の制約](https://eijiikemura.github.io/MonaTrack/ja/platforms/windows/)

## 複数IT資産の管理

「管理対象」画面から外部サーバー・アプリケーションを追加し、1資産に複数のSBOMを登録できます。同じ収集対象キーへの登録は世代を切り替え、旧SBOMも表示・保存できます。生成日時不明・30日超過（設定変更可）を区別し、日次診断でSBOM自体が最新になるとは扱いません。SSH/WinRMやリモートスキャンは行いません。

```sh
./bin/monatrack assets list
./bin/monatrack assets add --name "Web Server A" --type linux-server
# 出力された資産IDを指定（OSとアプリには別のcollectionを使用）
./bin/monatrack sbom import --asset <asset-id> --name OS --collection os --file server.spdx.json
./bin/monatrack sbom list --asset <asset-id>
./bin/monatrack check --asset <asset-id>
./bin/monatrack check --all
./bin/monatrack check --all --config ./examples/config.yaml --notify
```

各操作に `--config <CLI設定>` を指定できます。同じカタログを使うには同じdata_dirを指定してください。GUI設定JSONとCLI設定は別形式です。初回はローカル資産を一度だけ作成し、旧履歴・比較基準・通知履歴を保持してSBOMを関連付けます。移行前バックアップはデータディレクトリの `assets-migration-backup/` です。既存の履歴・設定ファイルを削除しません。

ダッシュボードは重複除外した脆弱性ID数と影響資産・パッケージ・版の検出件数を別表示します。全件診断は有効な資産の有効SBOMを対象にし、照会をバッチ内で共有します。通知には資産名と影響資産数を含め、送信履歴は資産・収集対象ごとに保持します。

設計・CLI操作・移行・制限は [資産管理ガイド](https://eijiikemura.github.io/MonaTrack/ja/features/assets/)、検証結果は [資産の運用ガイド](https://eijiikemura.github.io/MonaTrack/ja/workflows/team/) を参照してください。現在のSBOM対応はSPDX 2.3 JSONです。

## 脆弱性の対応ステータス

診断の「詳細」または管理対象の最新結果で「対応ステータスを変更」を選択し、未対応・対応中・保留・リスク受容を設定できます。保留・リスク受容には判断理由を入力します。以後は通常の要対応判定・件数・脆弱性通知から除外し、「保留・リスク受容も表示」で確認・解除できます。変更履歴を保存し、検出記録は削除しません。

資産・パッケージ・バージョン・脆弱性IDの組に適用します。同じライブラリの別の脆弱性を検出するためOSVへのパッケージ照合は継続します。詳細とCLI例は [対応ステータスの手順](https://eijiikemura.github.io/MonaTrack/ja/features/triage/)、テストと変更ファイルは [保留の運用ガイド](https://eijiikemura.github.io/MonaTrack/ja/workflows/controlled-risk/) を参照してください。

## 必要環境と実行

Go **1.27.1以降**（SCALIBR v0.5.4の要件）。macOSでもCore/CLIを開発できます。
専用サーバーやクラウドアカウントは不要です。初回の依存取得にはネット接続が必要です。
scanはローカル処理のみ、checkはOSV.devにHTTPSで問い合わせます。

```sh
go test ./...
go build -o bin/monatrack ./cmd/monatrack
./bin/monatrack version
./bin/monatrack scan --target ./testdata/scan-project --output ./sbom.spdx.json
./bin/monatrack check --sbom ./sbom.spdx.json
```

Windows PowerShellでは`go build -o bin/monatrack.exe ./cmd/monatrack`でビルドし、
`./bin/monatrack.exe scan --target C:\Projects\example --output sbom.spdx.json`等で実行します。
`go run ./cmd/monatrack ...`も使えますが、終了コード判定はビルドした実行ファイルで行ってください。

## フォルダスキャン

```sh
./bin/monatrack scan --target ./project --output ./new.spdx.json --timeout 5m
./bin/monatrack scan --target ./project --output ./go-only.spdx.json --extractors go/gomod
./bin/monatrack scan --target ./project --output ./filtered.spdx.json --exclude local/publication --exclude monabase-video
./bin/monatrack scan --target ./project --output ./limited.spdx.json --max-file-size 16777216 --max-inodes 100000
```

- 対象フォルダと出力先は明示指定が必須。出力先の親フォルダは事前に作成してください。
- OSV-SCALIBR **v0.5.4**のGoライブラリで再帰走査します。外部コマンド、依存のインストール、外部通信は行いません。
- Extractorは`go/gomod`、`javascript/packagelockjson`、`python/requirements`。`--extractors`でカンマ区切り選択可能。
- Goの宣言依存、npmのlockfile（npm-shrinkwrap.jsonも対象）、Pythonのrequirements系txtが対象です。実際のインストール状況や全依存解決を保証しません。
- `.git`と`node_modules`ディレクトリ、symlink、非通常ファイルは除外します。gitignoreによる追加除外はしません。
- `--exclude <directory>`を繰り返して追加の除外を指定できます。パスは**カレントフォルダではなく`--target`からの相対パス**です。指定フォルダとその配下だけを除外します。`archive`はルートのarchiveを指し、archive-oldやnested/archiveには一致しません。
- 除外指定には存在する通常ディレクトリを使います。絶対パス、対象外への`../`、対象ルート自身、symlink、globはエラーです。Windowsの`\`区切りも使用できます。空白・カンマを含む名前は引用符で囲んでください。カンマでは複数フォルダに分割しません。
- 除外はPythonの`-r`等の参照読込みにも適用します。必要な参照先が除外されている場合は読まず、部分取得の理由として記録します。
- Pythonの`-r`参照は対象フォルダ内に制限。参照先にもサイズ・回数・キャンセルを適用します。範囲指定や版未指定は確定版として出力せず、部分取得扱いです。
- 既定上限は選択ファイル16 MiB・訪問100,000エントリ・ファイルopen100,000回・5分。上限値は正数で指定してください。
- 構文エラー・対象ファイルの読み込み失敗・サイズ超過等は取得できたSBOMを出力して終了3。走査全体のエラー、権限不足、訪問上限、キャンセルは終了2で新規SBOMを出力しません。
- 取得日時UTC、対象の絶対パス、OS、SCALIBR/Extractor版、除外方針、上限、失敗対象をSPDXの`comment`にJSON（`monatrack_scan`）として保持します。`complete`は選択した範囲の処理完了を意味します。
- CLIに入力ファイル・Extractor別の件数、重複除外件数、警告数、状態を表示します。0件の入力や失敗・サイズ超過で読めなかった入力も集計対象です。
- `packages`は入力ごとの取得数の合計、`unique_packages`は全入力を通じた同一purlの重複を除いた件数です。例えば本体とwebsiteで同じパッケージを使う場合は合計と重複除外件数が異なります。purlの版・属性が異なる項目は別扱いです。
- 同じ集計をSPDX commentの`targets`・`unique_packages`へ、追加除外パスを`excluded_directories`へ保存します（`schema_version: 2`）。集約用mainやprovenance用の追加ノードは取得件数に含めません。
- 出力は既存ファイルを上書きしません。同一フォルダ内のtempへのwrite/fsync/close後、hard linkで完成ファイルを公開します。hard link非対応ファイルシステムでは失敗します。Unix権限は0600、Windows ACLは実機確認が必要です。

スキャン対象のファイルは実行しません。SCALIBRが解釈しない行・機能もあり、全ソフトウェアの完全収集は保証しません。
WindowsとmacOSのSCALIBR対応は実験的です。SBOMには対象のパス・パッケージ名が含まれるため、共有前に内容を確認してください。

## 脆弱性診断

```sh
./bin/monatrack check --sbom sample.spdx.json --timeout 2m
```

- SPDX 2.3 JSONを公式SPDXライブラリで読み込みます（上限16 MiB、完全なschema検証器ではありません）。
- purlからnpm、PyPI、Go、Maven、NuGet、crates.io、RubyGemsを識別し、ecosystem/name/versionのみをOSV.devへ送信します。
- SBOM全体・ローカルのパスは送信しません。明示指定したファイルのみが対象です。
- purl/版なし、矛盾、未対応ecosystem/属性等は理由付きUNMATCHED。SCALIBRのnpm `source=PUBLIC_REGISTRY`だけを許可し、非公開/ローカルソースを公開パッケージとして扱いません。
- SCALIBRのSPDX converterが追加する集約用`main`はpurlがないためUNMATCHEDになります。脆弱性ゼロでもその場合は終了3です。
- ページネーション、重複排除、タイムアウト、最大3回の通信リトライ、Ctrl+Cキャンセルに対応。
- stdoutは診断結果、stderrはエラー/scan警告。外部文字列は引用・escapeして端末制御文字を抑止します。

| 終了コード | scan | check |
| --- | --- | --- |
| 0 | 選択したスキャン範囲の処理完了・出力成功 | 全入力パッケージを照合し、要対応の既知脆弱性なし（保留・受容は別表示） |
| 1 | 使用しない | 要対応の既知脆弱性を検出（未照合を含む場合あり） |
| 2 | 入力・走査・保存・キャンセル等の実行失敗 | 入力・通信・キャンセル等の実行失敗 |
| 3 | 部分取得、SBOMに理由を記録 | 検出なしだが未照合あり（空のSBOMも含む） |

検出ゼロは安全の保証ではありません。OSVの収録範囲とSBOMの正確性に依存します。
`sample.spdx.json`は意図的に古い公開lodashと架空の未識別パッケージを含みます。
CLIの`--config`／`--notify`に対応しました。設定付き診断では履歴を保存し、新規検出・診断失敗・任意の診断成功を通知できます。`check --json`で機械処理向けの診断結果も出力できます。

SMTPはSTARTTLS/TLS必須、認証none/plain/login、複数宛先、日本語/英語メールに対応します。
設定例は[examples/config.yaml](examples/config.yaml)、操作と終了コードは[通知設定の手順](https://eijiikemura.github.io/MonaTrack/ja/features/notifications/)、検証結果は[通知の設定と制約](https://eijiikemura.github.io/MonaTrack/ja/features/notifications/)を参照してください。

```sh
./bin/monatrack check --sbom /srv/sbom/app.spdx.json --config /etc/monatrack/config.yaml --notify
```

通知失敗（送信結果不明を含む）は基本終了コードに4を加算します。4=未検出+通知失敗、5=検出+通知失敗、6=診断失敗+通知失敗、7=部分結果+通知失敗です。診断内容はstdout、通知ごとの成否はstderrへ出力します。SMTPパスワードとSlack Webhookは環境変数または権限制限した秘密ファイルから取得します。

## 構成と設計

- `cmd/monatrack`: CLI起動・signal管理
- `internal/cli`: 引数・表示・終了コード
- `internal/scanner`: SCALIBRのフォルダ走査・範囲記録
- `internal/storage`: ファイルロック・新規公開・アトミック置換
- `internal/config`: CLIの厳格なYAML/JSON設定と秘密参照
- `internal/history`, `internal/notification`: 永続的な差分/通知履歴と共通Notifier
- `internal/sbom`: SPDX読み込み・purl正規化
- `internal/osv`, `internal/vulnerability`: モック可能なAPIクライアント・診断
- [オンラインマニュアル](https://eijiikemura.github.io/MonaTrack/ja/start/overview/)、[対応範囲と制約](https://eijiikemura.github.io/MonaTrack/ja/reference/privacy/)、[フォルダスキャンの制約](https://eijiikemura.github.io/MonaTrack/ja/features/folder-scan/)

CLIの依存にはWails/WebViewを含めません。GUIは`gui/`の独立moduleで、`internal/desktop`を経由して同じCoreを使います。
GUI対象をWindows 11 x64・macOS arm64・Linux x64/arm64へ拡張しました。Linux GUIのクロスビルド版は実験的puregoバックエンドです。CLIはWindows/Linux向けで、Wails依存を持ち込みません。
依存一覧とライセンス本文は[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)を参照してください。

GUIの依存・同梱ライセンスは[GUI third-party notices](gui/THIRD_PARTY_NOTICES.md)にまとめています。

## ヘルプ・ライセンス

GUIの左サイドバー「ヘルプ」で使い方、アプリのバージョン、`Copyright 2026 eiji ikemura`、Apache License 2.0の全文と依存ソフトのライセンスを確認できます。アプリ情報とライセンスは配布物に同梱し、表示時の外部通信は不要です。MonaTrackのライセンスは[LICENSE](LICENSE)です。独自ソースにCopyright/SPDXヘッダーを付け、第三者コードのライセンス表記は保持します。

## LP・オンラインマニュアル

`website/`にAstro＋Starlightの日英サイトを追加しました。トップはLP、詳細は機能・利用シーン・OS別など5カテゴリ、各言語24ガイドです。右上で言語を切り替え、検索・目次も使えます。

```sh
cd website
npm ci
npm run dev
```

ローカルの日本語トップは `http://localhost:4321/MonaTrack/ja/`、英語は `/MonaTrack/`。リリース公開時のGitHub Pages反映を `.github/workflows/website.yml` に用意しています。公開先は `https://eijiikemura.github.io/MonaTrack/ja/` です。 初回Pages設定、GITHUB_TOKENからのリリースとの連携、検証・編集手順は [website/README.md](website/README.md) を参照してください。


## リリース配布

Windows x64はユーザー単位の`*-setup.exe`と`*-portable.zip`を用意し、GUI・CLI・ライセンスを同梱します。macOSはApple Silicon（arm64）/ macOS 13以降のみで、Intel/Universal版は配布しません。Linux x64/arm64にはCLI単独版とGUI同梱版を用意します。

タグのpushでネイティブビルド・テスト・Artifact Attestations・SHA256SUMSの生成と検証を実行し、成功後にGitHub ReleasesとPagesを公開します。配布・検証手順は[packaging/README.md](packaging/README.md)を参照してください。
