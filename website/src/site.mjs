// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
// GitHub Actions supplies authoritative repository and Pages metadata.
export function siteConfig(env = process.env) {
  const repository = env.PUBLIC_REPOSITORY_URL || (env.GITHUB_REPOSITORY ? `https://github.com/${env.GITHUB_REPOSITORY}` : 'https://github.com/eijiikemura/MonaTrack');
  if (repository && !/^https:\/\/github\.com\/[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+\/?$/.test(repository)) throw new Error('Invalid repository URL');
  const raw = env.PUBLIC_SITE_URL || 'https://eijiikemura.github.io/MonaTrack';
  const url = new URL(raw);
  if (!['https:', 'http:'].includes(url.protocol)) throw new Error('Invalid site URL');
  const base = '/' + (env.PUBLIC_BASE_PATH ?? url.pathname).replace(/^\/+|\/+$/g, '');
  if (base.includes('..') || /[?#\\\s]/.test(base)) throw new Error('Invalid base path');
  return { origin: url.origin, base, repository: repository.replace(/\/$/, ''), release: env.PUBLIC_RELEASE_VERSION || '' };
}
export const SITE = siteConfig();
export function sitePath(locale, path = '') {
  return `${SITE.base.replace(/\/$/, '')}/${locale === 'ja' ? 'ja/' : ''}${path.replace(/^\/+|\/+$/g, '')}${path ? '/' : ''}`;
}
