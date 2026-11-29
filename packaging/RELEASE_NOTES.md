MonaTrackの初回リリースです。SBOM生成・OSV.dev脆弱性診断、複数IT資産管理、対応ステータス、SMTP/Slack通知、日英GUI・CLIを提供します。

- **Windows 11 x64:** `*-setup.exe` はユーザー単位のインストール版。`*-portable.zip` は展開して `MonaTrack-GUI.exe` を実行する版。両方にCLI `monatrack.exe` とライセンスを同梱。WebView2が必要です。インストーラーは未導入時にMicrosoftのbootstrapperを実行します（通信が必要）。
- **macOS 13以降 / Apple Silicon arm64のみ:** `*-darwin-arm64.tar.gz` を展開し `MonaTrack.app` を使用。CLIも同梱。Intel / Universal版は配布しません。
- **Linux x64 / arm64:** `*-cli.tar.gz` はWails/WebView依存なしのCLI。`*-linux-<arch>.tar.gz` はGUIとCLI。GUIにはGTK4 / WebKitGTK 6.0 / デスクトップセッションが必要です（Ubuntu 24.04等）。
- **検証:** `SHA256SUMS` と各配布物のGitHub Artifact Attestationsを公開。例: `gh attestation verify MonaTrack-0.5.1-windows-amd64-setup.exe --repo eijiikemura/MonaTrack`。証明は生成元を確認するもので、WindowsのAuthenticode署名やAppleのDeveloper ID署名・公証とは異なります。
- **制約:** Windowsの構成収集は実験的。RPMは収集のみでOSV照合未対応。macOSのOS全体収集は対象外。未照合や取得漏れを「安全」と判定しません。Windows実機の受入検証は継続中。Windowsは未署名、macOSはad-hoc署名で公証されていません。

オンラインマニュアル: https://eijiikemura.github.io/MonaTrack/ja/
English manual: https://eijiikemura.github.io/MonaTrack/

Free and open source under Apache License 2.0. Copyright 2026 eiji ikemura.
