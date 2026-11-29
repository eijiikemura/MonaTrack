#!/usr/bin/env python3
# Copyright 2026 eiji ikemura
# SPDX-License-Identifier: Apache-2.0
"""Create a bundled GUI notice from pinned Go modules and npm production packages.
Run after go mod download and npm ci. No network access or package code execution.
"""
import json
import os
from pathlib import Path
import subprocess
import re

ROOT=Path(__file__).resolve().parents[1]
GUI=ROOT/'gui'
modules={}
for goos,arch in [('darwin','arm64'),('windows','amd64'),('linux','amd64'),('linux','arm64')]:
 data=subprocess.check_output(['go','list','-deps','-tags','purego','-json','.'],cwd=GUI,env=dict(os.environ,GOOS=goos,GOARCH=arch,CGO_ENABLED='0'),text=True)
 decoder=json.JSONDecoder()
 while data.strip():
  obj,end=decoder.raw_decode(data);data=data[end:].lstrip();mod=obj.get('Module',{})
  if mod.get('Version') and not mod.get('Replace'):modules[mod['Path']]=mod

def notices(source):
 return sorted(p for p in source.rglob('*') if p.is_file() and p.name.lower().startswith(('license','copying','notice','patents')) and p.suffix.lower() not in ('.go','.json','.yaml','.yml','.ts','.js','.mjs','.map'))

def classify(text):
 if "This project is covered by two different licenses: MIT and Apache." in text:
  return "Apache-2.0 AND MIT"
 if 'GPL-2.0-or-later' in text and 'Apache' in text:return 'Apache-2.0 (Apache option selected)'
 if 'Apache License' in text and 'Version 2.0' in text:return 'Apache-2.0'
 if 'Permission is hereby granted, free of charge' in text:return 'MIT'
 if 'ISC License' in text:return 'ISC'
 if 'Redistribution and use in source and binary forms' in text:return 'BSD-3-Clause' if re.search(r'Neither|neither',text) else 'BSD-2-Clause'
 raise RuntimeError('Unknown code license: manual review required')

chunks=['MonaTrack GUI third-party notices\nApache License 2.0 applies to MonaTrack code. Third-party code retains its own licenses.\nSPDX tools-golang: the Apache-2.0 option is selected. Documentation licenses apply to their respective documentation.\n']
chunks.append('\n===== MonaTrack / Apache License 2.0 =====\n'+(ROOT/'LICENSE').read_text())
rows=[]
for name,mod in sorted(modules.items()):
 source=Path(mod['Dir']);files=notices(source)
 roots=[p for p in files if p.parent==source and p.name.lower() in ('license','license.txt','license.md','license.code','license.mit')]
 if not roots:raise RuntimeError(f'No code license for {name}')
 license_name=classify('\n'.join(p.read_text(errors='replace') for p in roots))
 rows.append((name,mod['Version'],license_name))
 chunks.append(f'\n\n===== Go module: {name} {mod["Version"]} / {license_name} =====\n')
 for p in files:chunks.append(f'\n--- {p.relative_to(source)} ---\n'+p.read_text(errors='replace'))

gui_go_count=len(rows)
lock=json.loads((GUI/'frontend/package-lock.json').read_text())
for rel,info in sorted(lock['packages'].items()):
 if not rel or info.get('dev') or info.get('link'):continue
 source=GUI/'frontend'/rel
 if not source.exists():continue  # optional packages for other build hosts
 package=json.loads((source/'package.json').read_text());name=package['name'];version=package['version'];license_name=package.get('license','UNKNOWN')
 files=[p for p in notices(source) if 'node_modules' not in p.relative_to(source).parts]
 if not files:
  if name=='@wailsio/runtime' and version=='3.1.0' and license_name=='MIT':
   # The npm tarball omits LICENSE; use the matching official repository license.
   files=[Path(modules['github.com/wailsapp/wails/v3']['Dir'])/'LICENSE']
  else:raise RuntimeError(f'No bundled license for {name}')
 if license_name not in ('MIT','Apache-2.0','BSD-2-Clause','BSD-3-Clause','ISC'):
  raise RuntimeError(f'Manual license review required for {name}: {license_name}')
 rows.append((name,version,license_name))
 chunks.append(f'\n\n===== npm package: {name} {version} / {license_name} =====\n')
 for p in files:chunks.append(f'\n--- {p.name} ---\n'+p.read_text(errors='replace'))

# Include the toolchain notices in the embedded distribution too.
goroot=Path(subprocess.check_output(['go','env','GOROOT'],text=True).strip())
for name in ('LICENSE','PATENTS'):
 source=next((p for p in (goroot/name,goroot.parent/name) if p.is_file()),None)
 if source is None:raise RuntimeError(f'Missing Go toolchain notice: {name}')
 chunks.append(f'\n\n===== Go toolchain {name} =====\n'+source.read_text())
(GUI/'frontend/public/licenses.txt').write_text('\n'.join(chunks))
header=f'''# GUI third-party notices

Go production modules: {gui_go_count}; npm production packages: {len(rows)-gui_go_count}.
The complete texts are bundled in `frontend/public/licenses.txt` and the app's Help license viewer.
Generated with `python3 scripts/update-gui-licenses.py` after GUI `go mod tidy` and `npm ci`.
No development/test npm dependencies are included. The npm Wails runtime uses the matching v3.1.0 repository MIT text because its tarball omits LICENSE.

| Dependency | Version | License |
| --- | --- | --- |
'''
(GUI/'THIRD_PARTY_NOTICES.md').write_text(header+'\n'.join(f'| {name} | {version} | {license_name} |' for name,version,license_name in rows)+'\n')
print(f'Collected {gui_go_count} Go modules and {len(rows)-gui_go_count} npm production packages')
