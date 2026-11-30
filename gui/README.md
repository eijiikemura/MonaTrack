# MonaTrack GUI (Phase 4)

Windows・macOS・Linux向けのWails v3.1.0 + React 19.3.1 + MUI 9.6.0 GUIです。
CLIとは独立したGo moduleで、`replace monatrack => ..`でCoreを共有します。

## 起動と必要環境

| OS | 出力 | 必要な環境・検証状況 |
| --- | --- | --- |
| Windows 11 x64 | `bin/monatrack-gui.exe` | WebView2 Runtime。クロスビルド済み、実機受入は未完了 |
| macOS arm64 | `bin/monatrack-gui.app` | macOS 13以降。アドホック署名、開発機で起動・終了確認済み |
| Linux x64 / arm64 | `bin/monatrack-gui-linux-amd64`, `bin/monatrack-gui-linux-arm64` | GTK4・WebKitGTK 6.0・デスクトップセッション。arm64のUbuntu 24.04で起動確認、x64はビルド確認 |

Linuxの用意済みバイナリはWailsの**実験的puregoバックエンド**を使用しています。
通常のLinuxリリースビルドはLinux上のCGOバックエンドを推奨します。
ヘッドレスサーバーではCLIを使用してください。macOS x64はソースからビルドできますが今回は未検証です。

Ubuntu 24.04でpurego版を実行する場合:

```sh
sudo apt-get install libgtk-4-1 libwebkitgtk-6.0-4 fonts-noto-cjk
# キーリング・通知が未導入の最小環境では対応するデスクトップサービスも必要
./bin/monatrack-gui-linux-arm64
```

アプリ自体のスキャン・診断・起動に管理者権限は不要です。
macOSはFinderから`.app`を開けます。署名証明書・公証・配布用インストーラーは後続です。
デスクトップ通知はWindows GUIのみです。Mac/Linux GUIではSlackとSMTPメール通知を利用できます。

## スキャン・診断・履歴

1. 「フォルダスキャン」で対象と相対パスの除外フォルダを選択して実行します。
2. 入力ファイル別集計・部分取得の警告を確認し、「SBOMを保存」でSPDX 2.3 JSONを保存できます。既存ファイルは上書きしません。
3. 「脆弱性診断」で直前のスキャンまたは外部SBOMを選び、外部照合への同意後にOSV.devへ問い合わせます。
4. 「診断履歴」の日時から差分・通知結果を確認し、当時のSBOMを保存できます。再起動後も直近の診断結果を復元します。

未照合のパッケージを安全とは判定しません。ゼロ件も安全の保証ではありません。
差分は同じ対象・除外・取得上限の成功結果と比較します。aliasesを考慮して新規/既知を判定し、
パッケージが消えた場合や未照合・部分取得は「未確認」です。
「解消済み」は今回照合したパッケージにその検出がない意味です。
失敗・キャンセルは成功時の比較基準を更新しません。

## 通知とCLIの定期実行

GUIには定期診断のタイマーや起動・復帰時の自動診断はありません。手動で対象を確認し、通信に同意して診断を開始します。スリープ時は実行中の処理をキャンセルし、復帰後は自動再開しません。

定期診断はWindowsタスクスケジューラ、Linux cron/systemd timerなどからCLIを実行してください。システム構成を毎回取り直す場合は `monatrack check --system --config <CLI設定> --notify --json`、保存SBOMを診断する場合は `check --sbom <SBOM> --config <CLI設定> --notify` を使用します。GUI設定JSONとCLI設定は別形式です。旧GUIの定期実行設定は読み飛ばし、保存時に除去します。既存の通知設定・履歴は保持します。

SMTPとSlackはそれぞれ5カテゴリとCVSS情報なしを選択できます。既定は0.1以上。「緊急のみ（9.0以上）」「7.0以上（重要 / High）」「4.0以上（警告 / Medium）」のプリセットは、それぞれ上位カテゴリも含めます。

Slack通知はWebhookを保存し、Slack通知を有効にして設定を保存します。
**保存・登録状態確認でSlackへ送信しません**。有効化後の診断で未通知の検出があると送信します。
URLはWindows Credential Manager / macOS Keychain / Linux Secret Serviceに保存し、JSONやSBOMへ含めません。
Linuxのキーリングがない、またはロックされている場合はエラーを表示し、平文保存に切り替えません。
Windowsデスクトップ通知は設定チェック時にOSの許可を確認します。

Slack/デスクトップ通知内容は検出件数と最大20件の脆弱性IDです。SMTPメールには対象・パッケージ名/版・取得済み重大度とOSV URLも含めます。
送信済みの検出を再送せず、明確な拒否・設定不備は次回診断で再試行できます。
Slackの通信断・タイムアウトなど受付が不明な場合や、送信途中の異常終了は重複防止のため自動再送しません。
履歴の「送信受付済み」はAPI/OSに受け付けられた意味で、利用者の閲覧を保証しません。
通知失敗でも診断成功と結果保存は維持します。

## 保存先

| OS | 設定 | 履歴・SBOM |
| --- | --- | --- |
| Windows | `%APPDATA%/MonaTrack/settings.json` | `%LOCALAPPDATA%/MonaTrack/` |
| macOS | `~/Library/Application Support/MonaTrack/settings.json` | 同じディレクトリ |
| Linux | `$XDG_CONFIG_HOME/monatrack/settings.json`（既定 `~/.config` 配下） | `$XDG_DATA_HOME/monatrack/`（既定 `~/.local/share` 配下） |

`--config <settings.json>`指定時のデータは`<settings.json>.data/`へ分離します。
Webhookの資格情報も設定プロファイル別です。
`history.json`、`history.lock`、`sboms/<SHA256>.spdx.json`を保存します。
履歴の既定保持数100、設定範囲1〜200。比較基準・通知重複判定は履歴行の保持数とは別に保持します。
スナップショットは履歴または比較基準から参照される間保持します。
異なる比較範囲は最大256、履歴JSONは64MiBまでです。上限時は上書きを強行せずエラーにします。
保守時はGUIを閉じ、データディレクトリをバックアップしてください。

書き込みはOSファイルロックで直列化し、一時ファイル・fsync・アトミック置換で保存します。
履歴破損時は上書きせず診断を停止します。復旧後は履歴画面で再読込するかアプリを再起動してください。
旧設定の通知・保存設定は引き継ぎます。廃止したGUI定期診断の設定は適用しません。

## 開発・ビルド

Go 1.27.1以降、Node.js 22.12以降。確認環境: Go 1.27.4 / Node 26.13.1 / npm 11.20.0。
macOSにはXcode Command Line Tools、WindowsにはWebView2、Linux CGOビルドにはCツールチェーンとGTK/WebKitの開発パッケージが必要です。

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
# gui/内
go mod tidy
cd frontend
npm ci
cd ..
wails3 generate bindings -ts -i
wails3 doctor
wails3 dev

wails3 build GOOS=windows GOARCH=amd64
wails3 package GOOS=darwin GOARCH=arm64
# Linux上でネイティブCGOビルド
wails3 build GOOS=linux GOARCH=amd64
# 実験的purego版はMacからもクロスビルド可能
wails3 build GOOS=linux GOARCH=amd64 -tags purego
wails3 build GOOS=linux GOARCH=arm64 -tags purego
```

公式Taskfile/build構成を維持しています。Wailsラッパーのアーキテクチャ指定は`GOARCH`です。
LinuxのWails既定出力名は`bin/monatrack-gui`なので、各アーキテクチャのビルド後に別名で保管してください。
JS/CSS/アイコン/翻訳/ライセンス本文をGo embedで同梱し、CDNは使いません。
root Core変更時は再ビルド/再起動し、公開メソッド・型の変更時はbindingsを再生成します。

## テスト・ライセンス

rootで`go test ./...`または`go test -race ./...`。gui内の`go test ./...`でWails側をコンパイル確認します。
frontendで`npm test`、`npm run build`、`npm run test:e2e`を実行します。
Macの既存Chromeを使う場合は`MONATRACK_CHROME_PATH='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' npm run test:e2e`。
UI E2Eはモック専用モードで、画面にその旨を明示します。productionにモック結果を同梱しません。
Slackモックテストは外部へ送信しません。

依存更新後はrootで`python3 scripts/update-gui-licenses.py`を実行し、ライセンス本文とfrontend/nativeを再ビルドします。
検証記録とOS別残項目は[対応環境と制約](https://eijiikemura.github.io/MonaTrack/ja/start/install/)を参照してください。
ログイン自動起動、署名/公証、Store/MSIX、リリースCIは後続です。

## SMTPメールと通知条件（0.5.0追加）

「設定」→「通知」でSMTPメールを有効にし、ホスト・ポート・STARTTLS/TLS・認証none/plain/loginを選びます。
送信元アドレス・表示名、送信先（1行1アドレス、最大100件）を入力して「設定を保存」します。
パスワードは別の「SMTPパスワードを保存」でOSの資格情報ストアへ保存します。値を画面へ読み戻しません。
認証なしのTLS社内リレーではパスワードは不要です。サーバー証明書検証を無効にする設定はありません。
メールは日本語/英語のプレーンテキストです。SMTP用の秘密はSlackのWebhookと独立します。

新規検出と診断失敗は既定ON、成功通知は既定OFF。初回の検出はすべて新規扱いです。
条件を後からONにしても過去の既知検出を一括送信しません。明確な送信失敗は次回診断で再試行します。
通知条件をOFFにしても診断・履歴保存は実行します。個々の方式の有効/無効も独立しています。

「テスト通知を送信」は保存済み設定に対してのみ実行できます。確認画面で通知先を確認して「送信する」を押します。
テスト結果はチャネル別に表示し、診断履歴にテスト通知として保存します。診断の比較基準は変更しません。
通常の設定保存・秘密保存・登録状態確認は通知を送信しません。

CLIの設定はGUI設定JSONとは別形式です。CLIから同じ履歴を使う場合はdata_dirをGUIのデータディレクトリへ明示します。
同じSBOMパスは同じ比較範囲ですが、フォルダスキャンとSBOMインポートは別範囲です。
[通知設定の手順](https://eijiikemura.github.io/MonaTrack/ja/features/notifications/)、[通知の設定と制約](https://eijiikemura.github.io/MonaTrack/ja/features/notifications/)を参照してください。

## 管理対象（複数IT資産）

「管理対象」から資産を登録・編集・削除し、SBOM名・収集対象キー・SPDX 2.3 JSONを指定して登録します。同じキーへ新しいSBOMを登録すると旧世代を保持して切り替えます。OS・アプリ等は別のキーを使います。Local PCは自動生成され、削除できません。従来のフォルダスキャン結果もLocal PCに保存します。

一覧と詳細では生成日時/登録日時/最終診断・鮮度・世代・結果・履歴を確認できます。個別SBOMの表示/エクスポート/診断、資産単位/全件の診断に対応します。診断操作はOSV送信の確認後に開始します。鮮度期限は既定30日、生成日時なしは不明のまま表示します。

管理対象の全件診断は手動で実行します。CLIから全件診断を定期実行する場合は `check --all --config <CLI設定> --notify` を使用します。外部サーバーからSBOMを取得する操作は利用者が行います。

移行前の履歴/設定はデータディレクトリ内 `assets-migration-backup/` にバックアップし、旧ファイル・通知履歴を保持します。詳細は [資産管理ガイド](https://eijiikemura.github.io/MonaTrack/ja/features/assets/) と [資産の運用ガイド](https://eijiikemura.github.io/MonaTrack/ja/workflows/team/) を参照してください。

今回のMac用ビルドは **`bin/MonaTrack-Assets.app`** です。一時プロファイルで起動とローカル資産の初回生成を確認済みです。既存の `monatrack-gui.app` と以前のzipは保持しています。GUI/CLIを同時利用する場合は今回のビルドへ揃えてください。通常のWails packageが生成する標準名は引き続き `monatrack-gui.app` です。

## 脆弱性の保留・リスク受容

通常診断のパッケージ詳細と「管理対象」の最新結果から「対応ステータスを変更」を選びます。保留またはリスク受容を選ぶと理由が必須です。保存後は要対応件数と通常の明細・脆弱性通知から除外されます。保留は解消扱いにせず、「保留・リスク受容も表示」で理由と変更履歴を確認し、未対応/対応中へ戻せます。

設定は同じ資産・パッケージ・バージョン・脆弱性の組だけに適用します。別資産や別の脆弱性は除外せず、パッケージ照合は継続します。過去の診断履歴の表示は当時の記録です。最新の状態は現在の診断結果で確認してください。

今回の対応ステータス版Macビルドは `bin/MonaTrack-Triage.app` です。以前のアプリを終了してから新しい版を起動してください。

## アプリアイコン（2026-11-29更新）

添付のMonaTrack_icon.svgを `build/appicon.svg` と `frontend/public/icon.svg` にそのまま保存し、UIロゴとfaviconに使用します。SVG内のPNGから1024pxの `build/appicon.png` を作成し、公式generate iconsでWindows ICO・Mac ICNSを生成しました。Linuxパッケージも同じPNGを使用します。

Icon Composerの素材も更新済みです。この開発機にはictoolがないため現在はICNSを使用し、古いAssets.carを残さないよう生成タスクを修正しています。Macの新しいビルドは **`bin/MonaTrack.app`**。古い.appは以前の成果物として保持しています。

frontend build・単体テスト8件・主要GUI操作のE2E 1シナリオに成功。Mac arm64 / Windows x64 / Linux x64・arm64 GUIを再ビルドし、Macのアドホック署名を検証しました。


## Windows/LinuxのPC収集

フォルダスキャン画面の「このPCのインストール済みソフトを収集」でWindowsの登録情報、LinuxのパッケージDBを読み取り、既存結果・保存・診断へ進めます。Macでは対象外と表示します。全ソフトの完全収集は保証しません。構成変更後は手動で再収集してください。Linuxの定期再収集にはCLI `check --system` を利用します。[システム収集の手順](https://eijiikemura.github.io/MonaTrack/ja/features/system-scan/)。

今回の最新Mac開発用アプリは `gui/bin/MonaTrack-System.app`（gui/基準: `bin/MonaTrack-System.app`）。過去の `MonaTrack.app` / Assets / Triage appとzipは保持しており、今回の変更を確認する場合はSystem版を使う。

## ヘルプ（2026-11-29）

サイドバーのヘルプに、使い方・共通定義によるアプリのバージョン・著作権者・Apache License 2.0全文・依存ライセンスを追加しました。今回の最新Mac確認用は **`bin/MonaTrack-Help.app`**。Windowsは `bin/monatrack-gui.exe` を更新済みです。[ヘルプとプロジェクト情報](https://eijiikemura.github.io/MonaTrack/ja/reference/license/)。

## ベクターアイコンとサイドバー（2026-11-29）

添付MonaTrack_icon_vector.svgにアプリ・画面内ロゴ・faviconを統一しました。左サイドバー下部の宣伝文、収集の説明、無料OSS/Apache表記と区切りは削除しました。ヘルプの情報は維持しています。最新のMac確認用は **`bin/MonaTrack-Vector.app`**。Windows/Linux GUI成果物も更新しました。

## ヘッダー・メニューの表示整理（2026-11-29）

上部右側の状態表示・ロゴを削除し、サイドバーの診断履歴を時計アイコンへ変更しました。設定のネットワークと保存カードからライセンスボタンを外し、ヘルプから参照する形にしました。最新Mac確認用は **`bin/MonaTrack-UI.app`**。フロントエンド単体テスト12件・E2E 8件・TypeScript/Vite build成功。既知のbundleサイズ警告は継続。Windows/Linuxはビルド確認で、今回のGUI実機確認は未実施です。

## ヘルプのリンク（2026-11-29）

オンラインマニュアル、GitHub、Xへのリンクを追加しました。マニュアルは日本語設定なら `https://eijiikemura.github.io/MonaTrack/ja/`、英語なら `/MonaTrack/` を、WailsのBrowser.OpenURLで既定ブラウザーへ開きます。最新Mac確認用は **`bin/MonaTrack-Links.app`**。サイトの公開操作・pushは行っていません。
