// Stage-2 browser smoke. Run with: npm i playwright-core && node stage2_smoke.js
// Env: BASE_URL, E2E_EMAIL, E2E_PASS, E2E_FINANCE_EMAIL, E2E_FINANCE_PASS,
//      PW_CHROME (Chrome executable), OUT (screenshot directory).
const { chromium } = require('playwright-core');
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9ZfKcAAAAASUVORK5CYII=', 'base64');
async function login(ctx, base, email, pass) {
  const page = await ctx.newPage();
  await page.goto(base + '/login');
  await page.fill('input[name=email]', email);
  await page.fill('input[name=password]', pass);
  await page.click('button[type=submit]');
  await page.waitForURL('**/app', { timeout: 15000 });
  return page;
}
(async () => {
  const browser = await chromium.launch({ executablePath: process.env.PW_CHROME || 'C:/Program Files/Google/Chrome/Application/chrome.exe', headless: true, args: ['--no-sandbox'] });
  const base = process.env.BASE_URL || 'http://127.0.0.1:18080';
  const out = process.env.OUT || '.';
  const errors = [], bad = [];
  const watch = page => {
    page.on('dialog', d => d.accept());
    page.on('console', m => { if (m.type() === 'error' && !/kaspersky|403 \(Forbidden\)/i.test(m.text())) errors.push(m.text()); });
    page.on('pageerror', e => errors.push('pageerror: ' + e.message));
    page.on('response', r => { if (r.status() >= 500) bad.push(r.status() + ' ' + r.url()); });
  };

  // Invalid login must not create a session.
  {
    const ctx = await browser.newContext();
    const page = await ctx.newPage();
    await page.goto(base + '/login');
    await page.fill('input[name=email]', process.env.E2E_EMAIL);
    await page.fill('input[name=password]', 'wrong-password');
    await page.click('button[type=submit]');
    await page.waitForLoadState('networkidle');
    if (!/salah|terkunci|gagal/i.test(await page.locator('body').innerText())) throw new Error('invalid login not rejected');
    if (page.url().endsWith('/app')) throw new Error('invalid login reached dashboard');
    await ctx.close();
  }

  const ctx = await browser.newContext({ viewport: { width: 1366, height: 900 } });
  const page = await login(ctx, base, process.env.E2E_EMAIL, process.env.E2E_PASS);
  watch(page);
  const stamp = Date.now();
  const name = 'Klien E2E ' + stamp;
  await page.goto(base + '/clients/new?step=1');
  const f1 = page.locator('form:has(input[name=full_name])');
  await f1.locator('select[name=kind]').selectOption('individual');
  await f1.locator('input[name=full_name]').fill(name);
  await f1.locator('input[name=phone]').fill('0812' + String(stamp).slice(-8));
  await f1.locator('input[name=email]').fill('klien' + stamp + '@example.com');
  await f1.locator('button[type=submit]').click();
  await page.locator('form[action="/clients/new?step=2"]').waitFor();
  await page.locator('form[action="/clients/new?step=2"] button[type=submit]').click();
  const f3 = page.locator('form[action="/clients"]');
  await f3.waitFor();
  await f3.locator('input[name=consent]').check();
  await Promise.all([page.waitForURL(/\/clients\/\d+/), f3.locator('button[type=submit]').click()]);
  const clientURL = page.url();
  if (!(await page.locator('body').innerText()).includes(name)) throw new Error('client missing after create');

  // Upload a valid 1x1 PNG through the real multipart endpoint.
  await page.setInputFiles('#upload-doc-form input[name=file]', { name: 'e2e.png', mimeType: 'image/png', buffer: png });
  await page.locator('#upload-doc-form').evaluate(f => f.requestSubmit());
  await page.waitForLoadState('networkidle');
  const detail = await page.locator('body').innerText();
  const fileMatch = detail.match(/#(\d+)/);
  const hrefs = await page.locator('a[href^="/files/"]').evaluateAll(a => a.map(x => x.getAttribute('href')));
  if (!hrefs.length) throw new Error('uploaded file link missing');
  const fileID = hrefs[0].split('/').pop();

  // Request creation.
  await page.goto(base + '/requests');
  const clientVal = await page.locator('select[name=client_id] option').evaluateAll(opts => opts.find(o => o.text.includes('Klien E2E'))?.value || '');
  if (!clientVal) throw new Error('client not in request dropdown');
  await page.selectOption('select[name=client_id]', clientVal);
  const svcVal = await page.locator('select[name=service_id] option').evaluateAll(opts => opts.find(o => o.value)?.value || '');
  await page.selectOption('select[name=service_id]', svcVal);
  await page.fill('input[name=title]', 'Permohonan E2E ' + stamp);
  await Promise.all([page.waitForURL(/\/requests\/\d+/), page.locator('#reqform button[type=submit]').click()]);
  const requestURL = page.url();

  // Mobile render.
  await page.setViewportSize({ width: 390, height: 844 });
  const appResp = await page.goto(base + '/app');
  const csp = appResp.headers()['content-security-policy'] || '';
  if (!/script-src [^;]*nonce-/.test(csp) || /script-src [^;]*unsafe-inline/.test(csp)) throw new Error('CSP nonce hardening missing: ' + csp);
  const missingNonce = await page.evaluate(() => Array.from(document.scripts).filter(s => (!s.src || s.src.startsWith(location.origin)) && !s.nonce).length);
  if (missingNonce) throw new Error('scripts without nonce: ' + missingNonce);
  await page.screenshot({ path: out + '/dashboard-mobile.png', fullPage: true });

  // Finance role: can see finance, cannot open admin offices, cannot mutate DMS.
  const financeCtx = await browser.newContext();
  const finance = await login(financeCtx, base, process.env.E2E_FINANCE_EMAIL, process.env.E2E_FINANCE_PASS);
  watch(finance);
  const financeResp = await finance.goto(base + '/finance');
  if (financeResp.status() !== 200) throw new Error('finance page failed: ' + financeResp.status());
  const officesResp = await finance.goto(base + '/offices');
  if (officesResp.status() !== 403) throw new Error('finance accessed /offices: ' + officesResp.status());
  await finance.goto(base + '/clients/' + clientVal);
  const csrf = await finance.locator('input[name=csrf]').first().getAttribute('value');
  const metaStatus = await finance.evaluate(async ({ csrf, fileID }) => {
    const body = new URLSearchParams({ csrf, display_name: 'hack', confidentiality: 'PUBLIC' });
    const r = await fetch('/documents/' + fileID + '/meta', { method: 'POST', body, headers: { 'Content-Type': 'application/x-www-form-urlencoded' }, redirect: 'manual' });
    return r.status;
  }, { csrf, fileID });
  if (metaStatus !== 403) throw new Error('finance DMS mutation not forbidden: ' + metaStatus);

  const out = { clientURL, requestURL, fileID, metaStatus, cspNonce: true, errors, http5xx: bad };
  console.log(JSON.stringify(out, null, 2));
  if (errors.length || bad.length) process.exit(2);
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
