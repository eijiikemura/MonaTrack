# MonaTrack releases

<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->

mainへのpushでは公開を伴わない同じ配布ビルドの検証を行います。`v0.5.3`のようなタグのpushで`.github/workflows/release.yml`を起動します。既存タグはworkflow_dispatchでも指定できます。公開済みreleaseの置換は拒否します。すべてのビルド・テスト・Attestations検証が成功してからdraft releaseへアップロードし、公開します。公開後は同じタグのオンラインマニュアルをGitHub Pagesへ反映します。

| 対象 | 成果物 |
| --- | --- |
| Windows x64 | `MonaTrack-<version>-windows-amd64-setup.exe` / `MonaTrack-<version>-windows-amd64-portable.zip` |
| macOS Apple Silicon | `MonaTrack-<version>-darwin-arm64.tar.gz`（アプリとCLI） |
| Linux x64 / arm64 | `MonaTrack-<version>-linux-<arch>.tar.gz`（GUI＋CLI）、同`-cli.tar.gz`（CLIのみ） |

Windowsはユーザー単位でインストールし、通常は管理者権限不要です。ポータブル版も設定・履歴はOS標準のユーザー保存先を使います。USB内への全データ保存を意味しません。GUIの`--config <path>`で設定・データの保存先を指定できます。Windowsインストーラーのアンインストールはユーザー設定・履歴・資格情報を削除しません。WebView2の導入に必要な通信と企業ポリシーは別途確認してください。

macOSはarm64のみ。Intel / Universal配布は作成しません。現時点ではWindows Authenticode署名・macOS Developer ID署名/公証は行いません。macOSアプリはad-hoc署名です。

GitHubのOIDCと`actions/attest`で、インストーラー・配布アーカイブの最終バイト列にbuild provenanceを付与します。SHA256SUMSにも証明を付けます。集約ジョブは証明を検証してからreleaseに添付し、証明作成/検証の失敗時は公開しません。証明はコードの無欠陥性・マルウェア不在を保証するものではありません。

```sh
gh release download v0.5.3 --repo eijiikemura/MonaTrack
gh attestation verify MonaTrack-0.5.3-windows-amd64-setup.exe --repo eijiikemura/MonaTrack --signer-workflow eijiikemura/MonaTrack/.github/workflows/release.yml
gh attestation verify SHA256SUMS --repo eijiikemura/MonaTrack
sha256sum --check SHA256SUMS
```

ローカルビルドは対象OS上で実行します。Go 1.27.4、Node 22.23.4、WindowsはWails CLI v3.1.0とNSIS 3.11、Linux GUIはGTK4/WebKitGTK 6.0開発パッケージが必要です。

```sh
(cd gui/frontend && npm ci && npm run build)
python3 scripts/build-release.py --version v0.5.3 --os darwin --arch arm64
# Linux CLIのみはクロスビルドも可能
python3 scripts/build-release.py --version v0.5.3 --os linux --arch arm64 --cli-only
```

出力は`dist/release/`、作業用ファイルは`dist/work/`。Git管理に含めません。配布版の表示バージョンはタグから`-X monatrack.Version`で設定します。Windows/macOSのOSメタデータにも同じ版を設定します。GUI素材・既存タスクや生成bindingsは書き換えません。

公式情報: [Artifact Attestations](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations)、[actions/attest](https://github.com/actions/attest)、[NSISコマンド](https://nsis.sourceforge.io/Docs/Chapter3.html)。

配布物には日英READMEと説明用GIFも同梱します。v0.5.3ではCVSSスコアと方式別の通知フィルターを追加し、GUI定期監視を廃止しました。定期実行は外部スケジューラーからのCLIに統一しています。
