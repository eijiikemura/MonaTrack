// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import {readFileSync} from 'node:fs';
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import { SITE } from './src/site.mjs';
import { groups } from './src/navigation.mjs';
const version=readFileSync(new URL('../app.go',import.meta.url),'utf8').match(/(?:const|var) Version\s*=\s*"([^"]+)"/)?.[1];
if (!version) throw new Error('Application version not found');
export default defineConfig({
  vite: { define: { 'import.meta.env.MONATRACK_VERSION': JSON.stringify(version) } },
  output: 'static', site: SITE.origin, base: SITE.base, trailingSlash: 'always',
  integrations: [starlight({
    title: 'MonaTrack', description: 'Local-first SBOM and OSS vulnerability management for Windows and Linux.',
    favicon: '/icon.svg',
    logo: { src: './src/assets/icon.svg', alt: 'MonaTrack' },
    defaultLocale: 'root', locales: { root: { label: 'English', lang: 'en' }, ja: { label: '日本語', lang: 'ja' } },
    social: SITE.repository ? [{icon:'github',label:'GitHub',href:SITE.repository}] : [],
    sidebar: groups.map(group => ({ label: group.en, translations: {ja:group.ja}, collapsed:false, items:group.pages.map(([slug,en,ja])=>({slug,label:en,translations:{ja}})) })),
    customCss: ['./src/styles/site.css'], credits: false,
    components: { Header: './src/components/Header.astro', PageTitle: './src/components/PageTitle.astro', Head: './src/components/Head.astro', LanguageSelect: './src/components/LanguageSelect.astro' },
  })],
});
