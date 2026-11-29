// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,existsSync} from 'node:fs';
import {siteConfig,sitePath,SITE} from '../src/site.mjs';
import {groups} from '../src/navigation.mjs';
test('Pages metadata supports project paths, custom domains and exact repository casing',()=>{
 const c=siteConfig({GITHUB_REPOSITORY:'eijiikemura/MonaTrack',PUBLIC_SITE_URL:'https://eijiikemura.github.io/MonaTrack',PUBLIC_BASE_PATH:'/MonaTrack'});
 assert.equal(c.base,'/MonaTrack');assert.equal(c.origin,'https://eijiikemura.github.io');assert.equal(c.repository,'https://github.com/eijiikemura/MonaTrack');
 assert.equal(siteConfig({PUBLIC_SITE_URL:'https://docs.example.com/',PUBLIC_BASE_PATH:''}).base,'/');
 assert.throws(()=>siteConfig({PUBLIC_REPOSITORY_URL:'javascript:alert(1)'}));
 assert.throws(()=>siteConfig({PUBLIC_BASE_PATH:'/../private'}));
 assert.ok(sitePath('ja','features/triage').startsWith(SITE.base.replace(/\/$/,'')+'/ja/'));
});
test('every categorized guide has real Japanese and English content without fallback',()=>{
 const all=groups.flatMap(g=>g.pages.map(([slug])=>slug));assert.equal(new Set(all).size,all.length);
 for(const slug of all)for(const locale of ['','ja/']){
  const p=`src/content/docs/${locale}${slug}.md`;assert.ok(existsSync(p),p);
  const text=readFileSync(p,'utf8');assert.match(text,/^---\ntitle:/);assert.ok(text.length>800,`Detailed content required: ${p}`);assert.doesNotMatch(text,/@doc\/|@asset\/|TODO|Coming soon/);
 }
});
test('download examples and branding mirror the actual application files',()=>{
 for(const [local,source] of [['public/icon.svg','../gui/build/appicon.svg'],['public/LICENSE.txt','../LICENSE'],['public/config.example.yaml','../examples/config.yaml'],['public/sample.spdx.json','../sample.spdx.json']])assert.equal(readFileSync(local,'utf8'),readFileSync(source,'utf8'));
});

test('contact pages and app share support routing and privacy policy',()=>{
 const data=JSON.parse(readFileSync('../shared/contact.json','utf8'));
 for(const locale of ['en','ja']){
  const c=data[locale];assert.deepEqual(c.channels.map(v=>v.id),['issues','discussions','security','x']);
  const htmlSource=readFileSync(`src/content/docs/${locale==='ja'?'ja/':''}start/contact.md`,'utf8');
  for(const channel of c.channels){assert.ok(htmlSource.includes(channel.url));for(const text of channel.body)assert.ok(htmlSource.includes(text));}
  assert.ok(htmlSource.includes(c.support));assert.ok(htmlSource.includes(c.channels[3].emphasis));
 }
 assert.equal(data.en.channels[0].url,'https://github.com/eijiikemura/MonaTrack/issues');
 assert.equal(data.en.channels[1].url,'https://github.com/eijiikemura/MonaTrack/discussions');
 assert.equal(data.en.channels[2].url,'https://github.com/eijiikemura/MonaTrack/security');
 assert.equal(data.en.channels[3].url,'https://x.com/eijiikemura');
});
