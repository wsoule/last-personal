// Captures the home page previews into static/previews/<slug>.webp.
// Usage: node scripts/screenshot-previews.js [slug ...]
// Needs Playwright (npm i -D playwright) and cwebp.
const { chromium } = require('playwright');
const { execFileSync } = require('child_process');
const fs = require('fs');
const path = require('path');

const SITES = {
  dispatch: 'https://dispatch.foo',
  loggit: 'https://useloggit.app',
  concessioneasy: 'https://concessioneasy.com',
  rankodex: 'https://rankodex.com',
  minsofzen: 'https://minsofzen.com',
  pocketbound: 'https://pocketbound.store',
  // Personal apps. life, write, morning-brief and slides have no public page
  // to capture; their previews were made by hand from sample data.
  offscript: 'https://offscript.up.railway.app',
  excalidraw: 'https://wsoule.github.io/excalidraw/',
};

(async () => {
  const only = process.argv.slice(2);
  const outDir = path.join(__dirname, '..', 'static', 'previews');
  fs.mkdirSync(outDir, { recursive: true });
  const browser = await chromium.launch();
  const page = await browser.newPage({ viewport: { width: 1280, height: 800 }, deviceScaleFactor: 1 });
  for (const [slug, url] of Object.entries(SITES)) {
    if (only.length && !only.includes(slug)) continue;
    if (!url) { console.log(`skip ${slug}: no URL`); continue; }
    try {
      await page.goto(url, { waitUntil: 'networkidle', timeout: 30000 });
      await page.waitForTimeout(1000);
      const shot = path.join(require('os').tmpdir(), `${slug}.png`);
      await page.screenshot({ path: shot });
      execFileSync('cwebp', ['-quiet', '-q', '80', shot, '-o', path.join(outDir, `${slug}.webp`)]);
      console.log(`ok   ${slug}`);
    } catch (e) {
      console.log(`fail ${slug}: ${e.message.split('\n')[0]}`);
    }
  }
  await browser.close();
})();
