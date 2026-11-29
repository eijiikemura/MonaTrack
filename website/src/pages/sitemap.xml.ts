// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import { SITE, sitePath } from '../site.mjs';
import { groups } from '../navigation.mjs';
export const prerender = true;
export function GET() {
  const paths = ['', ...groups.flatMap(group => group.pages.map(([slug]) => slug))];
  const escape = (s: string) => s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/"/g,'&quot;');
  const url = (locale: string, path: string) => escape(SITE.origin + sitePath(locale,path));
  return new Response(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">${paths.flatMap(path=>['en','ja'].map(locale=>`<url><loc>${url(locale,path)}</loc><xhtml:link rel="alternate" hreflang="en" href="${url('en',path)}"/><xhtml:link rel="alternate" hreflang="ja" href="${url('ja',path)}"/></url>`)).join('')}</urlset>`,{headers:{'Content-Type':'application/xml; charset=utf-8'}});
}
