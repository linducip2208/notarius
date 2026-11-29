# Browser E2E (Stage 2)

`stage2_smoke.js` covers the highest-risk UI/authorization paths against a
running NOTARYOS instance:

1. invalid login is rejected;
2. valid login → dashboard;
3. client 3-step wizard → detail → search;
4. real multipart PNG upload;
5. request creation;
6. mobile dashboard render;
7. CSP header has a nonce and no `script-src 'unsafe-inline'`;
8. every same-origin script element carries that nonce;
9. finance can open `/finance` but gets **403** on `/offices`;
10. finance gets **403** on `POST /documents/{id}/meta`.

`finance_smoke.js` covers invoice creation, exact payment, PAID status, and
receipt rendering against the same test instance. `cms_smoke.js` creates a
published CMS page, verifies public rendering, and verifies `<script>` content
was sanitized. `deed_smoke.js` creates a draft, saves content, submits review,
approves with witnesses/number, signs, and archives.

## Run

```bash
# Playwright core only; uses the locally installed Chrome.
npm install playwright-core
export BASE_URL=http://127.0.0.1:18080
export E2E_EMAIL=...
export E2E_PASS=...
export E2E_FINANCE_EMAIL=...
export E2E_FINANCE_PASS=...
export PW_CHROME="/path/to/chrome"
node stage2_smoke.js
```

The script is intentionally non-destructive outside its test office/client
records. Use a dedicated test database, never production.

Notes:
- Chrome extensions or local antivirus proxies that inject their own CSP
  header can produce console noise; the script filters Kaspersky/proxy CSP
  messages and expected 403s. The application's own CSP is still asserted.
- The script exits non-zero on HTTP 5xx, uncaught page errors, missing CSP
  nonce, or unexpected authorization results.
