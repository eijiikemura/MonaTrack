// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
export const groups = [
  { en: 'Start here', ja: 'はじめに', pages: [
    ['start/overview', 'Manual overview', 'マニュアルの歩き方'],
    ['start/install', 'Download & installation', 'ダウンロードと導入'],
    ['start/first-check', 'Your first diagnosis', '最初の脆弱性診断'],
    ['start/contact', 'Contact & support', 'お問い合わせ'],
  ]},
  { en: 'Features', ja: '機能別ガイド', pages: [
    ['features/system-scan', 'Installed software inventory', 'PC・サーバーの構成収集'],
    ['features/folder-scan', 'Folder scanning', 'フォルダスキャン'],
    ['features/sbom', 'Import & export SBOMs', 'SBOMのインポート・エクスポート'],
    ['features/diagnosis', 'Read diagnosis results', '脆弱性診断と結果の読み方'],
    ['features/assets', 'Assets & SBOM generations', 'IT資産とSBOMの世代管理'],
    ['features/triage', 'Defer & accept risk', '対応保留・リスク受容'],
    ['features/history', 'History & comparisons', '診断履歴・比較'],
    ['features/notifications', 'Slack, SMTP & desktop alerts', 'Slack・SMTP・デスクトップ通知'],
    ['features/settings', 'Settings & data storage', '設定とデータ保存'],
  ]},
  { en: 'Use cases', ja: '利用シーン別ガイド', pages: [
    ['workflows/desktop', 'Check your own PC', '手元のPCを診断する'],
    ['workflows/server', 'Unattended server checks', 'サーバーを定期診断する'],
    ['workflows/team', 'Manage multiple assets', '複数のIT資産を管理する'],
    ['workflows/controlled-risk', 'Manage a constrained upgrade', '更新が難しいライブラリを管理する'],
  ]},
  { en: 'By operating system', ja: 'OS別ガイド', pages: [
    ['platforms/windows', 'Windows', 'Windows'],
    ['platforms/linux', 'Linux', 'Linux'],
    ['platforms/macos', 'macOS Apple Silicon', 'macOS Apple Silicon'],
  ]},
  { en: 'Reference', ja: 'リファレンス', pages: [
    ['reference/cli', 'CLI commands & exit codes', 'CLIコマンドと終了コード'],
    ['reference/troubleshooting', 'Troubleshooting', 'トラブルシューティング'],
    ['reference/privacy', 'Privacy & matching limits', '通信・プライバシー・照合範囲'],
    ['reference/license', 'License & project information', 'ライセンス・プロジェクト情報'],
  ]},
];
