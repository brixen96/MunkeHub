// E2E test for the Gold tab (v0.8.39) via raw CDP.
// Usage: node scripts/test-gold-ui.mjs   (dev server 8081 + API 4711 must run)
const list = await (await fetch("http://127.0.0.1:9333/json/list")).json();
const target = list.find((t) => t.type === "page" && t.url.includes("8081"))
  || list.find((t) => t.type === "page");
if (!target) throw new Error("no page target — open Brave with --remote-debugging-port=9333");

const errors = [];
const ws = new WebSocket(target.webSocketDebuggerUrl);
let id = 0;
const pending = new Map();
const send = (method, params = {}) =>
  new Promise((resolve, reject) => {
    const myId = ++id;
    pending.set(myId, { resolve, reject });
    ws.send(JSON.stringify({ id: myId, method, params }));
  });
ws.onmessage = (ev) => {
  const m = JSON.parse(ev.data);
  if (m.id && pending.has(m.id)) {
    const p = pending.get(m.id);
    pending.delete(m.id);
    m.error ? p.reject(new Error(m.error.message)) : p.resolve(m.result);
  }
  if (m.method === "Runtime.exceptionThrown") {
    errors.push(m.params.exceptionDetails.text + " " +
      (m.params.exceptionDetails.exception?.description || ""));
  }
  if (m.method === "Log.entryAdded" && m.params.entry.level === "error") {
    errors.push(m.params.entry.text);
  }
};
await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej; });
await send("Runtime.enable");
await send("Log.enable");

const evalJs = async (expression) => {
  const r = await send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
  if (r.exceptionDetails) throw new Error(r.exceptionDetails.text + " " + (r.exceptionDetails.exception?.description || ""));
  return r.result.value;
};
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

await send("Page.enable");
await send("Page.navigate", { url: "http://localhost:8081/" });
await sleep(4000);
await evalJs(`[...document.querySelectorAll('header nav button')].find(b => b.textContent.trim() === 'Gold').click()`);
await sleep(4000);

const sec = `(() => { const s = [...document.querySelectorAll('section')].find(x => (x.querySelector('h2')||{}).textContent === 'Gold'); return s; })()`;

// 1. flips section
let r = await evalJs(`(() => { const s = ${sec}; return { chips: [...s.querySelectorAll('.gold-chips .chip')].map(c => c.textContent.trim()), rows: s.querySelectorAll('.guide-table tbody tr').length, scan: (s.querySelector('.gold-scan')||{}).innerText }; })()`);
console.log("flips:", JSON.stringify(r));

// 2. alerts tab
await evalJs(`(() => { const s = ${sec}; [...s.querySelectorAll('.gold-chips .chip')].find(c => c.textContent.includes('Alerts')).click(); })()`);
await sleep(2000);
r = await evalJs(`(() => { const s = ${sec}; return { rows: s.querySelectorAll('.guide-table tbody tr').length, hit: s.querySelectorAll('.gold-hit').length }; })()`);
console.log("alerts:", JSON.stringify(r));

// 3. buy list tab
await evalJs(`(() => { const s = ${sec}; [...s.querySelectorAll('.gold-chips .chip')].find(c => c.textContent.includes('Buy list')).click(); })()`);
await sleep(2000);
r = await evalJs(`(() => { const s = ${sec}; return { rows: s.querySelectorAll('.guide-table tbody tr').length, total: (s.querySelector('summary')||{}).textContent }; })()`);
console.log("buylist:", JSON.stringify(r));

// 4. ledger tab
await evalJs(`(() => { const s = ${sec}; [...s.querySelectorAll('.gold-chips .chip')].find(c => c.textContent.includes('Ledger')).click(); })()`);
await sleep(2000);
r = await evalJs(`(() => { const s = ${sec}; return { rows: s.querySelectorAll('.guide-table tbody tr').length, totals: (s.querySelector('.gold-totals')||{}).innerText }; })()`);
console.log("ledger:", JSON.stringify(r));

console.log("console errors:", errors.length ? JSON.stringify(errors.slice(0, 4), null, 2) : "none");
ws.close();