#!/usr/bin/env node
import { mkdirSync, readdirSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join, relative, sep } from 'node:path';

const DIST_DIR = new URL('../dist', import.meta.url).pathname;
const OUT_DIR = new URL('../redirects', import.meta.url).pathname;
const TARGET_BASE = 'https://www.mithlond.com/apps/mithlond-reader/docs';
const LEGACY_PREFIX = '/eldamo-app';

function collectHtmlFiles(dir, out = []) {
  for (const entry of readdirSync(dir)) {
    const full = join(dir, entry);
    const st = statSync(full);
    if (st.isDirectory()) {
      collectHtmlFiles(full, out);
    } else if (entry.endsWith('.html')) {
      out.push(full);
    }
  }
  return out;
}

function routeFor(relPath) {
  const posix = relPath.split(sep).join('/');
  if (posix === 'index.html') return '/';
  if (posix.endsWith('/index.html')) {
    return '/' + posix.slice(0, -'index.html'.length);
  }
  return '/' + posix;
}

function renderStaticRedirect(targetUrl) {
  return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <title>Moved to Mithlond.com</title>
  <meta name="robots" content="noindex" />
  <link rel="canonical" href="${targetUrl}" />
  <meta http-equiv="refresh" content="0; url=${targetUrl}" />
  <script>
    (function () {
      var target = ${JSON.stringify(targetUrl)};
      window.location.replace(target + window.location.search + window.location.hash);
    })();
  </script>
</head>
<body>
  <p>Mithlond Reader for Eldamo documentation has moved to <a href="${targetUrl}">${targetUrl}</a>.</p>
</body>
</html>
`;
}

function renderFallback404() {
  const rootUrl = `${TARGET_BASE}/`;
  return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <title>Moved to Mithlond.com</title>
  <meta name="robots" content="noindex" />
  <link rel="canonical" href="${rootUrl}" />
  <meta http-equiv="refresh" content="1; url=${rootUrl}" />
  <script>
    (function () {
      var base = ${JSON.stringify(TARGET_BASE)};
      var prefix = ${JSON.stringify(LEGACY_PREFIX)};
      var path = window.location.pathname || '/';
      if (path.indexOf(prefix) === 0) {
        path = path.slice(prefix.length) || '/';
      }
      if (path.charAt(0) !== '/') path = '/' + path;
      window.location.replace(base + path + window.location.search + window.location.hash);
    })();
  </script>
</head>
<body>
  <p>Mithlond Reader for Eldamo documentation has moved to <a href="${rootUrl}">${rootUrl}</a>.</p>
</body>
</html>
`;
}

rmSync(OUT_DIR, { recursive: true, force: true });
mkdirSync(OUT_DIR, { recursive: true });
writeFileSync(join(OUT_DIR, '.nojekyll'), '');

const htmlFiles = collectHtmlFiles(DIST_DIR);
let count = 0;

for (const file of htmlFiles) {
  const rel = relative(DIST_DIR, file);
  const outPath = join(OUT_DIR, rel);
  mkdirSync(dirname(outPath), { recursive: true });

  if (rel === '404.html') {
    writeFileSync(outPath, renderFallback404());
  } else {
    const route = routeFor(rel);
    const targetUrl = `${TARGET_BASE}${route}`;
    writeFileSync(outPath, renderStaticRedirect(targetUrl));
  }
  count++;
}

console.log(`Generated ${count} GitHub Pages redirect stubs in ${OUT_DIR} -> ${TARGET_BASE}`);
