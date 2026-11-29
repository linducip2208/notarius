// Latency probe for hot authenticated pages. Uses one warm session and
// reports p50/p95/max over N sequential requests per route.
const base = process.env.BASE_URL || 'http://127.0.0.1:18080';
const N = Number(process.env.PERF_N || 20);
const routes = (process.env.PERF_ROUTES || '/app,/clients,/requests,/deeds,/finance,/dms/library,/tasks,/audit').split(',');

(async () => {
  const login = await fetch(base + '/login', { redirect: 'manual' });
  const cookies = [];
  for (const c of login.headers.getSetCookie ? login.headers.getSetCookie() : (login.headers.raw?.()['set-cookie'] || [])) cookies.push(c.split(';')[0]);
  let csrf = '';
  for (const c of cookies) if (/csrf/.test(c)) csrf = c.split('=')[1];
  const body = new URLSearchParams({ email: process.env.E2E_EMAIL, password: process.env.E2E_PASS, csrf });
  const res = await fetch(base + '/login', { method: 'POST', body, redirect: 'manual', headers: { cookie: cookies.join('; ') } });
  const set = res.headers.getSetCookie ? res.headers.getSetCookie() : [];
  for (const c of set) cookies.push(c.split(';')[0]);
  const jar = [...new Set(cookies.map(c => c.split('=')[0]))].map(n => cookies.filter(c => c.startsWith(n + '=')).pop()).join('; ');

  const out = [];
  for (const route of routes) {
    const times = [];
    let status = 0, bytes = 0;
    for (let i = 0; i < N; i++) {
      const t0 = process.hrtime.bigint();
      const r = await fetch(base + route, { headers: { cookie: jar }, redirect: 'manual' });
      const buf = await r.arrayBuffer();
      const ms = Number(process.hrtime.bigint() - t0) / 1e6;
      times.push(ms); status = r.status; bytes = buf.byteLength;
    }
    times.sort((a, b) => a - b);
    const q = p => times[Math.min(times.length - 1, Math.floor(p * times.length))];
    out.push({ route, status, bytes, p50: +q(0.5).toFixed(1), p95: +q(0.95).toFixed(1), max: +times[times.length - 1].toFixed(1) });
  }
  console.log(JSON.stringify({ n: N, results: out }, null, 2));
  if (out.some(o => o.status !== 200)) process.exit(2);
})().catch(e => { console.error(e); process.exit(1); });
