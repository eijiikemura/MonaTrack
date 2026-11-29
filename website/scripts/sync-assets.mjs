// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import {readFileSync,writeFileSync,copyFileSync,statSync,readdirSync} from 'node:fs';
for(const [source,target] of [['../gui/build/appicon.svg','public/icon.svg'],['../gui/build/appicon.svg','src/assets/icon.svg'],['../LICENSE','public/LICENSE.txt'],['../examples/config.yaml','public/config.example.yaml'],['../sample.spdx.json','public/sample.spdx.json']])copyFileSync(source,target);
const projects=[['Astro','astro'],['Starlight','@astrojs/starlight'],['Pagefind (including default UI)','pagefind']];
const chunks=['Website dependency notices. MonaTrack content: Copyright 2026 eiji ikemura / Apache-2.0. Third-party copyright and license terms are preserved below.'];
for(const [label,pkg] of projects){const data=JSON.parse(readFileSync(`node_modules/${pkg}/package.json`,'utf8'));const path=`node_modules/${pkg}/LICENSE`;const texts=statSync(path).isDirectory()?readdirSync(path).sort().map(name=>readFileSync(path+'/'+name,'utf8')).join('\n'):readFileSync(path,'utf8');chunks.push(`\n===== ${label} ${data.version} =====\n`+texts)}
writeFileSync('public/website-notices.txt',chunks.join('\n'));

// One contact policy drives both the native Help UI and localized website pages.
const contact = JSON.parse(readFileSync('../shared/contact.json','utf8'));
for(const lang of ['en','ja']){
 const c=contact[lang];
 const sections=c.channels.map(channel=>`## ${channel.title}\n\n${channel.body.map((text,i)=>text+(i===0&&channel.emphasis?'\n\n**'+channel.emphasis+'**':'')).join('\n\n')}\n\n[${channel.label}](${channel.url})`).join('\n\n');
 const body=`${c.intro}\n\n${sections}\n\n## ${c.reportTitle}\n\n${c.report.join('\n\n')}\n\n## ${c.privacyTitle}\n\n${c.privacy.join('\n\n')}\n\n[${c.privacyLink}](../../reference/privacy/)\n\n## ${c.supportTitle}\n\n${c.support}\n`;
 writeFileSync(`src/content/docs/${lang==='ja'?'ja/':''}start/contact.md`,`---\ntitle: ${JSON.stringify(c.title)}\ndescription: ${JSON.stringify(c.intro)}\n---\n<!-- Copyright 2026 eiji ikemura / SPDX-License-Identifier: Apache-2.0 -->\n<!-- Generated from shared/contact.json by scripts/sync-assets.mjs. -->\n\n${body}`);
}
