# README demo GIFs / README用デモGIF

Copyright 2026 eiji ikemura · SPDX-License-Identifier: Apache-2.0

- `monatrack-demo-ja.gif`: Japanese UI and captions / 日本語UI・字幕
- `monatrack-demo-en.gif`: English UI and captions / 英語UI・字幕

Both are approximately 23-second, 1024 × 706, infinitely looping GIFs. Each is smaller than 1 MiB. They use the actual development frontend with the existing **mock backend**. They show sample data, not a real scan or advisory result. No OSV.dev, SMTP or Slack request is sent. The ending shows a CLI example without executing it. These demonstrations include the v0.5.3 features described in the root READMEs, captured from the development UI.

両方とも約23秒・1024 × 706の無限ループGIFです。実UIのe2eモードとサンプルデータを使っており、実際の端末・脆弱性を診断した結果ではありません。収集対象は `/test/project` 等の架空のパスで、個人のファイルや秘密情報は使用しません。

## Regenerate / 再生成

Requirements: Node.js/npm, the existing frontend dependencies, Chrome, and FFmpeg. No new npm dependencies are required. The script starts and stops its own loopback-only Vite server on port **9247**. It refuses external HTTP requests and aborts if any are attempted. Keep that port available.

```sh
cd gui/frontend
npm ci
cd ../..
MONATRACK_CHROME_PATH='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' \
  node scripts/generate-readme-demo.mjs
```

Set `MONATRACK_CHROME_PATH` to an installed Chrome/Chromium executable on other hosts. The Mac path above is the default. FFmpeg must be on PATH, or specify `MONATRACK_FFMPEG=/absolute/path/to/ffmpeg`.

The script saves intermediate PNGs, timing lists and metadata under ignored `bin/readme-demo/{ja,en}/`. Only the final GIFs in this directory are intended for Git tracking. It overwrites these two GIFs on regeneration. GIF timing is quantized by the encoder, so actual media duration may differ slightly from the sum recorded in the intermediate metadata.

編集対象は `scripts/generate-readme-demo.mjs` です。アプリ本体やテスト用APIの仕様をデモのために変更しないでください。READMEの言語と表示GIFを対応させ、変更時にはフレーム・字幕とGIFの再生を確認してください。
