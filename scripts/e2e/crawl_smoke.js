const { chromium } = require('playwright-core');

// Breadth-first crawl of every same-origin GET page reachable from /app.
// Fails on HTTP 5xx, uncaught JS errors, or console errors outside the known
// Kaspersky/proxy noise filter.
(async () => {
  const base = process.env.BASE_URL || 'http://127.0.0.1:18080';
  const maxPages = Number(process.env.CRAWL_MAX || 160);
  const browser = await chromium.launch({
    executablePath: process.env.PW_CHROME || 'C:/Program Files/Google/Chrome/Application/chrome.exe',
    headless: true,
    args: ['--no-sandbox'],
  });
  const ctx = await browser.newContext({ viewport: { width: 1366, height: 900 } });
  const page = await ctx.newPage();
  const errors = [];
  const bad = [];
  let current = '';
  page.on('console', m => {
    if (m.type() !== 'error') return;
    const t = m.text();
    if (/kaspersky|Failed to load resource: the server responded with a status of 4\d\d/i.test(t)) return;
    errors.push(current + ' :: ' + t);
  });
  page.on('pageerror', e => errors.push(current + ' :: pageerror: ' + e.message));
  page.on('dialog', d => d.dismiss().catch(() => {}));
  const warn4xx = [];
  page.on('response', r => {
    if (r.status() >= 400 && r.status() < 500) warn4xx.push(r.status() + ' ' + r.url() + ' @ ' + current);
  });

  await page.goto(base + '/login');
  await page.fill('input[name=email]', process.env.E2E_EMAIL);
  await page.fill('input[name=password]', process.env.E2E_PASS);
  await Promise.all([page.waitForURL('**/app'), page.click('button[type=submit]')]);

  const seen = new Map();
  const queue = ['/app'];
  const skip = /(log|logout|delete|archive\/|restore\/|bulk|export|download|pdf|docx|package|receipt|preview|qr$|qr\/|files\/|avatar|media\/|\/s\/|\.png|\.jpg|\.svg|\.css|\.js|\.webmanifest|llms\.txt)/i;

  while (queue.length && seen.size < maxPages) {
    const path = queue.shift();
    if (seen.has(path)) continue;
    current = path;
    let resp;
    try {
      resp = await page.goto(base + path, { waitUntil: 'domcontentloaded' });
    } catch (e) {
      seen.set(path, 'skip');
      continue;
    }
    const status = resp ? resp.status() : 0;
    seen.set(path, status);
    if (status >= 500) { bad.push(status + ' ' + path); continue; }
    if (status === 404) { bad.push('404 ' + path); continue; }
    const hrefs = await page.evaluate(() => Array.from(document.querySelectorAll('a[href]')).map(a => a.getAttribute('href')));
    for (const h of hrefs) {
      if (!h || h.startsWith('http') || h.startsWith('#') || h.startsWith('mailto:') || h.startsWith('tel:')) continue;
      let clean = h.split('#')[0];
      if (!clean.startsWith('/qr?') && !clean.startsWith('/verify?')) clean = clean.split('?')[0];
      if (!clean.startsWith('/') || clean.startsWith('//')) continue;
      if (skip.test(clean)) continue;
      if (!seen.has(clean) && !queue.includes(clean)) queue.push(clean);
    }
  }
  await page.screenshot({ path: process.env.OUT + '/crawl-last.png' });
  const byStatus = {};
  for (const [p, s] of seen) byStatus[s] = (byStatus[s] || 0) + 1;
  console.log(JSON.stringify({ pages: seen.size, byStatus, errors, bad, warn4xx: [...new Set(warn4xx)].slice(0, 40), sample: [...seen.keys()].slice(0, 12) }, null, 2));
  await browser.close();
  if (errors.length || bad.length) process.exit(2);
})().catch(e => { console.error(e); process.exit(1); });
