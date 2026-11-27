// E2E test for the Craft Planner tab (v0.8.38) via raw CDP.
// Usage: node scripts/test-craft-ui.mjs   (dev server 8081 + API 4711 must run)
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
    const { resolve, reject } = pending.get(m.id);
    pending.delete(m.id);
    m.error ? reject(new Error(m.error.message)) : resolve(m.result);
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

// 1. load site + open Craft Planner
await send("Page.enable");
await send("Page.navigate", { url: "http://localhost:8081/" });
await sleep(4000);
await evalJs(`[...document.querySelectorAll('header nav button')].find(b => b.textContent.includes('Craft Planner')).click()`);
await sleep(6000);

// 2. plan loaded with rows
let r = await evalJs(`(() => {
  const sec = [...document.querySelectorAll('section')].find(s => (s.querySelector('h2')||{}).textContent === 'Craft Planner');
  return {
    text: sec ? sec.innerText.replace(/\\s+/g, ' ').slice(0, 400) : null,
    chips: sec ? sec.querySelectorAll('.guide-chips .chip').length : -1,
    rows: sec ? sec.querySelectorAll('.guide-table tbody tr').length : -1,
  };
})()`);
console.log("plan:", JSON.stringify(r));

// 3. switch to Cooking (185) — Master Chef bonus should show
await evalJs(`(() => {
  const sec = [...document.querySelectorAll('section')].find(s => (s.querySelector('h2')||{}).textContent === 'Craft Planner');
  [...sec.querySelectorAll('.guide-chips .chip')].find(c => c.textContent.trim() === 'Cooking').click();
})()`);
await sleep(2500);
r = await evalJs(`(() => {
  const sec = [...document.querySelectorAll('section')].find(s => (s.querySelector('h2')||{}).textContent === 'Craft Planner');
  const note = sec.querySelector('.ah-note').textContent.replace(/\\s+/g, ' ').trim();
  return { note, rows: sec.querySelectorAll('.guide-table tbody tr').length };
})()`);
console.log("cooking:", JSON.stringify(r));

// 4. sort by margin
await evalJs(`(() => {
  const sec = [...document.querySelectorAll('section')].find(s => (s.querySelector('h2')||{}).textContent === 'Craft Planner');
  [...sec.querySelectorAll('.ah-days .chip')].find(c => c.textContent.includes('By margin')).click();
})()`);
await sleep(2000);
r = await evalJs(`(() => {
  const sec = [...document.querySelectorAll('section')].find(s => (s.querySelector('h2')||{}).textContent === 'Craft Planner');
  const first = sec.querySelector('.guide-table tbody tr');
  return first ? first.children[6].textContent.trim() : null;
})()`);
console.log("top margin after sort:", r);

// 5. filter known (Brix has 2 alchemy ids, 0 cooking) -> empty state
await evalJs(`(() => {
  const sec = [...document.querySelectorAll('section')].find(s => (s.querySelector('h2')||{}).textContent === 'Craft Planner');
  [...sec.querySelectorAll('.ah-days .chip')].find(c => c.textContent.includes('Known')).click();
})()`);
await sleep(2000);
r = await evalJs(`(() => {
  const sec = [...document.querySelectorAll('section')].find(s => (s.querySelector('h2')||{}).textContent === 'Craft Planner');
  return {
    rows: sec.querySelectorAll('.guide-table tbody tr').length,
    note: [...sec.querySelectorAll('.muted')].map(m => m.textContent.trim()).find(t => t.includes('No recipes')) || null,
  };
})()`);
console.log("known filter (cooking):", JSON.stringify(r));

// 6. talents table
r = await evalJs(`(() => {
  const sec = [...document.querySelectorAll('section')].find(s => (s.querySelector('h2')||{}).textContent === 'Craft Planner');
  const dets = [...sec.querySelectorAll('details.gsec')];
  const last = dets[dets.length - 1];
  return { dets: dets.length, rows: last.querySelectorAll('tbody tr').length, txt: last.innerText.replace(/\\s+/g, ' ').slice(0, 150) };
})()`);
console.log("talents:", JSON.stringify(r));
console.log("state:", await evalJs(`(() => { const d = document.querySelector('#app').__vue_app__._instance.proxy; const t = d.craftTalents; return 'talents=' + (t === null ? 'null' : (Array.isArray(t) ? 'arr' + t.length : typeof t)) + ' plan=' + (d.craftPlan ? 'obj' : 'null'); })()`));

// 7. console errors
console.log("console errors:", errors.length ? JSON.stringify(errors, null, 2) : "none");
ws.close();