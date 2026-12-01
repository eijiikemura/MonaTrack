// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import {test,expect} from '@playwright/test';
import {SITE} from '../../src/site.mjs';
import {groups} from '../../src/navigation.mjs';
const base=SITE.base.replace(/\/$/,'');
const errors:string[]=[];
test.beforeEach(async({page})=>{errors.length=0;page.on('pageerror',e=>errors.push(e.message));await page.route('**/*',route=>{const url=route.request().url();
 if(url==='https://www.googletagmanager.com/gtm.js?id=GTM-PL63ZXNG') return route.fulfill({status:200,contentType:'application/javascript',body:`window.__monatrackGtmProbe={hasGtag:typeof window.gtag==='function',hasJsInit:window.dataLayer.some(x=>x&&x[0]==='js'&&x[1] instanceof Date),startEvents:window.dataLayer.filter(x=>x&&x.event==='gtm.js').length,hasStartTime:window.dataLayer.some(x=>x&&typeof x['gtm.start']==='number')};`});
 return url.startsWith('http://127.0.0.1:4328')||url.startsWith('data:')?route.continue():route.abort()})});
test.afterEach(()=>expect(errors).toEqual([]));
test('Japanese LP, equivalent English page and download guide',async({page})=>{
 await page.goto('ja/');await expect(page.getByRole('heading',{level:1})).toContainText('構成を知る。');
 await expect(page.locator('starlight-lang-select select').first()).toBeVisible();
 await page.screenshot({path:'../bin/validation/website-lp-ja.png',fullPage:true,animations:'disabled'});
 await page.locator('starlight-lang-select select').first().selectOption({label:'English'});
 await expect(page).toHaveURL(new RegExp(base+'/$'));await expect(page.getByRole('heading',{level:1})).toContainText('Know what you run.');
 await page.getByRole('link',{name:'Download & install',exact:true}).click();await expect(page).toHaveURL(new RegExp('/start/install/$'));
 await expect(page.getByRole('heading',{level:1})).toHaveText('Download and install MonaTrack');
});
test('Manual translation preserves the subject and local search finds real guides',async({page})=>{
 await page.goto('ja/features/triage/');await expect(page.getByRole('heading',{level:1})).toHaveText('対応保留・リスク受容');
 await page.locator('starlight-lang-select select').first().selectOption({label:'English'});await expect(page).toHaveURL(new RegExp(base+'/features/triage/$'));
 await expect(page.getByRole('heading',{level:1})).toHaveText('Defer findings and accept risk');
 await page.locator('starlight-lang-select select').first().selectOption({label:'日本語'});
 await page.getByRole('button',{name:/検索|Search/}).first().click();
 await page.getByRole('dialog').getByRole('textbox').fill('保留');
 await expect(page.locator('.pagefind-ui__result-link').first()).toBeVisible();
 await page.screenshot({path:'../bin/validation/website-search-ja.png',fullPage:true,animations:'disabled'});
});
test('Mobile navigation and language switch remain accessible without overflow',async({page})=>{
 await page.setViewportSize({width:390,height:844});await page.goto('ja/');
 await expect(page.locator('header starlight-lang-select select').first()).toBeVisible();
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth)).toBe(true);
 await page.locator('.showcase img').scrollIntoViewIfNeeded();
 await page.locator('.showcase img').evaluate((img:HTMLImageElement)=>img.decode());
 await page.evaluate(()=>scrollTo(0,0));
 await page.screenshot({path:'../bin/validation/website-mobile-ja.png',fullPage:true,animations:'disabled'});
 await page.goto('ja/platforms/linux/');await expect(page.getByRole('heading',{level:1})).toHaveText('Linuxで使う');
 await page.getByRole('button',{name:/メニュー|Menu/}).click();await expect(page.getByRole('link',{name:'CLIコマンドと終了コード',exact:true})).toBeVisible();
 await page.locator('header starlight-lang-select select').first().selectOption({label:'English'});await expect(page).toHaveURL(new RegExp(base+'/platforms/linux/$'));
});
test('Privacy, downloads, canonical paths and 404 recovery',async({page,request})=>{
 const response=await request.get('config.example.yaml');expect(response.ok()).toBe(true);expect(await response.text()).toContain('schema_version: 1');
 await page.goto('ja/reference/privacy/');await expect(page.getByRole('heading',{level:1})).toHaveText('通信・プライバシー・照合範囲');
 await expect(page.locator('link[rel="canonical"]')).toHaveAttribute('href',SITE.origin+base+'/ja/reference/privacy/');
 await page.screenshot({path:'../bin/validation/website-manual-ja.png',fullPage:true,animations:'disabled'});
 const missing=await page.goto('this-page-does-not-exist/');expect(missing?.status()).toBe(404);await page.getByRole('link',{name:'日本語',exact:true}).click();await expect(page).toHaveURL(new RegExp(base+'/ja/$'));
});

test('contact routing is visible on the LP and available in both languages',async({page})=>{
 await page.goto('ja/');const contact=page.locator('.contact-section');await expect(contact.getByRole('heading',{name:'お問い合わせ',exact:true})).toBeVisible();
 await expect(contact.getByRole('link',{name:'GitHub Issues',exact:true})).toHaveAttribute('href','https://github.com/eijiikemura/MonaTrack/issues');
 await page.getByRole('link',{name:'お問い合わせの詳しい案内'}).click();await expect(page).toHaveURL(new RegExp('/ja/start/contact/$'));
 await expect(page.getByRole('heading',{level:1})).toHaveText('お問い合わせ');
 await expect(page.getByText('フォロー関係にかかわらず、すべてのアカウントからのメッセージリクエストを受け付けています。',{exact:true})).toBeVisible();
 await expect(page.getByRole('link',{name:'GitHubの非公開脆弱性報告',exact:true})).toHaveAttribute('href','https://github.com/eijiikemura/MonaTrack/security');
 await page.screenshot({path:'../bin/validation/website-contact-ja.png',fullPage:true,animations:'disabled'});
 await page.locator('starlight-lang-select select').first().selectOption({label:'English'});await expect(page).toHaveURL(new RegExp(base+'/start/contact/$'));await expect(page.getByRole('heading',{level:1})).toHaveText('Contact & support');
});

test('Notification thresholds and CLI-only scheduling are explained in both languages',async({page})=>{
 for(const locale of ['ja','en']){
  const ja=locale==='ja';await page.goto(ja?'ja/':'');
  const updates=page.locator('.feature-updates');
  await expect(updates).toContainText(ja?'既定は0.1以上':'default is 0.1+');
  await expect(updates).toContainText(ja?'タスクスケジューラ':'Task Scheduler');
  await expect(updates.locator('.development-note')).toHaveCount(0);
  await updates.getByRole('link',{name:ja?/必要な重大度だけを通知/:/Notify only the severities/}).click();
  const main=page.locator('main');
  await expect(main).toContainText(ja?'7.0以上（重要 / High）':'7.0+ (High)');
  await expect(main).toContainText(ja?'4.0以上（警告 / Medium）':'4.0+ (Medium)');
  await expect(main.locator('.development-note')).toHaveCount(0);
  await page.goto(ja?'ja/workflows/desktop/':'workflows/desktop/');
  await expect(main).toContainText(ja?'GUIの定期診断機能は廃止':'GUI scheduling has been removed');
  await expect(main).toContainText('check --system');
 }
});


test('GTM is loaded once per localized page after its data layer is ready',async({page})=>{
 for(const route of ['ja/','','ja/features/notifications/','features/notifications/','ja/reference/privacy/']){
  await page.goto(route);
  const script=page.locator('head script[src="https://www.googletagmanager.com/gtm.js?id=GTM-PL63ZXNG"]');
  await expect(script).toHaveCount(1);await expect(script).toHaveAttribute('async','');
  await expect.poll(()=>page.evaluate('window.__monatrackGtmProbe')).toEqual({hasGtag:true,hasJsInit:true,startEvents:1,hasStartTime:true});
 }
 await expect(page.locator('main')).toContainText('Google Tag Manager');
 await expect(page.locator('main')).toContainText('Cookie');
});

test('Standalone sitemap is served as minimal XML and linked from localized pages',async({page,request})=>{
 const response=await request.get('sitemap.xml');expect(response.status()).toBe(200);
 expect(response.headers()['content-type']).toContain('application/xml');
 const xml=await response.text();expect(xml).not.toContain('sitemapindex');expect(xml).not.toContain('xhtml:');
 await page.goto('ja/');
 const parsed=await page.evaluate(xml=>{
  const doc=new DOMParser().parseFromString(xml,'application/xml');
  return {error:!!doc.querySelector('parsererror'),root:doc.documentElement.localName,namespace:doc.documentElement.namespaceURI,urls:[...doc.getElementsByTagName('loc')].map(el=>el.textContent)};
 },xml);
 expect(parsed.error).toBe(false);expect(parsed.root).toBe('urlset');expect(parsed.namespace).toBe('http://www.sitemaps.org/schemas/sitemap/0.9');
 const expectedCount=2*(1+groups.flatMap(group=>group.pages).length);
 expect(parsed.urls).toHaveLength(expectedCount);expect(new Set(parsed.urls).size).toBe(expectedCount);
 expect(parsed.urls).toContain(SITE.origin+base+'/');expect(parsed.urls).toContain(SITE.origin+base+'/ja/');
 expect(parsed.urls.every(url=>url?.startsWith(SITE.origin+base+'/')&&!url.includes('404')&&!url.includes('googlee78'))).toBe(true);
 for(const route of ['ja/','features/notifications/']){
  await page.goto(route);await expect(page.locator('link[rel="sitemap"]')).toHaveCount(1);
  await expect(page.locator('link[rel="sitemap"]')).toHaveAttribute('href',SITE.origin+base+'/sitemap.xml');
 }
});
