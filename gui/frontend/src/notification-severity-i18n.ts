// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
export const notificationSeverityCopy = (language: string) =>
  language === "ja"
    ? {
        slack: "Slack通知の重大度",
        email: "メール通知の重大度",
        help: "通知する脆弱性のカテゴリを選択します。診断成功・診断失敗・テスト通知には適用せず、それぞれの既存条件で制御します。",
        criticalOnly: "緊急のみ（9.0以上）",
        highAndAbove: "7.0以上（重要 / High）",
        mediumAndAbove: "4.0以上（警告 / Medium）",
        defaults: "0.1以上（既定）",
        clear: "すべて解除",
        unknown: "CVSS情報なしも通知する",
        unknownHelp:
          "既定は0.1以上だけを通知します。CVSS情報なし（未提供・不正・未対応）は0.0とは別で、既定では通知しません。",
        historyHelp:
          "設定を緩めても既知の検出はまとめて再通知しません。保留・リスク受容による通知除外も維持します。",
      }
    : {
        slack: "Slack notification severity",
        email: "Email notification severity",
        help: "Select vulnerability categories to notify. Success, failure and test notifications use their existing conditions and are not filtered by severity.",
        criticalOnly: "Critical only (9.0+)",
        highAndAbove: "7.0+ (High)",
        mediumAndAbove: "4.0+ (Medium)",
        defaults: "0.1 and above (default)",
        clear: "Clear all",
        unknown: "Also notify findings without CVSS data",
        unknownHelp:
          "By default only scores of 0.1 or higher are notified. Missing, invalid or unsupported CVSS data is separate from 0.0 and excluded by default.",
        historyHelp:
          "Broadening the filter does not resend all known findings. Deferred and accepted-risk findings remain excluded.",
      };
