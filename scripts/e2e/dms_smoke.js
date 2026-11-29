const { chromium } = require('playwright-core');
const fs = require('fs');
const path = require('path');

// DMS UI: bulk verify, upload a new version, then restore an older version.
(async () => {
  const base = process.env.BASE_URL || 'http://127.0.0.1:18080';
  const browser = await chromium.launch({
    executablePath: process.env.PW_CHROME || 'C:/Program Files/Google/Chrome/Application/chrome.exe',
    headless: true, args: ['--no-sandbox'],
  });
  const page = await (await browser.newContext({ viewport: { width: 1366, height: 950 } })).newPage();
  page.on('dialog', d => d.accept());
  const errors = [], bad = [];
  page.on('console', m => {
    if (m.type() !== 'error') return;
    if (/kaspersky|Failed to load resource: the server responded with a status of 4\d\d/i.test(m.text())) return;
    errors.push(m.text());
  });
  page.on('pageerror', e => errors.push('pageerror: ' + e.message));
  page.on('response', r => { if (r.status() >= 500) bad.push(r.status() + ' ' + r.url()); });

  await page.goto(base + '/login');
  await page.fill('input[name=email]', process.env.E2E_EMAIL);
  await page.fill('input[name=password]', process.env.E2E_PASS);
  await Promise.all([page.waitForURL('**/app'), page.click('button[type=submit]')]);

  // 1) Bulk verify two documents.
  await page.goto(base + '/dms/library');
  const boxes = page.locator('#bulkform input[name=ids]');
  if (await boxes.count() < 2) throw new Error('need at least 2 documents for bulk action');
  await boxes.nth(0).check();
  await boxes.nth(1).check();
  await page.locator('select[name=action]').selectOption('verify');
  await Promise.all([page.waitForLoadState('networkidle'), page.locator('button[form=bulkform]').click()]);
  const bulkBody = await page.locator('body').innerText();
  if (!/berhasil|diverifikasi|Verifikasi/i.test(bulkBody)) throw new Error('bulk verify gave no confirmation');

  // 2) Upload a second version of the first document.
  const href = await page.locator('#bulkform input[name=ids]').first().getAttribute('value');
  const docID = String(href);
  await page.goto(base + '/documents/' + docID);
  const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64');
  const tmp = path.join(process.env.OUT || '.', 'version2.png');
  fs.writeFileSync(tmp, png);
  await page.setInputFiles('form[action="/documents/' + docID + '/version"] input[type=file]', tmp);
  await page.fill('form[action="/documents/' + docID + '/version"] input[name=note]', 'versi kedua e2e');
  await Promise.all([page.waitForLoadState('networkidle'), page.locator('form[action="/documents/' + docID + '/version"] button[type=submit]').click()]);
  let body = await page.locator('body').innerText();
  if (!/versi kedua e2e/.test(body)) throw new Error('new version not listed');

  // 3) Restore version 1 as a new version.
  const restore = page.locator('form[action="/documents/' + docID + '/restore/1"] button[type=submit]');
  if (!(await restore.count())) throw new Error('restore button for v1 missing');
  await Promise.all([page.waitForLoadState('networkidle'), restore.click()]);
  body = await page.locator('body').innerText();
  const versions = await page.locator('form[action^="/documents/' + docID + '/restore/"]').count();
  if (versions < 2) throw new Error('restore did not create another version (found ' + versions + ')');

  await page.screenshot({ path: (process.env.OUT || '.') + '/dms-versions.png', fullPage: true });
  console.log(JSON.stringify({ docID, bulkVerified: true, newVersion: true, restoredVersion: true, versionRows: versions, errors, http5xx: bad }, null, 2));
  await browser.close();
  if (errors.length || bad.length) process.exit(2);
})().catch(e => { console.error(e); process.exit(1); });
