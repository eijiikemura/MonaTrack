---
title: "ダウンロードと導入"
description: "OSとCPUアーキテクチャに合う配布物を選びます。開発機で生成した成果物と正式リリースは別です。ファイルが存在するだけで、署名済み・対象OS実機で確認済みとは判断しないでください。"
---
<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

OSとCPUアーキテクチャに合う配布物を選びます。開発機で生成した成果物と正式リリースは別です。ファイルが存在するだけで、署名済み・対象OS実機で確認済みとは判断しないでください。

## 配布物を選ぶ

| 環境 | ファイル・導入方法 | 注意点 |
| --- | --- | --- |
| Windows 11 x64 GUI | `MonaTrack-<version>-windows-amd64-setup.exe` / 同`-portable.zip` | インストール版または展開版。WebView2が必要。 |
| Windows x64 CLI | 上記配布物内の`monatrack.exe` | GUIやWebViewは不要です。 |
| Linux x64 CLI | `MonaTrack-<version>-linux-amd64-cli.tar.gz` | 展開後の`monatrack`を使用。 |
| Linux arm64 CLI | `MonaTrack-<version>-linux-arm64-cli.tar.gz` | aarch64環境用。展開後の`monatrack`を使用。 |
| macOS Apple Silicon arm64 | `MonaTrack-<version>-darwin-arm64.tar.gz` | `MonaTrack.app`とCLIを同梱。Intel版は配布しません。 |
| Linux GUI x64 / arm64 | `MonaTrack-<version>-linux-<arch>.tar.gz` | GTK4 / WebKitGTK 6.0が必要。 |

公開済みリリースがある場合は[GitHub Releases](https://github.com/eijiikemura/MonaTrack/releases)から入手し、実際のファイル名・検証状況をリリースノートで確認してください。Microsoft Storeからの導入は必須ではなく、掲載済みとは限りません。

Windowsインストール版は通常ユーザーの`LocalAppData/Programs/MonaTrack`へ導入し、スタートメニューに追加します。ポータブル版はZIPを展開し`MonaTrack-GUI.exe`を起動します。どちらも設定・履歴はOS標準のユーザー保存先を使います。WebView2がない場合、インストール版はMicrosoftのbootstrapperを実行します（通信が必要）。ポータブル版では事前にWebView2を導入してください。アンインストール時も設定・履歴・資格情報は保持します。

macOSは13以降のApple Silicon（arm64）のみです。アーカイブを展開し、`MonaTrack.app`をApplicationsへコピーします。Intel / Universal版はありません。現在はad-hoc署名でApple公証なし、Windows版もAuthenticode未署名です。

## 確認して起動する

成果物に対応する`SHA256SUMS`も取得し、ファイル名とSHA256を照合します。チェックサムの一致はファイルの相違を確認するためのもので、発行者の電子署名ではありません。

GitHub Artifact Attestationsで配布ファイルの生成元を検証できます。対象は展開前のZIP/tar.gzまたはsetup.exeです。証明はAuthenticodeやApple公証の代わりではありません。

```sh
gh attestation verify MonaTrack-0.5.1-windows-amd64-setup.exe --repo eijiikemura/MonaTrack
gh attestation verify SHA256SUMS --repo eijiikemura/MonaTrack
```

```sh
# Linux：チェックサムと対象ファイル名を照合した後に実行
sha256sum MonaTrack-0.5.1-linux-amd64-cli.tar.gz
tar -xzf MonaTrack-0.5.1-linux-amd64-cli.tar.gz
chmod +x monatrack
./monatrack version
./monatrack doctor --json
```

```powershell
# Windows PowerShell
Get-FileHash .\MonaTrack-0.5.1-windows-amd64-portable.zip -Algorithm SHA256
Expand-Archive .\MonaTrack-0.5.1-windows-amd64-portable.zip -DestinationPath .\MonaTrack
cd .\MonaTrack
.\monatrack.exe version
.\monatrack.exe doctor --json
```

通常ユーザーで実行します。取得できない範囲がある場合は理由を確認し、安易にアプリ全体を管理者実行する前提にしないでください。

## ソースからビルドする

CLIには、固定SCALIBRの要件であるGo 1.27.1以降が必要です。ソースのルートで実行します。

```sh
go test ./...
go build -o bin/monatrack ./cmd/monatrack
./bin/monatrack version
```

GUIは`gui/`が独立Go module、`gui/frontend/`がNode依存の管理先です。Wails v3.1.0、フロントエンドの導入、OSネイティブのビルド要件はリポジトリのGUI READMEを確認してください。Linux CLIのビルドにWailsは不要です。

## 最初に用意するファイル

[サンプルSBOM](../../../sample.spdx.json)と[CLI設定例](../../../config.example.yaml)を取得できます。サンプルには意図的に古い公開パッケージと未照合の例を含みます。端末の実際の診断結果ではなく、操作確認用です。[最初の脆弱性診断](../../start/first-check/)へ進んでください。
