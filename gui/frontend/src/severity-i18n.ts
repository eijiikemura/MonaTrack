// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
export const severityCopy = (language: string) =>
  language === "ja"
    ? {
        title: "CVSS基本スコア",
        maximum: "最大CVSS基本スコア",
        legend: "CVSSスコアの見方",
        source: "評価元",
        vector: "元のベクター",
        all: "すべての評価",
        unknown: "情報なし",
        invalid: "未提供・無効・未対応の評価は0点として扱いません。",
        policy:
          "各脆弱性は最新版のCVSSを優先し、同じ版では最大値を表示します。色はCVSSの深刻度です。実際の対応優先度は利用状況も含めて判断してください。",
        noneNote:
          "0.0はCVSS上の深刻度なしを意味し、安全や脆弱性の解消を保証しません。",
        noFindings: "表示対象の脆弱性なし",
        missing: "ほかの項目にCVSS情報なし",
        invalidMetric: "計算できない評価",
        sourceMissing: "評価元の情報なし",
        base: "基本スコア（Base）",
        levels: {
          critical: ["緊急 / Critical", "早急な対応が必要"],
          high: ["重要 / High", "優先度の高い対応が必要"],
          medium: ["警告 / Medium", "状況に応じて計画的に対応"],
          low: ["注意 / Low", "影響は限定的だが確認が望ましい"],
          none: ["なし / None", "脆弱性による深刻度なし"],
          unknown: ["情報なし", "スコアは評価できていません"],
        },
      }
    : {
        title: "CVSS base score",
        maximum: "Highest CVSS base score",
        legend: "Understanding CVSS scores",
        source: "Assessment source",
        vector: "Original vector",
        all: "All assessments",
        unknown: "Unavailable",
        invalid:
          "Missing, invalid or unsupported assessments are not treated as zero.",
        policy:
          "For each vulnerability, the latest CVSS version takes precedence; the highest score is used within that version. Colors indicate CVSS severity. Consider your deployment when prioritizing remediation.",
        noneNote:
          "0.0 means no CVSS severity; it does not guarantee safety or resolution.",
        noFindings: "No visible vulnerabilities",
        missing: "Other findings have no CVSS data",
        invalidMetric: "Assessment could not be calculated",
        sourceMissing: "Assessment source unavailable",
        base: "Base score",
        levels: {
          critical: ["Critical", "Prompt remediation required"],
          high: ["High", "High-priority remediation required"],
          medium: ["Medium", "Plan remediation according to your situation"],
          low: ["Low", "Limited impact; review recommended"],
          none: ["None", "No CVSS severity"],
          unknown: ["Unavailable", "The score has not been assessed"],
        },
      };
