// Captures the homepage carousel previews into static/previews/<slug>.jpg.
// Usage: node scripts/screenshot-previews.js [slug ...]
// Needs Playwright (npm i -D playwright).
const { chromium } = require('playwright');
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
  dogear: 'https://dogear.fyi',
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
      await page.screenshot({ path: path.join(outDir, `${slug}.jpg`), type: 'jpeg', quality: 80 });
      console.log(`ok   ${slug}`);
    } catch (e) {
      console.log(`fail ${slug}: ${e.message.split('\n')[0]}`);
    }
  }
  await browser.close();
})();
