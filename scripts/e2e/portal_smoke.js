const { chromium } = require('playwright-core');

// Portal client E2E: a portal login must see only its own request/invoice and
// must not be able to read another client's objects.
(async () => {
  const base = process.env.BASE_URL || 'http://127.0.0.1:18080';
  const browser = await chromium.launch({
    executablePath: process.env.PW_CHROME || 'C:/Program Files/Google/Chrome/Application/chrome.exe',
    headless: true, args: ['--no-sandbox'],
  });
  const page = await (await browser.newContext({ viewport: { width: 1366, height: 900 } })).newPage();
  const errors = [], bad = [];
  page.on('dialog', d => d.dismiss().catch(() => {}));
  page.on('console', m => {
    if (m.type() !== 'error') return;
    if (/kaspersky|Failed to load resource: the server responded with a status of 4\d\d/i.test(m.text())) return;
    errors.push(m.text());
  });
  page.on('pageerror', e => errors.push('pageerror: ' + e.message));
  page.on('response', r => { if (r.status() >= 500) bad.push(r.status() + ' ' + r.url()); });

  await page.goto(base + '/login');
  await page.fill('input[name=email]', process.env.E2E_PORTAL_EMAIL);
  await page.fill('input[name=password]', process.env.E2E_PORTAL_PASS);
  await page.click('button[type=submit]');
  await page.waitForLoadState('networkidle');

  // Landing after login may be /app or /portal; client accounts are sent to /portal.
  if (!/\/portal/.test(page.url())) {
    await page.goto(base + '/portal');
  }
  const body = await page.locator('body').innerText();
  if (!/Permohonan|portal|Status/i.test(body)) throw new Error('portal page did not render');
  const own = (body.match(/Permohonan E2E (\d+)/g) || []).map(s => s.replace('Permohonan E2E ', ''));
  const uniq = [...new Set(own)];
  if (uniq.length !== 1) throw new Error('portal shows unexpected requests: ' + JSON.stringify(uniq));

  // Cross-tenant reads must be refused.
  const foreignReq = process.env.E2E_FOREIGN_REQUEST || '/requests/6';
  const foreignClient = process.env.E2E_FOREIGN_CLIENT || '/clients/7';
  const r1 = await page.goto(base + foreignReq);
  const r2 = await page.goto(base + foreignClient);
  const statuses = [r1 && r1.status(), r2 && r2.status()];
  if (!statuses.every(s => s === 403 || s === 404)) {
    throw new Error('portal cross-tenant access not blocked: ' + JSON.stringify(statuses));
  }
  // And the admin area must be closed to a client account.
  const r3 = await page.goto(base + '/finance');
  if (!r3 || (r3.status() !== 403 && r3.status() !== 404)) {
    throw new Error('portal reached staff area: ' + (r3 && r3.status()));
  }

  await page.goto(base + '/portal');
  await page.screenshot({ path: (process.env.OUT || '.') + '/portal.png', fullPage: true });
  console.log(JSON.stringify({ ownRequests: uniq, isolation: statuses, staffArea: r3.status(), errors, http5xx: bad }, null, 2));
  await browser.close();
  if (errors.length || bad.length) process.exit(2);
})().catch(e => { console.error(e); process.exit(1); });
