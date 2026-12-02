// Probe: what does DeepSeek actually return for the profile-draft prompt?
// Prints finish_reason, content length, and whether the JSON parses.
const key = process.env.OPENROUTER_API_KEY;
const system = `You write for the Roleplay page of MunkeHub, a private guild site for "Munkeklubben" on WoW: Forever (Horde, EU RPPVP server).
The members are NEW to roleplay and need a strong starting point — write a complete, ready-to-use character profile from the game facts you get.
Ground everything in the given race/class/level/zone/professions. Keep it vanilla-WoW flavoured (no expansions lore the fresh server hasn't seen). Never mention being an AI or the website.
Answer ONLY with this JSON shape, no markdown:
{"summary":"one sentence under 160 chars","backstory":"3-5 short paragraphs","appearance":"2-3 sentences","personality":"2-3 sentences","rp_rules":"2-4 sentences, OOC, how others should RP with this character"}`;
const user = `Character: Brix
Race: Orc
Class: Warlock
Level: 48
Zone: Duskwood
Spec: Destruction
Professions: Herbalism,Alchemy`;

const res = await fetch("https://openrouter.ai/api/v1/chat/completions", {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    Authorization: `Bearer ${key}`,
    "HTTP-Referer": "https://munkehub.local",
    "X-Title": "MunkeHub",
  },
  body: JSON.stringify({
    model: "deepseek/deepseek-v4-flash-0731",
    messages: [
      { role: "system", content: system },
      { role: "user", content: user },
    ],
    max_tokens: 2000,
    temperature: 0.8,
  }),
});
const data = await res.json();
const content = data.choices?.[0]?.message?.content ?? "";
console.log("status:", res.status);
console.log("finish_reason:", data.choices?.[0]?.finish_reason);
console.log("content length:", content.length);
console.log("usage:", JSON.stringify(data.usage));
let parsed = null;
try { parsed = JSON.parse(content); console.log("JSON.parse: OK"); }
catch (e) { console.log("JSON.parse: FAIL —", e.message); console.log("last 200 chars:", JSON.stringify(content.slice(-200))); }
if (parsed) console.log("summary:", parsed.summary);