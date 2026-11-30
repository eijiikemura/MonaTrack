MonaTrack v0.5.3 — CVSSスコア・通知の重大度フィルター / CVSS scores and notification filters

- **CVSS:** 診断一覧・詳細・履歴、CLI、通知でCVSS 2/3/4の基本スコアを表示。緊急は赤、重要はオレンジ、警告は黄、注意は青。情報なしを0.0と区別します。
- **メール・Slack:** 通知カテゴリを方式別に設定。9.0以上／7.0以上／4.0以上／0.1以上を選べ、既定は0.1以上。0.0・CVSS情報なしは既定OFF。既存の保留・リスク受容、既知の重複抑止、失敗再試行を維持します。
- **定期実行の変更:** GUI起動中の定期監視を廃止。旧設定が有効でも起動・復帰時に自動診断しません。定期実行はCLIをcron/systemd timer・Windowsタスクスケジューラから実行してください。通知設定・SBOM・診断履歴は保持します。
- **ドキュメント:** 日英READMEと約23秒の概要GIF、オンラインマニュアルを更新しました。

English: CVSS base scores are now available in the GUI, CLI and notifications. Email and Slack can filter severities independently, including 9.0+, 7.0+ and 4.0+ presets; the default is 0.1+. Zero and unavailable scores are excluded by default. GUI scheduling has been removed: use recurring CLI runs through cron/systemd or Windows Task Scheduler. Existing settings for notifications, SBOMs and history are retained. Both README languages now include a short demonstration GIF.

## Downloads

- **Windows 11 x64:** `*-setup.exe` はユーザー単位のインストール版、`*-portable.zip` は展開して `MonaTrack-GUI.exe` を実行する版です。CLI `monatrack.exe` とライセンスを同梱。GUIはWebView2が必要で、未導入時のみインストーラーがMicrosoftのbootstrapperを実行します（通信が必要）。
- **macOS 13+ / Apple Silicon arm64:** `*-darwin-arm64.tar.gz` に `MonaTrack.app` とCLIを同梱。Intel / Universal版は配布しません。
- **Linux x64 / arm64:** `*-cli.tar.gz` はWails/WebView依存なしのCLI、`*-linux-<arch>.tar.gz` はGUI＋CLIです。GUIにはGTK4 / WebKitGTK 6.0とデスクトップセッションが必要です。
- 配布物に日本語・英語READMEと概要GIF、ライセンスを同梱します。

## Verification and limitations

`SHA256SUMS` と各配布物のGitHub Artifact Attestationsを公開します。

```sh
gh attestation verify MonaTrack-0.5.3-windows-amd64-setup.exe --repo eijiikemura/MonaTrack
gh attestation verify SHA256SUMS --repo eijiikemura/MonaTrack
```

証明はビルド生成元を確認するものです。Windows Authenticode署名・macOS Developer ID署名/公証は未対応で、Macはad-hoc署名です。クロスビルドやCI成功をWindows/Linux実機受入とは扱いません。

Windowsの構成収集は実験的。RPMのOSV照合・macOSのシステム全体収集は未対応です。未照合・取得漏れ・検出ゼロは安全の保証ではありません。

[日本語マニュアル](https://eijiikemura.github.io/MonaTrack/ja/) · [English manual](https://eijiikemura.github.io/MonaTrack/)

Apache License 2.0 · Copyright 2026 eiji ikemura.
