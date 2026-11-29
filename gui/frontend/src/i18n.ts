// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
export const ja = {
  contact: "お問い合わせ",
  helpLinks: "マニュアル・プロジェクト",
  onlineManual: "オンラインマニュアル",
  github: "GitHub",
  xProfile: "X",
  openInBrowser: "既定のブラウザーで開きます。",
  external_link_failed:
    "リンクを開けませんでした。既定のブラウザーを確認して、もう一度お試しください。",
  help: "ヘルプ",
  helpSubtitle: "MonaTrackの使い方と、このアプリについて。",
  aboutApp: "このアプリについて",
  appDescription:
    "ローカルのソフトウェア構成・SBOMを管理し、OSSの既知脆弱性を診断する無料のオープンソースアプリです。",
  appLicense: "アプリのライセンス",
  appCopyright: "著作権者",
  viewAppLicense: "Apache License 2.0の全文を表示",
  quickStart: "使い方",
  helpCollect:
    "フォルダ、またはWindows／Linuxのインストール済みソフトを収集します。外部で作成したSPDX 2.3 JSONもインポートできます。",
  helpCheck:
    "診断対象を確認し、OSV.devへの照合に同意して診断を開始します。パッケージ名・版・エコシステムを送信します。",
  helpManage:
    "管理対象・脆弱性・診断履歴を確認します。対応を保留・リスク受容にする場合は理由を記録し、以後の要対応表示・通知から除外できます。",
  helpLimits:
    "検出ゼロは安全を保証しません。未照合・取得漏れを確認してください。Windows収集は実験的で、埋込ライブラリ等の完全収集には対応していません。定期診断は保存済みSBOMを照合するため、構成の変更後は再収集してください。",
  thirdPartyHelp:
    "依存するソフトウェアには、それぞれのライセンスが適用されます。ライセンス全文はアプリに同梱しています。",
  appInfoFailed:
    "アプリ情報を読み込めませんでした。ヘルプを開き直してください。",
  systemScan: "このPCのインストール済みソフトを収集",
  systemScanHelp:
    "Windowsの登録情報／LinuxのパッケージDBをオフラインで読み取ります。埋込ライブラリ・未管理ソフト等は取得できません。Windowsは実験的対応です。結果を保存し、下の診断ボタンからOSV照合できます。定期診断は保存済みSBOMを照合するため、構成の更新時は再収集してください。",
  system_scan_unsupported:
    "PC全体の収集はWindows／Linuxで利用できます。このOSではフォルダスキャンをご利用ください。",
  assets: "管理対象",
  notificationConditions: "通知条件",
  notifyNew: "新規脆弱性検出時に通知",
  notifyFailure: "診断失敗時に通知",
  notifySuccess: "診断成功時にも通知",
  firstDetectionPolicy:
    "初回診断の検出はすべて新規として通知します。既知の検出は毎回通知せず、明確な通知失敗のみ次回診断で再試行します。",
  emailSettings: "SMTPメール通知",
  emailEnabled: "SMTPメール通知を有効にする",
  smtpHost: "SMTPホスト",
  smtpPort: "SMTPポート",
  smtpEncryption: "暗号化方式",
  smtpAuth: "SMTP認証方式",
  smtpNoAuth: "認証なし（TLS社内リレー）",
  smtpUsername: "SMTPユーザー名",
  smtpPassword: "SMTPパスワード",
  smtpSecretHelp:
    "パスワードはOSの資格情報ストアへ保存し、画面へ読み戻しません。認証なしの場合は不要です。",
  saveSMTPPassword: "SMTPパスワードを保存",
  deleteSMTPPassword: "SMTPパスワードを削除",
  smtpPasswordConfigured: "SMTPパスワード登録済み",
  smtpPasswordMissing: "SMTPパスワード未登録",
  smtpFrom: "送信元メールアドレス",
  smtpFromName: "送信元表示名",
  smtpTo: "送信先メールアドレス",
  smtpToHelp: "1行に1アドレス。表示名なしで指定してください。",
  smtpSecurityHelp:
    "STARTTLS / TLSを必須とし、サーバー証明書を検証します。メールには診断対象・パッケージ名・バージョンが含まれます。",
  sendTestNotification: "テスト通知を送信",
  testNotificationHelp:
    "設定を保存してから実行してください。保存済み設定の有効な通知先へ送信し、配送結果を履歴へ記録します。",
  testNotificationConfirm: "保存済みの次の通知先へテスト通知を送信します。",
  sendTestConfirm: "送信する",
  smtp_invalid:
    "SMTP設定が不正です。ホスト・ポート・TLS方式・認証・メールアドレスを確認してください。",
  smtp_connect_failed:
    "SMTPサーバーへ接続できません。ホスト・ポート・通信設定を確認してください。",
  smtp_tls_failed: "SMTPのTLS接続または証明書検証に失敗しました。",
  smtp_auth_failed:
    "SMTP認証に失敗しました。認証方式と資格情報を確認してください。",
  smtp_rejected: "SMTPサーバーが送信元・宛先・メッセージを拒否しました。",
  smtp_message_too_large: "メール本文が送信上限を超えました。",
  notification_not_configured: "通知方式が有効になっていません。",
  testNotificationRecord: "テスト通知",

  history: "診断履歴",
  automationTitle: "定期診断",
  automationHelp:
    "GUI起動中だけ、有効な管理対象の最新SBOMをすべて診断します。既定フォルダがあれば再スキャンします。最小化中は継続し、GUI終了時に停止します。",
  scheduleEnabled: "定期診断を有効にする",
  scheduleInterval: "診断間隔（分・5〜10080）",
  historyLimit: "履歴の保持件数（1〜200）",
  scheduleScopeHelp:
    "対象フォルダ・除外範囲は上のスキャン既定値を使用します。スリープ中は停止し、復帰時や起動時に期限切れなら再診断します。対象や除外範囲を変更すると別の履歴として比較します。",
  notificationsTitle: "通知",
  notificationsHelp:
    "新規検出を通知します。送信済みの検出は再通知せず、明確な送信失敗のみ次回診断時に再試行します。通信結果が不明な通知は重複防止のため自動再送しません。",
  slackEnabled: "Slack通知を有効にする",
  webhookLabel: "Slack Incoming Webhook URL",
  secretHelp:
    "URLはOSの資格情報ストアに保存します。設定JSON・SBOMには含めません。保存操作は送信を行いません。",
  saveSecret: "Webhookを保存",
  secretStatus: "登録状態を確認",
  deleteSecret: "Webhookを削除",
  secretConfigured: "Webhook登録済み",
  secretMissing: "Webhook未登録",
  secretSaved: "秘密情報をOSの資格情報ストアに保存しました",
  desktopNotifications: "Windowsデスクトップ通知を許可・有効化",
  scheduleConsentTitle: "定期診断の外部照合を許可",
  scheduleConsentBody:
    "下の対象を繰り返しスキャンし、照合可能な公開OSSの名前・バージョン・エコシステムをOSV.devへ送信します。有効化後、設定を保存すると開始します。Slack通知を有効にした場合は検出件数・脆弱性IDをSlackへ送信します。",
  agreeSchedule: "同意して有効にする",
  historyHelp:
    "診断結果とSBOMをこの端末に保存します。日時をクリックすると差分と通知状況を確認できます。",
  refreshHistory: "履歴を再読込",
  findingNew: "新規",
  findingKnown: "既知",
  findingResolved: "解消済み",
  findingUnverified: "未確認",
  notificationSent: "送信受付済み",
  notificationUnknown: "送信結果不明・自動再送なし",
  notificationNone: "通知なし",
  scheduledCheck: "定期診断",
  manualCheck: "手動診断",
  historyEmpty: "診断履歴はまだありません",
  historyDetail: "診断履歴の詳細",
  historyDiffHelp:
    "同じ取得範囲の前回成功結果と比較します。パッケージが消えた場合・未照合・部分取得は未確認として扱い、解消とは判定しません。「解消済み」は今回の照合結果に検出がないことを表し、安全を保証しません。",
  vulnerabilityID: "脆弱性ID",
  scheduleActive: "定期診断を実行中",
  nextDue: "次回期限",
  scheduleSuspended: "スリープ中",
  notificationProblem: "診断は保存済みですが通知を完了できませんでした",
  history_load_failed:
    "診断履歴を読み込めません。データの破損や権限を確認してください。履歴を保護するため診断を停止しています。",
  history_save_failed:
    "診断履歴を保存できません。保存先と権限を確認してください。",
  history_not_found: "指定した履歴またはSBOMが見つかりません。",
  history_full:
    "履歴の保存上限に達しました。データをバックアップして整理してください。",
  notification_history_failed:
    "通知履歴を保存できません。重複防止のため送信を停止しました。",
  schedule_consent_required:
    "定期診断には絶対パスの対象フォルダと外部照合への同意が必要です。",
  webhook_invalid: "Slack公式のHTTPS Incoming Webhook URLを指定してください。",
  secret_unavailable:
    "OSの資格情報ストアを利用できません。LinuxではSecret Serviceとロック解除済みのキーリングが必要です。",
  notification_unavailable:
    "デスクトップ通知を利用できません。OSの通知設定と通知サービスを確認してください。",
  notification_permission_required: "OSの通知許可が必要です。",
  notification_network_uncertain:
    "通信が中断され、通知の送信結果が不明です。自動再送しません。",
  notification_delivery_uncertain:
    "通知の受付を確認できません。自動再送しません。",
  notification_rejected:
    "Slackが通知を拒否しました。Webhookの設定を確認してください。",

  licenses: "オープンソースライセンス",
  brandSubtitle: "SBOM・OSS脆弱性管理",
  noMatched: "照合できたパッケージがないため、診断は未完了です。",
  dashboard: "ダッシュボード",
  scan: "フォルダスキャン",
  diagnosis: "脆弱性診断",
  settings: "設定",
  workspace: "ワークスペース",
  overviewTitle: "ソフトウェア構成を、見える形に。",
  overviewSubtitle: "対象を選んでスキャンし、既知の脆弱性を確認しましょう。",
  newScan: "新しいスキャン",
  packageCount: "収集パッケージ",
  uniqueCount: "重複を除いた識別子",
  findingCount: "要対応の脆弱性ID",
  unmatchedCount: "未照合パッケージ",
  noData: "未実行",
  recentScan: "直近のスキャン",
  recentCheck: "直近の診断",
  noScanTitle: "まずはフォルダを選びましょう",
  noScanBody:
    "Go・npm・Pythonの依存ファイルから、ソフトウェア構成を収集します。",
  folderScope:
    "フォルダ内の依存ファイルが対象です。PC全体の収集は今後対応予定です。",
  scanTitle: "フォルダをスキャン",
  scanSubtitle: "対象と収集範囲を指定し、SPDX 2.3 JSONのSBOMを生成します。",
  targetFolder: "対象フォルダ",
  chooseFolder: "フォルダを選択",
  targetHelp: "スキャンするフォルダを明示的に指定してください。",
  exclusions: "除外フォルダ",
  exclusionHelp:
    "対象からの相対パスを1行に1つ指定。存在するフォルダのみ。例: local/publication",
  startScan: "スキャンを開始",
  scanAndCheck: "スキャンして診断",
  autoCheck: "スキャン後にOSV.devで診断する",
  exportSBOM: "SBOMを保存",
  exportHelp:
    "既存ファイルは上書きしません。新しいファイル名を選んでください。",
  exported: "SBOMを保存しました",
  targetSummary: "入力ファイル別の集計",
  inputFile: "入力ファイル",
  extractor: "Extractor",
  packages: "パッケージ",
  unique: "重複除外後",
  warnings: "警告",
  status: "状態",
  complete: "完了",
  partial: "部分取得",
  scanIssues: "取得できなかった項目",
  reason: "理由",
  scopeCard: "今回の収集範囲",
  supportedFiles: "go.mod / package-lock.json / requirements系txt",
  excludedDefault: ".git・node_modules・symlinkは既定で除外します。",
  offlineScan: "スキャンは外部通信・依存のインストールを行いません。",
  partialNote: "一部の対象を取得できませんでした。下の警告を確認してください。",
  diagnoseScan: "このスキャンを診断",
  diagnosisTitle: "脆弱性診断",
  diagnosisSubtitle:
    "照合できた範囲の既知脆弱性と、照合できなかったパッケージを確認します。",
  latestScan: "直近のスキャンを使う",
  importedSBOM: "SBOMファイルを使う",
  sbomFile: "SPDX 2.3 JSONファイル",
  chooseSBOM: "SBOMを選択",
  startCheck: "診断を開始",
  noReportTitle: "診断結果はまだありません",
  noReportBody: "スキャン結果またはSBOMを選び、OSV.devへ照合してください。",
  noKnown:
    "照合できた範囲で既知脆弱性は検出されませんでした。安全を保証するものではありません。",
  unmatchedNote:
    "照合できない項目を安全とは判定していません。集約用mainも未照合に含まれます。",
  networkTitle: "OSV.devへ照合します",
  networkBody:
    "識別できたパッケージのエコシステム・名前・バージョンをOSV.devへ送信します。SBOM全体やローカルパスは送信しません。",
  networkProceed: "同意して開始",
  cancel: "キャンセル",
  cancelRequested: "停止処理中…",
  runningScan: "スキャン中",
  runningCheck: "診断中",
  ready: "準備完了",
  jobCompleted: "処理が完了しました",
  jobCancelled: "処理をキャンセルしました",
  previousResult:
    "表示中の結果は直近の成功結果です。今回の失敗・キャンセルは反映していません。",
  findings: "検出あり",
  unmatched: "未照合",
  allPackages: "すべて",
  matched: "照合済み",
  searchPackages: "パッケージ名・脆弱性IDで検索",
  packageName: "パッケージ名",
  version: "バージョン",
  ecosystem: "エコシステム",
  details: "詳細",
  detailTitle: "脆弱性の詳細",
  advisorySummary: "概要",
  aliases: "別名",
  noSummary: "概要の登録はありません。",
  close: "閉じる",
  source: "対象",
  completedAt: "完了日時",
  matchedPackages: "照合済みパッケージ",
  findingOccurrences: "パッケージごとの検出件数",
  settingsTitle: "設定",
  settingsSubtitle: "次のスキャン・診断に使う既定値を設定します。",
  appearance: "表示",
  language: "表示言語",
  japanese: "日本語",
  english: "English",
  theme: "テーマ",
  system: "システムに合わせる",
  light: "ライト",
  dark: "ダーク",
  scanDefaults: "スキャンの既定値",
  scanTimeout: "スキャンの制限時間（秒）",
  checkTimeout: "診断の制限時間（秒）",
  maxFileSize: "ファイルサイズ上限（MiB）",
  maxInodes: "訪問エントリ数の上限",
  saveSettings: "設定を保存",
  resetSettings: "既定値に戻す",
  settingsSaved: "設定を保存しました",
  settingsHelp:
    "設定はこのユーザーのローカルファイルに保存します。変更は次の実行から適用されます。",
  settingsCorrupt:
    "設定ファイルを読み込めなかったため、既定値で起動しました。「設定を保存」で明示的に置き換えられます。",
  privacyTitle: "ネットワークと保存",
  privacyBody:
    "定期診断と通知は設定した場合だけ実行します。診断結果・SBOM・通知履歴はこの端末に保存します。Webhook URLはOSの資格情報ストアに保存します。",
  rowsPerPage: "表示行数",
  emptyFilter: "条件に一致する項目がありません",
  loading: "読み込み中…",
  testPreview: "UIテスト用プレビュー",
  issuesCount: "警告数",
  queryProgress: "照合クエリ",
  scopeOnly:
    "件数は取得範囲内の集計です。配布物の実態や全依存を保証するものではありません。",
  noTargets:
    "入力ファイルは見つかりませんでした。対応形式と除外範囲を確認してください。",
  chooseSource: "診断対象",
  packageDetail: "パッケージの結果",
  requestFailed: "操作に失敗しました",
  busy: "処理中です。完了またはキャンセルを待ってください。",
  closed: "アプリを終了しています。",
  dialog_failed: "ファイル選択画面を開けませんでした。",
  target_required: "対象フォルダを選んでください。",
  scan_required: "先にスキャンを実行するか、SBOMファイルを選んでください。",
  scan_failed:
    "スキャンできませんでした。対象フォルダ・除外パス・アクセス権を確認してください。",
  sbom_invalid:
    "SBOMを読み込めませんでした。通常ファイルのSPDX 2.3 JSON（16 MiB以内）を指定してください。",
  check_failed:
    "OSVへの照合に失敗しました。通信状況を確認して再実行してください。",
  export_failed:
    "SBOMを保存できませんでした。既存ファイルと同名ではないか、保存先の権限を確認してください。",
  network_consent_required: "外部照合への同意が必要です。",
  settings_invalid:
    "設定値が範囲外です。制限時間1〜3600秒、サイズ1〜64 MiB、訪問数1〜1,000,000を指定してください。",
  settings_save_failed:
    "設定を保存できませんでした。保存先の権限を確認してください。",
  timeout: "制限時間を超過しました。設定で時間を変更できます。",
  cancelled: "キャンセルされました。",
  connection_failed:
    "Goとの接続に失敗しました。Wailsアプリとして起動しているか確認してください。",
  skipMissingPurl: "purlがないため識別できません",
  skipVersion: "バージョンが確定していません",
  skipConflict: "purlとバージョン情報が矛盾しています",
  skipSource: "未対応の属性または非公開ソースです",
  skipEcosystem: "未対応のエコシステムです",
  skipOther: "識別情報が不足・未対応です",
  issueVersion: "バージョンが固定されていません",
  issueSize: "ファイルサイズの上限を超えています",
  issueExcluded: "参照先が除外されています",
  issueRead: "ファイルを取得・解析できませんでした",
} as const;
export type Key = keyof typeof ja;
export const en: Record<Key, string> = {
  contact: "Contact & support",
  helpLinks: "Manual & project",
  onlineManual: "Online manual",
  github: "GitHub",
  xProfile: "X",
  openInBrowser: "Opens in your default browser.",
  external_link_failed:
    "The link could not be opened. Check your default browser and try again.",
  help: "Help",
  helpSubtitle: "Using MonaTrack and information about this app.",
  aboutApp: "About this app",
  appDescription:
    "A free, open-source application for managing local software inventories and SBOMs, and checking known OSS vulnerabilities.",
  appLicense: "Application license",
  appCopyright: "Copyright holder",
  viewAppLicense: "Read the full Apache License 2.0",
  quickStart: "Getting started",
  helpCollect:
    "Collect a folder or installed software on Windows/Linux. You can also import an SPDX 2.3 JSON SBOM from another tool.",
  helpCheck:
    "Review the target and consent to OSV.dev matching before starting diagnosis. Package names, versions and ecosystems are sent.",
  helpManage:
    "Review assets, vulnerabilities and diagnosis history. Record a reason to defer or accept a finding's risk and exclude it from actionable views and alerts.",
  helpLimits:
    "Zero findings do not guarantee safety. Review unmatched packages and collection gaps. Windows inventory is experimental; complete collection of embedded libraries is unsupported. Scheduled GUI checks use saved SBOMs: collect again after configuration changes.",
  thirdPartyHelp:
    "Dependencies retain their respective licenses. Complete license texts are bundled with this app.",
  appInfoFailed:
    "App information could not be loaded. Reopen Help to try again.",
  systemScan: "Collect installed software on this PC",
  systemScanHelp:
    "Reads Windows registration or Linux package databases offline. Embedded libraries and unmanaged software may be absent. Windows support is experimental. Save results and use the diagnosis button below for OSV matching. Scheduled checks use saved SBOMs; collect again after configuration changes.",
  system_scan_unsupported:
    "System inventory is available on Windows/Linux. Use folder scanning on this OS.",
  assets: "Assets",
  notificationConditions: "Notification conditions",
  notifyNew: "Notify new vulnerabilities",
  notifyFailure: "Notify failed diagnoses",
  notifySuccess: "Also notify successful diagnoses",
  firstDetectionPolicy:
    "All findings on the first check are new. Known findings are not repeatedly notified; definite delivery failures may retry on the next check.",
  emailSettings: "SMTP email notifications",
  emailEnabled: "Enable SMTP email notifications",
  smtpHost: "SMTP host",
  smtpPort: "SMTP port",
  smtpEncryption: "Encryption",
  smtpAuth: "SMTP authentication",
  smtpNoAuth: "No authentication (TLS relay)",
  smtpUsername: "SMTP username",
  smtpPassword: "SMTP password",
  smtpSecretHelp:
    "Passwords are saved in the OS credential store and never read back to the screen. Not required for unauthenticated relays.",
  saveSMTPPassword: "Save SMTP password",
  deleteSMTPPassword: "Delete SMTP password",
  smtpPasswordConfigured: "SMTP password registered",
  smtpPasswordMissing: "SMTP password not registered",
  smtpFrom: "Sender email address",
  smtpFromName: "Sender display name",
  smtpTo: "Recipient email addresses",
  smtpToHelp: "One address per line, without display names.",
  smtpSecurityHelp:
    "STARTTLS or TLS is required, with server certificate verification. Email includes the diagnosis target, package names and versions.",
  sendTestNotification: "Send test notification",
  testNotificationHelp:
    "Save settings first. Sends to enabled destinations in saved settings and records delivery results in history.",
  testNotificationConfirm:
    "Send a test notification to these saved destinations:",
  sendTestConfirm: "Send",
  smtp_invalid:
    "Invalid SMTP settings. Check host, port, TLS, authentication and addresses.",
  smtp_connect_failed:
    "Cannot connect to the SMTP server. Check host, port and connectivity.",
  smtp_tls_failed: "SMTP TLS negotiation or certificate verification failed.",
  smtp_auth_failed:
    "SMTP authentication failed. Check mechanism and credentials.",
  smtp_rejected: "SMTP server rejected the sender, a recipient or the message.",
  smtp_message_too_large: "Email body exceeds the size limit.",
  notification_not_configured: "No notification channel is enabled.",
  testNotificationRecord: "Test notification",

  history: "Diagnosis history",
  automationTitle: "Scheduled checks",
  automationHelp:
    "Rescan the default target and query OSV.dev while the GUI is running, including while minimized. Closing the GUI stops checks.",
  scheduleEnabled: "Enable scheduled checks",
  scheduleInterval: "Interval (minutes, 5–10080)",
  historyLimit: "Retained history entries (1–200)",
  scheduleScopeHelp:
    "Uses the default target and exclusions above. Checks pause during sleep and catch up when overdue at wake or launch. Changes to the target or exclusions create a separate comparison scope.",
  notificationsTitle: "Notifications",
  notificationsHelp:
    "Notify newly detected findings. Delivered findings are not repeated. Definite failures can retry on the next check. Ambiguous deliveries are never automatically replayed.",
  slackEnabled: "Enable Slack notifications",
  webhookLabel: "Slack Incoming Webhook URL",
  secretHelp:
    "Stored in the OS credential store, never settings JSON or SBOMs. Saving does not send a message.",
  saveSecret: "Save webhook",
  secretStatus: "Check registration",
  deleteSecret: "Delete webhook",
  secretConfigured: "Webhook registered",
  secretMissing: "Webhook not registered",
  secretSaved: "Secret saved in the OS credential store",
  desktopNotifications: "Authorize and enable Windows desktop notifications",
  scheduleConsentTitle: "Allow recurring external queries",
  scheduleConsentBody:
    "Repeatedly scan the target below and send identifiable public OSS names, versions and ecosystems to OSV.dev. Save settings to start. Enabling Slack sends finding counts and vulnerability IDs to Slack.",
  agreeSchedule: "Agree and enable",
  historyHelp:
    "Diagnosis results and SBOMs are saved on this device. Select a timestamp to inspect changes and delivery status.",
  refreshHistory: "Reload history",
  findingNew: "New",
  findingKnown: "Known",
  findingResolved: "Resolved",
  findingUnverified: "Unverified",
  notificationSent: "Accepted by service",
  notificationUnknown: "Unknown / no automatic retry",
  notificationNone: "No notification",
  scheduledCheck: "Scheduled",
  manualCheck: "Manual",
  historyEmpty: "No diagnosis history yet",
  historyDetail: "Diagnosis history details",
  historyDiffHelp:
    "Compared with the previous successful check of the same scope. Missing packages, unmatched copies and partial scans remain unverified. Resolved means the current query returned no finding; it does not guarantee safety.",
  vulnerabilityID: "Vulnerability ID",
  scheduleActive: "Scheduled checks enabled",
  nextDue: "Next due",
  scheduleSuspended: "Sleeping",
  notificationProblem: "Diagnosis saved; notification incomplete",
  history_load_failed:
    "Cannot read history. Check corruption and permissions. Checks are paused to protect history.",
  history_save_failed: "Cannot save history. Check storage and permissions.",
  history_not_found: "History entry or SBOM not found.",
  history_full:
    "History storage limit reached. Back up and maintain the stored data.",
  notification_history_failed:
    "Cannot save notification history. Sending stopped to prevent duplicates.",
  schedule_consent_required:
    "Scheduled checks require an absolute target path and consent to external queries.",
  webhook_invalid: "Enter an official HTTPS Slack Incoming Webhook URL.",
  secret_unavailable:
    "OS credential store unavailable. Linux requires Secret Service and an unlocked keyring.",
  notification_unavailable:
    "Desktop notifications unavailable. Check OS permissions and notification services.",
  notification_permission_required: "OS notification permission is required.",
  notification_network_uncertain:
    "Connection interrupted; delivery outcome unknown. No automatic retry.",
  notification_delivery_uncertain:
    "Delivery could not be confirmed. No automatic retry.",
  notification_rejected:
    "Slack rejected the notification. Check webhook settings.",

  licenses: "Open-source licenses",
  brandSubtitle: "SBOM & OSS SECURITY",
  noMatched: "No packages could be matched. Diagnosis is incomplete.",
  dashboard: "Dashboard",
  scan: "Folder scan",
  diagnosis: "Vulnerability check",
  settings: "Settings",
  workspace: "Workspace",
  overviewTitle: "Understand your software inventory.",
  overviewSubtitle: "Scan a folder, then check for known vulnerabilities.",
  newScan: "New scan",
  packageCount: "Collected packages",
  uniqueCount: "Unique package identities",
  findingCount: "Actionable vulnerability IDs",
  unmatchedCount: "Unmatched packages",
  noData: "Not run",
  recentScan: "Latest scan",
  recentCheck: "Latest check",
  noScanTitle: "Start with a folder",
  noScanBody:
    "Collect software inventory from Go, npm and Python dependency files.",
  folderScope:
    "Folder dependency files are supported. Full PC inventory is planned.",
  scanTitle: "Scan a folder",
  scanSubtitle: "Choose your scope and generate an SPDX 2.3 JSON SBOM.",
  targetFolder: "Target folder",
  chooseFolder: "Choose folder",
  targetHelp: "Explicitly select the folder to scan.",
  exclusions: "Excluded directories",
  exclusionHelp:
    "One path per line, relative to the target. Existing directories only. Example: local/publication",
  startScan: "Start scan",
  scanAndCheck: "Scan and check",
  autoCheck: "Check with OSV.dev after scanning",
  exportSBOM: "Save SBOM",
  exportHelp: "Existing files are never replaced. Choose a new filename.",
  exported: "SBOM saved",
  targetSummary: "Inventory by input file",
  inputFile: "Input file",
  extractor: "Extractor",
  packages: "Packages",
  unique: "Unique",
  warnings: "Warnings",
  status: "Status",
  complete: "Complete",
  partial: "Partial",
  scanIssues: "Items not collected",
  reason: "Reason",
  scopeCard: "Collection scope",
  supportedFiles: "go.mod / package-lock.json / requirements txt files",
  excludedDefault: ".git, node_modules and symlinks are excluded by default.",
  offlineScan: "Scanning does not access the network or install dependencies.",
  partialNote:
    "Some inventory could not be collected. Review the warnings below.",
  diagnoseScan: "Check this scan",
  diagnosisTitle: "Vulnerability check",
  diagnosisSubtitle:
    "Review known vulnerabilities and packages that could not be matched.",
  latestScan: "Use latest scan",
  importedSBOM: "Use an SBOM file",
  sbomFile: "SPDX 2.3 JSON file",
  chooseSBOM: "Choose SBOM",
  startCheck: "Start check",
  noReportTitle: "No check results yet",
  noReportBody: "Choose a scan or SBOM and query OSV.dev.",
  noKnown:
    "No known vulnerabilities were detected within the matched scope. This does not guarantee safety.",
  unmatchedNote:
    "Unmatched items are not considered safe. The aggregate main package is also unmatched.",
  networkTitle: "Query OSV.dev",
  networkBody:
    "Identified package ecosystems, names and versions will be sent to OSV.dev. The complete SBOM and local paths are not sent.",
  networkProceed: "Agree and start",
  cancel: "Cancel",
  cancelRequested: "Stopping…",
  runningScan: "Scanning",
  runningCheck: "Checking",
  ready: "Ready",
  jobCompleted: "Operation completed",
  jobCancelled: "Operation cancelled",
  previousResult:
    "Showing the latest successful result. The failed or cancelled operation has not replaced it.",
  findings: "With findings",
  unmatched: "Unmatched",
  allPackages: "All",
  matched: "Matched",
  searchPackages: "Search packages or vulnerability IDs",
  packageName: "Package",
  version: "Version",
  ecosystem: "Ecosystem",
  details: "Details",
  detailTitle: "Vulnerability details",
  advisorySummary: "Summary",
  aliases: "Aliases",
  noSummary: "No summary is available.",
  close: "Close",
  source: "Source",
  completedAt: "Completed at",
  matchedPackages: "Matched packages",
  findingOccurrences: "Findings per package",
  settingsTitle: "Settings",
  settingsSubtitle: "Set defaults for the next scan or check.",
  appearance: "Appearance",
  language: "Language",
  japanese: "日本語",
  english: "English",
  theme: "Theme",
  system: "Use system setting",
  light: "Light",
  dark: "Dark",
  scanDefaults: "Scan defaults",
  scanTimeout: "Scan timeout (seconds)",
  checkTimeout: "Check timeout (seconds)",
  maxFileSize: "Maximum file size (MiB)",
  maxInodes: "Maximum visited entries",
  saveSettings: "Save settings",
  resetSettings: "Reset defaults",
  settingsSaved: "Settings saved",
  settingsHelp:
    "Settings are saved locally for this user. Changes apply to the next operation.",
  settingsCorrupt:
    "Settings could not be loaded. Defaults are in use. Save settings to explicitly replace the file.",
  privacyTitle: "Network and storage",
  privacyBody:
    "Scheduled checks and notifications require opt-in. Results, SBOM snapshots and notification history are saved on this device. Webhook URLs are kept in the OS credential store.",
  rowsPerPage: "Rows per page",
  emptyFilter: "No items match your filter",
  loading: "Loading…",
  testPreview: "UI test preview",
  issuesCount: "Warnings",
  queryProgress: "Queries",
  scopeOnly:
    "Counts describe the collected scope, not the complete contents of a distribution or dependency tree.",
  noTargets: "No input files found. Check supported formats and exclusions.",
  chooseSource: "Check source",
  packageDetail: "Package result",
  requestFailed: "Operation failed",
  busy: "An operation is in progress. Wait for it or cancel it.",
  closed: "The application is closing.",
  dialog_failed: "The file dialog could not be opened.",
  target_required: "Choose a target folder.",
  scan_required: "Run a scan first or choose an SBOM file.",
  scan_failed:
    "Could not scan. Check the target, exclusion paths and access permissions.",
  sbom_invalid:
    "Could not read the SBOM. Choose a regular SPDX 2.3 JSON file, up to 16 MiB.",
  check_failed: "OSV query failed. Check your connection and try again.",
  export_failed:
    "Could not save the SBOM. Check permissions and choose a filename that does not already exist.",
  network_consent_required: "Consent is required for external queries.",
  settings_invalid:
    "Invalid settings. Timeouts: 1–3600 seconds; size: 1–64 MiB; entries: 1–1,000,000.",
  settings_save_failed: "Could not save settings. Check directory permissions.",
  timeout: "The operation timed out. You can increase the limit in settings.",
  cancelled: "Cancelled.",
  connection_failed:
    "Could not connect to Go. Launch the Wails desktop application.",
  skipMissingPurl: "No purl to identify this package",
  skipVersion: "Version is not known",
  skipConflict: "Conflicting purl and version information",
  skipSource: "Unsupported qualifier or non-public source",
  skipEcosystem: "Unsupported ecosystem",
  skipOther: "Missing or unsupported package identity",
  issueVersion: "Version is not pinned",
  issueSize: "File size limit exceeded",
  issueExcluded: "Referenced path is excluded",
  issueRead: "Could not read or parse this file",
};
export function translator(language: string) {
  const dict = language === "en" ? en : ja;
  return (key: Key) => dict[key];
}
export function reasonKey(reason: string): Key {
  if (reason.includes("missing purl")) return "skipMissingPurl";
  if (reason.includes("missing package version")) return "skipVersion";
  if (reason.includes("conflict")) return "skipConflict";
  if (reason.includes("qualifier") || reason.includes("non-public"))
    return "skipSource";
  if (reason.includes("ecosystem")) return "skipEcosystem";
  if (reason.includes("exact pinned")) return "issueVersion";
  if (reason.includes("size limit")) return "issueSize";
  if (reason.includes("excluded")) return "issueExcluded";
  if (
    reason.includes("parse") ||
    reason.includes("access") ||
    reason.includes("open") ||
    reason.includes("stat")
  )
    return "issueRead";
  return "skipOther";
}
export function errorKey(error: unknown): Key {
  const raw = error instanceof Error ? error.message : String(error);
  for (const key of [
    "system_scan_unsupported",
    "smtp_invalid",
    "smtp_connect_failed",
    "smtp_tls_failed",
    "smtp_auth_failed",
    "smtp_rejected",
    "smtp_message_too_large",
    "notification_not_configured",

    "history_load_failed",
    "history_save_failed",
    "history_not_found",
    "history_full",
    "notification_history_failed",
    "schedule_consent_required",
    "webhook_invalid",
    "secret_unavailable",
    "notification_unavailable",
    "notification_permission_required",
    "notification_network_uncertain",
    "notification_delivery_uncertain",
    "notification_rejected",

    "busy",
    "closed",
    "dialog_failed",
    "target_required",
    "scan_required",
    "scan_failed",
    "sbom_invalid",
    "check_failed",
    "export_failed",
    "network_consent_required",
    "settings_invalid",
    "settings_save_failed",
    "timeout",
    "cancelled",
  ] as const) {
    if (raw.includes(key)) return key;
  }
  return "requestFailed";
}
