// Full regression: all 7 tabs render + recipe UI + console errors (v0.8.37).
// Usage: node scripts/test-regression.mjs  (dev 8081 + API 4711 + Brave 9333)
const list = await (await fetch("http://127.0.0.1:9333/json/list")).json();
const target = list.find((t) => t.type === "page" && t.url.includes("8081"));
if (!target) throw new Error("no page target");

const errors = [];
const ws = new WebSocket(target.webSocketDebuggerUrl);
let id = 0;
const pending = new Map();
const send = (m, p = {}) => new Promise((res, rej) => {
  const myId = ++id;
  pending.set(myId, { res, rej });
  ws.send(JSON.stringify({ id: myId, method: m, params: p }));
});
ws.onmessage = (ev) => {
  const m = JSON.parse(ev.data);
  if (m.id && pending.has(m.id)) {
    const { res, rej } = pending.get(m.id);
    pending.delete(m.id);
    m.error ? rej(new Error(m.error.message)) : res(m.result);
  }
  if (m.method === "Runtime.exceptionThrown") {
    errors.push((m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text).split("\n")[0]);
  }
  if (m.method === "Log.entryAdded" && m.params.entry.level === "error") {
    errors.push(m.params.entry.text + " " + (m.params.entry.url || ""));
  }
};
await new Promise((r) => { ws.onopen = r; });
await send("Runtime.enable");
await send("Log.enable");
await send("Page.enable");

const ev = async (expression) => {
  const r = await send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
  if (r.exceptionDetails) throw new Error(r.exceptionDetails.text + " " + (r.exceptionDetails.exception?.description || ""));
  return r.result.value;
};
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

await send("Page.navigate", { url: "http://localhost:8081/" });
await sleep(5000);

// walk every tab
const tabs = await ev(`[...document.querySelectorAll('header nav button')].map(b => b.textContent.trim())`);
console.log("tabs:", tabs.join(" | "));
for (const t of tabs) {
  await ev(`[...document.querySelectorAll('header nav button')].find(b => b.textContent.trim() === ${JSON.stringify(t)}).click()`);
  await sleep(1800);
  const info = await ev(`(() => {
    const main = document.querySelector('main');
    return { text: (main ? main.innerText : '').length, h2: (main ? (main.querySelector('h2')||{}).textContent : '') };
  })()`);
  console.log(`  ${t}: ${info.text} chars, h2="${(info.h2 || "").slice(0, 40)}"`);
}

// recipe UI checks on Guides
await ev(`[...document.querySelectorAll('header nav button')].find(b => b.textContent.trim() === 'Guides').click()`);
await sleep(1500);
await ev(`[...document.querySelectorAll('.rail-item')].find(b => b.textContent.includes('Alchemy')).click()`);
await sleep(2000);
const rec = await ev(`(() => {
  const sum = [...document.querySelectorAll('details.gsec summary')].find(s => s.textContent.includes('Recipes'));
  return {
    present: !!sum,
    summary: sum ? sum.textContent.trim() : null,
    rows: document.querySelectorAll('.recipe-table tbody tr').length,
    known: document.querySelectorAll('tr.recipe-known').length,
    search: !!document.querySelector('.recipe-search'),
    filters: document.querySelectorAll('.recipe-filters .chip').length,
  };
})()`);
console.log("recipes:", JSON.stringify(rec));

// search by zone (where-to-learn)
await ev(`(() => { const i = document.querySelector('.recipe-search'); i.value = 'Barrens'; i.dispatchEvent(new Event('input')); })()`);
await sleep(600);
const zoneRows = await ev(`document.querySelectorAll('.recipe-table tbody tr').length`);
console.log("search 'Barrens':", zoneRows, "rows");

console.log("console errors:", errors.length ? JSON.stringify([...new Set(errors)], null, 1) : "NONE");
ws.close();