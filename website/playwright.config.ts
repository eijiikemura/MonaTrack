// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import {defineConfig} from '@playwright/test';
import {SITE} from './src/site.mjs';
export default defineConfig({
 testDir:'./tests/browser',fullyParallel:false,workers:1,
 use:{baseURL:'http://127.0.0.1:4328'+SITE.base.replace(/\/$/,'')+'/',viewport:{width:1440,height:1000},launchOptions:{executablePath:process.env.MONATRACK_CHROME_PATH}},
 webServer:{command:'node scripts/serve-preview.mjs',url:'http://127.0.0.1:4328'+SITE.base.replace(/\/$/,'')+'/',reuseExistingServer:false},reporter:'list',
});
