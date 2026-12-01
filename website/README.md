# MonaTrack website

Astro + StarlightによるLPと日英オンラインマニュアル。参考: MonaBase/websiteの言語別LP、カテゴリ別ガイド、検索・目次の構成。MonaBaseの製品固有コンテンツ・解析タグは流用していません。

## ローカル確認

Node 22.23.4以降、npmを使用します。

```sh
cd website
npm ci
npm run check
npm run build
npm run dev
```

開発URLは `http://localhost:4321/MonaTrack/`、日本語は `/MonaTrack/ja/`。英語をルート、日本語をja配下に配置し、右上の言語セレクターで同じページを切り替えます。スマートフォンでもヘッダーに切り替えを表示します。検索はPagefindのローカル索引です。

静的プレビュー: `npm run preview`。Astro 7のプレビューがバックグラウンドで残った場合は `npm exec astro -- preview stop` で終了します。

ブラウザテスト（先にbuild）:

```sh
MONATRACK_CHROME_PATH='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' npm run test:browser
```

Playwrightは4328番のローカル静的サーバーをテスト中だけ起動・終了します。Linux等ではインストール済みChromeへのパスを指定するか、通常のPlaywrightブラウザを別途用意してください。画面記録はルートbin/validationへ出力します。

## 構成と内容

- `src/components/Landing.astro`: 日英LP。
- `src/content/docs/`: 英語24ガイド、ja/に日本語24ガイド。LP各1、404も生成します。
- `src/navigation.mjs`: 5カテゴリと日英の見出し。
- `src/components/Header.astro`: 検索・ロゴ・右上言語切替。狭い画面でも言語を維持。
- `src/site.mjs`: 公開URL、base、リポジトリ、リリース版の設定。
- `scripts/verify-site.mjs`: 全HTMLの内部リンク・画像・フラグメント・言語別ページ・Pagesのbase・検索・sitemap検証。
- `public/`: 原本と同じSVG、LICENSE、CLI設定・SBOM例、説明用のGUI画像。

ガイドは「はじめに」「機能別」「利用シーン別」「OS別」「リファレンス」。Coreの実装と照合して記載しています。PC構成の完全収集・RPMのOSV照合・Macのシステム収集・遠隔収集・CycloneDX・GUIの自動定期診断を対応済みとして案内しません。

編集時は同じslugの英語・日本語を両方更新し、`src/navigation.mjs`と揃えてください。`npm run check`が未翻訳や不足ページを検査します。コード・コンポーネントにはCopyright/SPDXヘッダーを、Markdownはfrontmatterの後へコメントを付けます。

`scripts/sync-assets.mjs`がcheck/build時にLICENSE、設定例、サンプルSBOM、アイコンを原本から同期し、Astro/Starlight/Pagefindのライセンス本文も同梱します。テストで元ファイルとの一致を確認します。GUI画像はサンプルデータのプレビューであり、実診断結果ではない旨をLPに表示します。

お問い合わせの原本は `../shared/contact.json` です。GUI・LPが共用し、check/build時に日英の `start/contact.md` を生成します。生成されたお問い合わせページを直接編集せず、原本を変更してください。

## GitHub Pagesへの反映

対象: `https://github.com/eijiikemura/MonaTrack`。
通常の公開予定URL: `https://eijiikemura.github.io/MonaTrack/`（日本語は`ja/`）。タグ公開時はrelease workflowから同じタグのPages公開を呼び出します。

利用者が後で公開する際の初回設定:

1. リポジトリの **Settings → Pages → Build and deployment → Source** を **GitHub Actions** にする。
2. website一式と`.github/workflows/website*.yml`がリリース対象タグに含まれるようにコミットする。
3. `github-pages` Environmentにブランチ/タグ制限がある場合、公開するリリースタグのデプロイを許可する。既定ブランチだけを許可した状態ではタグ実行が拒否される場合がある。
4. GitHubでリリースを **Publish** する。`.github/workflows/website.yml`が`release: published`で起動し、そのタグをcheckoutしてcheck/build→Pages artifact→OIDC deployを行う。プレリリースを含む公開イベントが対象。
5. 手動反映はActionsの **Publish website on release → Run workflow**（選択refの版）。リリース公開済みでも対象タグにwebsiteが含まれなければ、その版のサイトは生成できない。

`website-check.yml`はPRやmainへのwebsite関連変更で検査・buildだけ行い、デプロイしません。デプロイは対象リポジトリだけ、Pages権限は必要なジョブへ分離しています。通常のPATや秘密のPagesトークンは不要です。

### Actionsからリリースを作る場合

GitHubの`GITHUB_TOKEN`で作成したreleaseは、通常、新たなreleaseイベントのワークフローを連鎖起動しません。将来、リリース用workflowを追加する場合は、公開後にreusable workflowを明示的に呼んでください。

```yaml
jobs:
  # releaseジョブでタグを作成し、リリース・成果物の公開を完了する
  website:
    needs: release
    uses: ./.github/workflows/website.yml
    permissions:
      contents: read
      pages: write
      id-token: write
    with:
      release_ref: ${{ needs.release.outputs.tag }}
      release_version: ${{ needs.release.outputs.tag }}
```

これは将来の連携例です。アプリ成果物を作成するreleaseジョブ自体は、今回新規に作成・実行していません。

### URL・独自ドメイン

CIは`actions/configure-pages`が返す`base_url`と`base_path`を使用します。`/MonaTrack`の大文字小文字、独自ドメインの空baseも扱えます。`GITHUB_REPOSITORY`からリポジトリリンクを取得します。ローカルの既定値は今回指定された公開先です。

ローカルで別の配置を検証する場合:

```sh
PUBLIC_SITE_URL=https://docs.example.com PUBLIC_BASE_PATH='' npm run build
```

`PUBLIC_RELEASE_VERSION`はリリースタグの表示用、未指定時はルートapp.goのVersionを使います。URLや設定を秘密値で埋めないでください。サイトは静的で、アカウント機能は追加していません。公開サイトでは利用者指定のGoogle Tag Managerを読み込みます。

## 公式情報

- [AstroのGitHub Pagesガイド](https://docs.astro.build/en/guides/deploy/github/)
- [GitHub Pagesのカスタムworkflow](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages)
- [ワークフローのイベントとGITHUB_TOKENによる連鎖制限](https://docs.github.com/en/actions/how-tos/writing-workflows/choosing-when-your-workflow-runs/triggering-a-workflow)
- [Starlightの国際化](https://starlight.astro.build/guides/i18n/)


## 通知重大度・CLI定期実行の案内（2026-12-01）

LPと日英ガイドにメール/SlackのCVSSカテゴリ（9+/7+/4+、既定0.1以上）と、GUI定期診断の廃止・CLIのOSスケジューラー実行を掲載。公開v0.5.2との違いはDevelopmentNoteで明記し、未配布機能を公開済みと案内しない。Pagesをmainから手動更新するときはworkflow_dispatchのrelease_versionへ現在の配布版を渡す。新しいアプリのリリース公開時は従来どおりタグの版が渡される。


## Google Tag Manager

利用者指定のコンテナ `GTM-PL63ZXNG` を `src/components/GoogleTagManager.astro` から全ページ共通のheadへ読み込みます。production buildのみ有効で、開発サーバーでは読み込みません。指定されたgtag初期化を保持し、スクリプト取得前にdataLayerとGTM起動イベントを用意します。GTM側のGoogle Analyticsタグ・トリガーの設定/公開は別途必要です。GA4の測定IDを推測して追加しません。

ブラウザテストでは外部通信を遮断し、GTMローダーはローカルのスタブで応答します。初期化順と全ページ1回の読込を検証し、テスト操作を実アクセス解析へ送りません。日英プライバシーガイドに計測について記載しています。アプリ配布物にはこのタグを追加していません。


## Search Console用サイトマップ

MonaBaseと同じ最小XML形式の独立した`sitemap.xml`を、`src/pages/sitemap.xml.ts`で生成します。`npm run build`（リリース時・手動Pages公開時を含む）ごとに、ナビゲーション原本から日英LPと全ガイドの絶対URLを再生成します。ビルド後のverify-siteは全URLとの一致・重複なし・実ページの存在を検証します。現在は50URLで、404とGoogle所有権確認ファイルは含めません。

提出URL: https://eijiikemura.github.io/MonaTrack/sitemap.xml

Search ConsoleのURLプレフィックスが`https://eijiikemura.github.io/MonaTrack/`なら入力名は`sitemap.xml`です。`https://eijiikemura.github.io/`なら`MonaTrack/sitemap.xml`になります。入力欄の先頭URLと合わせて確認してください。独立XMLなので子ファイルの登録は不要です。公開時にはHTTP成功、application/xml、XML解析、収録URLを確認します。Google側の受理・インデックス登録は別途Search Consoleで確認してください。
