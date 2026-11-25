// Sanity check for web/src/recipes.js — source coverage, where coverage, samples.
import { RECIPES } from "../web/src/recipes.js";

let total = 0, withSrc = 0, withWhere = 0, withRg = 0;
for (const [id, g] of Object.entries(RECIPES)) {
  total += g.r.length;
  for (const r of g.r) {
    if (r.src && r.src.length) withSrc++;
    if (r.where && r.where.length) withWhere++;
    if (r.rg) withRg++;
  }
}
console.log(`total=${total} withSource=${withSrc} (${Math.round(withSrc / total * 100)}%) withWhere=${withWhere} withReagents=${withRg}`);

// samples: a trainer-taught, a drop, a vendor, one with where
const show = (label, rows) => {
  const r = rows.find((x) => x);
  if (r) console.log(`${label}: ${JSON.stringify(r)}`);
};
show("alchemy trainer", RECIPES.alchemy.r.filter((r) => r.src.includes("Trainer")));
show("alchemy drop+where", RECIPES.alchemy.r.filter((r) => r.src.includes("Drop") && r.where.length));
show("alchemy vendor", RECIPES.alchemy.r.filter((r) => r.src.includes("Vendor")));
show("bs quest", RECIPES.blacksmithing.r.filter((r) => r.src.includes("Quest")));
show("tailoring w/ reagents", RECIPES.tailoring.r.filter((r) => r.rg && r.rg.length > 1));
// skill distribution
const bySkill = {};
for (const r of RECIPES.alchemy.r) { const b = Math.floor((r.s || 0) / 50) * 50; bySkill[b] = (bySkill[b] || 0) + 1; }
console.log("alchemy skill buckets:", JSON.stringify(bySkill));
// empty-where recipes with non-trainer sources (gap check)
const gaps = RECIPES.alchemy.r.filter((r) => r.src.length && !r.where.length && !r.src.includes("Trainer") && !r.src.includes("Crafted"));
console.log("alchemy source-but-no-where:", gaps.length, gaps.slice(0, 4).map((g) => g.n + " [" + g.src + "]"));