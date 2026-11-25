// Scrapes wowhead's WoW Forever profession pages for recipe facts.
//
// HOW TO RUN (wowhead's CloudFront blocks spawned/headless browsers, so we
// attach to a browser YOU open — proven to work):
//   1. open Brave/Chrome with:  --remote-debugging-port=9333
//   2. node scripts/scrape-recipes.mjs
//   3. re-run if some professions failed (existing files are skipped;
//      FORCE=1 re-scrapes everything)
//
// Output: scripts/recipes-raw/<guide-id>.json + zones.json
// Then:   node scripts/gen-recipes.mjs  -> web/src/recipes.js
// Facts only (names, skill levels, source codes, reagents) — no prose.
//
// NOTE: extraction runs INSIDE the page and returns JSON over CDP directly —
// no local HTTP server (https pages can't fetch http://127.0.0.1).
import { mkdirSync, writeFileSync, existsSync } from "node:fs";
import { setTimeout as sleep } from "node:timers/promises";
import { fileURLToPath } from "node:url";
import { dirname, join } from "node:path";

const __dirname = dirname(fileURLToPath(import.meta.url));
const OUT = join(__dirname, "recipes-raw");
const CDP_PORT = process.env.CDP_PORT || 9333;

const PROFS = [
  ["alchemy", 171, "alchemy"],
  ["blacksmithing", 164, "blacksmithing"],
  ["enchanting", 333, "enchanting"],
  ["engineering", 202, "engineering"],
  ["leatherworking", 165, "leatherworking"],
  ["tailoring", 197, "tailoring"],
  ["cooking", 185, "cooking"],
  ["fishing", 356, "fishing"],
  ["first-aid", 129, "first-aid"],
  ["mining", 186, "mining"],
  ["herbalism", 182, "herbalism"],
  ["skinning", 393, "skinning"],
];

// Runs in the page: trims the listviews down to the fields we store.
const EXTRACT = `(() => {
  if (typeof g_listviews === 'undefined') return JSON.stringify({ err: 'no g_listviews' });
  const trim = (r) => {
    const o = {};
    for (const k of ['id','name','displayName','learnedat','skill','source','sourcemore','creates','reagents','quality','level','tag','location','trainingcost','rank']) {
      if (r[k] !== undefined) o[k] = r[k];
    }
    return o;
  };
  const pick = (k) => { const lv = g_listviews[k]; return lv && lv.data ? lv.data.map(trim) : []; };
  return JSON.stringify({ recipes: pick('recipes'), recipeItems: pick('recipe-items'), trainers: pick('trainers'), spells: pick('spells') });
})()`;

const EXTRACT_ZONES = `JSON.stringify({ zones: ((typeof g_listviews !== 'undefined' && g_listviews.zones && g_listviews.zones.data) || []).map(z => [z.id, z.name]) })`;

// --- minimal CDP client (Node 22 built-in WebSocket) ----------------------
function connect(wsUrl) {
  const ws = new WebSocket(wsUrl);
  let id = 0;
  const pending = new Map();
  ws.onmessage = (ev) => {
    const m = JSON.parse(ev.data);
    if (m.id && pending.has(m.id)) {
      const { resolve, reject } = pending.get(m.id);
      pending.delete(m.id);
      m.error ? reject(new Error(m.error.message)) : resolve(m.result);
    }
  };
  const ready = new Promise((res, rej) => { ws.onopen = res; ws.onerror = () => rej(new Error("ws error")); });
  const send = async (method, params = {}) => {
    await ready;
    const myId = ++id;
    const p = new Promise((resolve, reject) => pending.set(myId, { resolve, reject }));
    ws.send(JSON.stringify({ id: myId, method, params }));
    return p;
  };
  return { send, close: () => ws.close() };
}

async function waitForTarget() {
  for (let i = 0; i < 20; i++) {
    try {
      const list = await (await fetch(`http://127.0.0.1:${CDP_PORT}/json/list`)).json();
      const page = list.find((t) => t.type === "page");
      if (page) return page.webSocketDebuggerUrl;
    } catch {}
    await sleep(500);
  }
  throw new Error(`no browser on port ${CDP_PORT} — open Brave/Chrome with --remote-debugging-port=${CDP_PORT}`);
}

async function nav(send, url) {
  await send("Page.navigate", { url });
  for (let i = 0; i < 80; i++) {
    await sleep(500);
    try {
      const r = await send("Runtime.evaluate", {
        expression: `typeof g_listviews !== 'undefined' && !!g_listviews`,
        returnByValue: true,
      });
      if (r.result && r.result.value === true) return;
    } catch {}
  }
  let info = "";
  try {
    const r = await send("Runtime.evaluate", { expression: `document.title`, returnByValue: true });
    info = r.result.value;
  } catch {}
  throw new Error(`g_listviews never appeared on ${url} — got: ${info}`);
}

async function extract(send, expression) {
  const r = await send("Runtime.evaluate", { expression, returnByValue: true });
  if (r.exceptionDetails) throw new Error(r.exceptionDetails.text);
  return JSON.parse(r.result.value);
}

async function main() {
  mkdirSync(OUT, { recursive: true });
  const wsUrl = await waitForTarget();
  const { send, close } = connect(wsUrl);
  await send("Page.enable");

  // zones id -> name (always refresh — small)
  console.log("zones...");
  await nav(send, "https://www.wowhead.com/forever/zones");
  const z = await extract(send, EXTRACT_ZONES);
  writeFileSync(join(OUT, "zones.json"), JSON.stringify(z));
  console.log(`  saved zones.json (${z.zones.length})`);

  for (const [id, skillId, slug] of PROFS) {
    const file = join(OUT, `${id}.json`);
    if (existsSync(file) && !process.env.FORCE) { console.log(`skip (exists): ${id}`); continue; }
    console.log(`${id}...`);
    try {
      await nav(send, `https://www.wowhead.com/forever/skill=${skillId}/${slug}`);
      await sleep(1200);
      const data = await extract(send, EXTRACT);
      writeFileSync(file, JSON.stringify(data));
      console.log(`  saved ${id}.json (recipes=${data.recipes.length} items=${data.recipeItems.length} trainers=${data.trainers.length})`);
    } catch (e) {
      console.log("  FAILED:", e.message);
    }
    await sleep(1500); // pace it
  }
  close();
  console.log("done ->", OUT, "— now run: node scripts/gen-recipes.mjs");
}

main().catch((e) => { console.error(e); process.exit(1); });