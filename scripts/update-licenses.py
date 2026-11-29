#!/usr/bin/env python3
# Copyright 2026 eiji ikemura
# SPDX-License-Identifier: Apache-2.0
"""Collect notices from the dependency source trees used by supported CLI builds.
Run with the same GOMODCACHE as go mod download; no packages are executed.
"""
import json
import os
from pathlib import Path
import re
import shutil
import subprocess

ROOT = Path(__file__).resolve().parents[1]
modules = {}
for goos, arch in [('darwin', 'arm64'), ('windows', 'amd64'), ('linux', 'amd64'), ('linux', 'arm64')]:
    env = dict(os.environ, GOOS=goos, GOARCH=arch, CGO_ENABLED='0')
    data = subprocess.check_output(['go', 'list', '-deps', '-json', './cmd/monatrack'], cwd=ROOT, env=env, text=True)
    decoder = json.JSONDecoder()
    while data.strip():
        obj, end = decoder.raw_decode(data)
        data = data[end:].lstrip()
        mod = obj.get('Module', {})
        if mod.get('Version'):
            modules[mod['Path']] = mod


def classify(text):
    if "This project is covered by two different licenses: MIT and Apache." in text:
        return "Apache-2.0 AND MIT"
    if 'GPL-2.0-or-later' in text and 'Apache' in text:
        return 'Apache-2.0 (dual-license Apache option selected)'
    if 'Apache License' in text and 'Version 2.0' in text:
        return 'Apache-2.0'
    if 'Permission is hereby granted, free of charge' in text:
        return 'MIT'
    if 'ISC License' in text:
        return 'ISC'
    if 'Redistribution and use in source and binary forms' in text:
        if re.search(r'Neither|neither', text):
            return 'BSD-3-Clause'
        return 'BSD-2-Clause'
    raise RuntimeError('Unrecognized license: manual review required')


rows = []
for name, mod in sorted(modules.items()):
    source = Path(mod['Dir'])
    licenses = [p for p in source.iterdir() if p.is_file() and p.name.lower() in ('license', 'license.txt', 'license.md', 'license.code', 'license.mit')]
    if not licenses:
        raise RuntimeError(f'No root code license found: {name}')
    kind = classify('\n'.join(p.read_text() for p in licenses))
    dest = ROOT / 'third_party' / 'licenses' / re.sub(r'[^A-Za-z0-9._-]', '_', name)
    dest.mkdir(parents=True, exist_ok=True)
    # Keep supplemental component licenses, notices and patent grants too.
    # Documentation licenses are retained verbatim but do not relicense our code.
    for p in source.rglob('*'):
        if p.is_file() and p.name.lower().startswith(('license', 'copying', 'notice', 'patents')) and p.suffix not in ('.go', '.json', '.yaml', '.yml'):
            target = dest / p.relative_to(source)
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(p, target)
    rows.append(f'| {name} | {mod["Version"]} | {kind} | [License]({dest.relative_to(ROOT).as_posix()}) |')

header = '''# Third-party notices

Phase 2 CLIがmacOS開発機・Windows amd64・Linux amd64/arm64で参照するproductionモジュールの一覧。
`go list -deps -json`を各ターゲットで取得し、公式モジュールソースのライセンス本文を同梱。
Apache/MIT/BSD/ISC条件で利用する。SPDX tools-golangはApache側を選択する。
補助ライブラリの副次ライセンス・NOTICE・PATENTSも各ディレクトリに保持する。
同梱ライセンスのCC文書用条項等は各依存の対象ファイルにのみ適用される。

再生成: `python3 scripts/update-licenses.py`。新規/不明なライセンスはスクリプトの結果も手動確認する。
Goバイナリ配布時には、使用したGo toolchainのLICENSE/PATENTSも同梱すること。
テスト専用依存はこの一覧に含めない。GUI導入時は一覧を更新する。

| Module | Version | Code license | Bundled text |
| --- | --- | --- | --- |
'''
(ROOT / 'THIRD_PARTY_NOTICES.md').write_text(header + '\n'.join(rows) + '\n')
print(f'Collected notices for {len(rows)} production modules')
