const { chromium } = require('playwright-core');
(async () => {
  const browser = await chromium.launch({ executablePath: process.env.PW_CHROME || 'C:/Program Files/Google/Chrome/Application/chrome.exe', headless: true, args: ['--no-sandbox'] });
  const page = await (await browser.newContext({ viewport: { width: 1366, height: 900 } })).newPage();
  const errors = [], bad = [];
  page.on('dialog', d => d.accept());
  page.on('console', m => { if (m.type() === 'error' && !/kaspersky|403 \(Forbidden\)/i.test(m.text())) errors.push(m.text()); });
  page.on('pageerror', e => errors.push('pageerror: ' + e.message));
  page.on('response', r => { if (r.status() >= 500) bad.push(r.status() + ' ' + r.url()); });
  const base = process.env.BASE_URL || 'http://127.0.0.1:18080';
  await page.goto(base + '/login');
  await page.fill('input[name=email]', process.env.E2E_EMAIL);
  await page.fill('input[name=password]', process.env.E2E_PASS);
  await Promise.all([page.waitForURL('**/app'), page.click('button[type=submit]')]);

  // Create a standalone draft (no linked request) so approval is not gated
  // by a client-identity fixture.
  await page.goto(base + '/deeds');
  const createForm = page.locator('form[action="/deeds"]').first();
  await createForm.locator('input[name=title]').fill('Akta UI E2E ' + Date.now());
  await createForm.locator('select[name=kind]').selectOption('Other');
  await Promise.all([page.waitForURL(/\/deeds\/\d+/), createForm.locator('button[type=submit]').click()]);
  const deedURL = page.url();
  const deedID = deedURL.match(/\/deeds\/(\d+)/)[1];

  const bodyText = 'Isi akta E2E yang cukup panjang. ' + 'Pasal satu tentang para pihak. '.repeat(4);
  await page.locator('#deedbody').fill(bodyText);
  await page.locator('#deedform button[type=submit]').click();
  await page.waitForLoadState('networkidle');
  if (!(await page.locator('#deedbody').innerText()).includes('Isi akta E2E')) throw new Error('deed content not saved');

  const review = page.locator('form[action="/deeds/' + deedID + '/review"] button[type=submit]');
  if (!(await review.count())) throw new Error('review button missing');
  await review.click();
  await page.waitForLoadState('networkidle');
  await page.goto(base + '/deeds/' + deedID);

  const approve = page.locator('form[action="/deeds/' + deedID + '/approve"]');
  if (!(await approve.count())) throw new Error('approve form missing url=' + page.url() + ' body=' + (await page.locator('body').innerText()).slice(0,1200));
  await approve.locator('input[name=number]').fill('E2E-UI/' + Date.now());
  await approve.locator('input[name=witness1]').fill('Saksi UI 1');
  await approve.locator('input[name=witness2]').fill('Saksi UI 2');
  await approve.locator('input[name=read_place]').fill('Kantor E2E');
  await approve.locator('button[type=submit]').click();
  await page.waitForLoadState('networkidle');
  await page.waitForFunction(() => /APPROVED|Segel verifikasi/i.test(document.body.innerText), null, { timeout: 8000 }).catch(() => {});
  const approvedBody = await page.locator('body').innerText();
  if (!/APPROVED|Segel verifikasi/i.test(approvedBody)) throw new Error('deed not approved url=' + page.url() + ' body=' + approvedBody.slice(0,900));

  const sign = page.locator('form[action="/deeds/' + deedID + '/sign"] button[type=submit]');
  if (!(await sign.count())) throw new Error('sign button missing');
  await sign.click();
  await page.waitForLoadState('networkidle');
  await page.waitForFunction(() => /SIGNED|Tanda tangan/i.test(document.body.innerText), null, { timeout: 8000 }).catch(() => {});
  if (!/SIGNED|Tanda tangan/i.test(await page.locator('body').innerText())) throw new Error('deed not signed');

  const archive = page.locator('form[action="/deeds/' + deedID + '/archive"] button[type=submit]');
  if (!(await archive.count())) throw new Error('archive button missing');
  await archive.click();
  await page.waitForLoadState('networkidle');
  await page.waitForFunction(() => /ARCHIVED/i.test(document.body.innerText), null, { timeout: 8000 }).catch(() => {});
  if (!/ARCHIVED/i.test(await page.locator('body').innerText())) throw new Error('deed not archived');

  await page.screenshot({ path: process.env.OUT + '/deed-archived.png', fullPage: true });
  console.log(JSON.stringify({ deedURL, deedID, approved: true, signed: true, archived: true, errors, http5xx: bad }, null, 2));
  if (errors.length || bad.length) process.exit(2);
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
