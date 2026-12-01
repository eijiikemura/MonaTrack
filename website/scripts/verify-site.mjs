// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { readFileSync, readdirSync, existsSync, statSync } from 'node:fs';
import { resolve, relative, join, extname } from 'node:path';
import { SITE, sitePath } from '../src/site.mjs';
import { groups } from '../src/navigation.mjs';
const root=resolve('dist');
function files(dir){return readdirSync(dir,{withFileTypes:true}).flatMap(e=>e.isDirectory()?files(join(dir,e.name)):[join(dir,e.name)])}
const html=files(root).filter(p=>p.endsWith('.html'));const errors=[];const ids=new Map();
function anchors(file){if(!ids.has(file))ids.set(file,new Set([...readFileSync(file,'utf8').matchAll(/\bid="([^"]+)"/g)].map(m=>m[1])));return ids.get(file)}
const base=SITE.base.replace(/\/$/,'');
for(const file of html){
 const text=readFileSync(file,'utf8');
 // Google's ownership file is a plain-text .html asset, not a site page.
 const relativeFile=relative(root,file);
 if(/^google[a-f0-9]{16}\.html$/.test(relativeFile)){
  if(text.trim()!==`google-site-verification: ${relativeFile}`)errors.push(`Invalid Google verification asset: ${relativeFile}`);
  continue;
 }
 const current=SITE.origin+base+'/'+relative(root,file).replace(/index\.html$/,'');
 for(const match of text.matchAll(/\b(?:href|src)=(['"])(.*?)\1/g)){
  const value=match[2].replace(/&amp;/g,'&');if(!value||/^(data:|mailto:|tel:)/i.test(value))continue;
  if(/^javascript:/i.test(value)){errors.push(`JavaScript URL: ${file}`);continue}
  let u;try{u=new URL(value,current)}catch{errors.push(`Invalid URL ${value} in ${file}`);continue}
  if(u.origin!==SITE.origin)continue;
  if(base && u.pathname!==base && !u.pathname.startsWith(base+'/')){errors.push(`Escapes Pages base: ${u.pathname} in ${file}`);continue}
  let target=resolve(root,decodeURIComponent(u.pathname.slice(base.length)).replace(/^\//,''));
  if(!target.startsWith(root+'/') && target!==root){errors.push(`Unsafe path ${value}`);continue}
  if(existsSync(target)&&statSync(target).isDirectory())target=join(target,'index.html');
  if(!existsSync(target)){errors.push(`Missing ${value} in ${relative(root,file)}`);continue}
  if(u.hash && extname(target)==='.html' && !anchors(target).has(decodeURIComponent(u.hash.slice(1))))errors.push(`Missing anchor ${value} in ${relative(root,file)}`);
 }
 const gtmURL='https://www.googletagmanager.com/gtm.js?id=GTM-PL63ZXNG';
 const loaders=[...text.matchAll(/<script\b([^>]*)>/g)].filter(m=>m[1].includes(`src="${gtmURL}"`));
 if(loaders.length!==1 || !/\basync(?:\s|=|$)/.test(loaders[0]?.[1]||''))errors.push(`Missing or duplicate async GTM loader: ${file}`);
 const initialization=text.indexOf('window.dataLayer = window.dataLayer || []');
 if(initialization<0 || initialization>text.indexOf(gtmURL) || !text.includes("event: 'gtm.js'"))errors.push(`GTM initialization order: ${file}`);
 // The user-approved container is the sole Google script exception.
 if(/googletagmanager\.com|fonts\.googleapis\.com/.test(text.replaceAll(gtmURL,'')))errors.push(`Unexpected external service: ${file}`);
}
for(const locale of ['en','ja'])for(const slug of ['',...groups.flatMap(g=>g.pages.map(([s])=>s))]){
 const path=sitePath(locale,slug).slice(base.length).replace(/^\//,'');
 if(!existsSync(join(root,path,'index.html')))errors.push(`Missing locale page: ${locale}/${slug}`);
}
if(!existsSync(join(root,'pagefind/pagefind.js')))errors.push('Search index missing');
const sitemapFile=join(root,'sitemap.xml');
if(!existsSync(sitemapFile))errors.push('Sitemap missing');
else {
 const sitemap=readFileSync(sitemapFile,'utf8');
 const entries=[...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map(m=>m[1]);
 const expected=['en','ja'].flatMap(locale=>['',...groups.flatMap(g=>g.pages.map(([slug])=>slug))].map(slug=>new URL(sitePath(locale,slug),SITE.origin).href));
 if(!sitemap.startsWith('<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n') || !sitemap.endsWith('\n</urlset>\n'))errors.push('Invalid standalone sitemap format');
 if(new Set(entries).size!==entries.length)errors.push('Duplicate sitemap URL');
 if(JSON.stringify([...entries].sort())!==JSON.stringify([...expected].sort()))errors.push('Standalone sitemap does not match all localized pages');
 // Only the minimal url/loc entries are accepted; no index or alternate extensions.
 const body=sitemap.split('\n').slice(2,-2).join('\n');
 if(body!==entries.map(location=>`  <url>\n    <loc>${location}</loc>\n  </url>`).join('\n'))errors.push('Unexpected content in standalone sitemap');
 for(const entry of entries){
  const url=new URL(entry);
  const relativePath=url.pathname.slice(base.length).replace(/^\//,'');
  if(!existsSync(join(root,relativePath,'index.html')))errors.push(`Missing sitemap page: ${entry}`);
 }
 console.log(`Verified standalone sitemap.xml: ${entries.length} canonical URLs without child sitemaps.`);
}
if(errors.length){console.error(errors.join('\n'));process.exit(1)}
console.log(`Verified ${html.length} HTML pages: links, assets, fragments, bilingual routes, Pages base, local search, sitemap and GTM initialization.`);
