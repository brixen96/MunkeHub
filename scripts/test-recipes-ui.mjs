// E2E test for the Guides tab recipe list (v0.8.37) via raw CDP.
// Usage: node scripts/test-recipes-ui.mjs   (dev server 8081 + API 4711 must run)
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

// 1. load site + open Guides
await send("Page.enable");
await send("Page.navigate", { url: "http://localhost:8081/" });
await sleep(4000);
await evalJs(`[...document.querySelectorAll('header nav button')].find(b => b.textContent.includes('Guides')).click()`);
await sleep(1500);

// 2. recipe section exists on default guide (cooking)
let r = await evalJs(`[...document.querySelectorAll('details.gsec summary')].map(s => s.textContent.trim().slice(0,50))`);
console.log("sections:", JSON.stringify(r));
const hasRecipes = r.some((s) => s.includes("Recipes"));
console.log("recipe section present:", hasRecipes);

// 3. switch to Alchemy (seeded 3 known IDs)
await evalJs(`[...document.querySelectorAll('.rail-item')].find(b => b.textContent.includes('Alchemy')).click()`);
await sleep(2000);
r = await evalJs(`(() => {
  const sum = [...document.querySelectorAll('details.gsec summary')].find(s => s.textContent.includes('Recipes'));
  const rows = document.querySelectorAll('.recipe-table tbody tr').length;
  const known = document.querySelectorAll('tr.recipe-known').length;
  return { summary: sum ? sum.textContent.trim() : null, rows, known };
})()`);
console.log("alchemy:", JSON.stringify(r));

// 4. search filter
await evalJs(`(() => { const i = document.querySelector('.recipe-search'); i.value = 'elixir'; i.dispatchEvent(new Event('input')); })()`);
await sleep(600);
r = await evalJs(`document.querySelectorAll('.recipe-table tbody tr').length`);
console.log("search 'elixir' rows:", r, "(expect < 186)");

// 5. clear search, click "missing" filter
await evalJs(`(() => { const i = document.querySelector('.recipe-search'); i.value = ''; i.dispatchEvent(new Event('input')); })()`);
await sleep(400);
await evalJs(`[...document.querySelectorAll('.recipe-filters .chip')].find(c => c.textContent.includes('✗')).click()`);
await sleep(600);
r = await evalJs(`(() => ({ rows: document.querySelectorAll('.recipe-table tbody tr').length, known: document.querySelectorAll('tr.recipe-known').length }))()`);
console.log("missing filter:", JSON.stringify(r), "(expect known=0)");

// 6. where-to-learn content check
r = await evalJs(`(() => {
  const cells = [...document.querySelectorAll('.recipe-table tbody tr')].slice(0, 5)
    .map(tr => [...tr.querySelectorAll('td')].map(td => td.innerText.trim().replace(/\\s+/g,' ')));
  return cells;
})()`);
console.log("sample rows:", JSON.stringify(r, null, 1));

// 7. console errors
console.log("console errors:", errors.length ? JSON.stringify(errors, null, 2) : "none");
ws.close();