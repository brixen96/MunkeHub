// MunkeHub changelog — shown on the website's Changelog tab.
// Newest first. Keep entries short and guild-friendly (plain English).
export const CHANGELOG = [
  {
    version: "0.8.39",
    date: "2026-11-27",
    entries: [
      "New Gold tab: live flips priced from your in-game auction scan (minutes old, not the hourly snapshot), price alerts that turn green when they hit, a buy list with live cost, and a gold ledger (income − expenses = net).",
      "In-game auction house window: /mh ah opens a scan console with a Refresh button — one full scan every 15 minutes (server rule), same as Auctionator.",
      "Addon 0.8.39 + helper 0.7.7: the scan uploads through the helper and lands on the Gold tab automatically.",
    ],
  },
  {
    version: "0.8.38",
    date: "2026-11-27",
    entries: [
      "New Craft Planner tab: every recipe in a profession priced from the live auction house — reagent cost, sale price, the auction house cut and your profit, with profit/margin/demand sorting and known/left-to-learn filters.",
      "Legacy talents (Master Chef, Bartering, Meticulous…) are read from the game and folded into the maths: extra output, vendor discounts and material refunds.",
      "Shows your skill level per profession and ✓/✗ per recipe, so you can see what is worth crafting right now.",
    ],
  },
  {
    version: "0.8.37",
    date: "2026-11-25",
    entries: [
      "Guides: every profession now has a 📖 Recipes list — all 2,250 recipes with skill level, source (trainer/drop/vendor/quest) and where to learn it, searchable by name, reagent, NPC or zone.",
      "Learned recipes sync from the game: ✓ what you know, ✗ what's left, with counts per profession (needs /reload + helper restart once).",
    ],
  },
  {
    version: "0.8.36",
    date: "2026-11-20",
    entries: [
      "Site now has a favicon (the 🐒 crest) — fixes a console 404 on every page load.",
    ],
  },
  {
    version: "0.8.35",
    date: "2026-11-20",
    entries: [
      "Quest Helper AI: advice refreshes as soon as your quest log syncs — no more hour-old recommendations after you turn quests in.",
    ],
  },
  {
    version: "0.8.34",
    date: "2026-11-20",
    entries: [
      "Weekly digest: 'Week in review' now leads with what the guild did — events and RSVPs, groups formed, orders finished, quest logs synced — not just auction prices.",
    ],
  },
  {
    version: "0.8.33",
    date: "2026-11-20",
    entries: [
      "Guild Board: raid roles — sign up for events as 🛡 tank, 💚 heal or ⚔ DPS, with a live breakdown of who's going as what.",
    ],
  },
  {
    version: "0.8.32",
    date: "2026-11-20",
    entries: [
      "Quests: 'Coming up' card — the spells and abilities you unlock in your next 10 levels, from the class guides (don't miss Shadowform at 40!).",
      "Quest Helper AI: knows your next unlock, so it can nudge you when a big power spike is close.",
    ],
  },
  {
    version: "0.8.31",
    date: "2026-11-20",
    entries: [
      "Quests: 'also on this quest' — guild members who have the same quest in their own log, with online dots.",
      "Quests: live LFM status right on the quest card — see who signed up and join or leave without leaving the tab.",
    ],
  },
  {
    version: "0.8.30",
    date: "2026-11-20",
    entries: [
      "Quests: dungeon quests show who in the guild is close enough to group up (with online dots).",
      "Guild Board: new 'Looking for group' section — LFM posts live there now, with 'I'm in' sign-ups for the whole group.",
    ],
  },
  {
    version: "0.8.29",
    date: "2026-11-20",
    entries: [
      "Quests: talent hints for your level — facts from the method.gg class guides, shown as a card and used by the AI.",
      "Quests: smart order — turn-ins first, then the best level fit; toggle back to raw log order.",
      "Quests: level-up ETA — XP to next level, how many quests like yours that is, and a rough hour estimate.",
      "Quests: NEW badge on quests you picked up since your last visit to the site.",
      "Quests: dungeon quests get a 🏰 chip and a 'Post LFM' button that posts to the Guild Board.",
      "Quest Helper AI: 'Safe to drop' list — grey quests that are pure XP waste.",
    ],
  },
  {
    version: "0.8.28",
    date: "2026-11-19",
    entries: [
      "Quests: 'Where to go next' — zone route for your level and race, from community leveling guides (zones only, facts only).",
      "Quest Helper AI now knows the leveling route, so it can tell you where to head when your quest log is empty.",
    ],
  },
  {
    version: "0.8.27",
    date: "2026-11-19",
    entries: [
      "Quests tab (new): your quest log on the website — levels, difficulty colors, objective progress, and which quests are ready to turn in.",
      "Quest Helper AI: tells you what to do next, what to turn in now, and what to avoid (grey XP, group-only, escort chains).",
      "Bag tracking: quest items already sitting in your bags are marked 🎒 so you know you can turn in.",
      "Helper 0.7.4: uploads your quest log — updates itself automatically.",
    ],
  },
  {
    version: "0.8.26",
    date: "2026-11-19",
    entries: [
      "Roster: sort any column (click the header) plus search, class filter and an online-only toggle.",
      "Roster: an 'In game now' strip with avatars, and a green ring on characters who are online.",
      "Roster: gold per character, profession skill chips, level bars to 60, 🥇🥈🥉 on the top 3 iLvl, and a ⚠️ badge when a character hasn't synced in a week.",
      "Roster: class composition chart with bars and percentages, plus a guild /played card (mains vs alts).",
      "Roster: copy button — paste the whole roster into Discord or the forums.",
      "Armory: fixed the left gear column spacing so both sides sit evenly against the 3D viewer.",
    ],
  },
  {
    version: "0.8.25",
    date: "2026-11-19",
    entries: [
      "Guides: your skill level shows in the guide — progress bar plus what it costs to reach 300 from where you are.",
      "Guides: Buy List — every shopping tier aggregated, minus what's already in our bags, with a copy button for in-game shopping.",
      "Click any item (guides, auction tables) for a price popup: cheapest now, 7-day average, sales and a price chart.",
      "Guild Board (new tab): crafting orders — post what you need, claim it, mark it done; and events with Going/Maybe/Can't sign-ups.",
      "Roster: green dot shows who is in game right now (helper heartbeats).",
      "Dashboard: guild gold total + epic mount fund progress bar.",
      "The AI now writes a weekly \"Week in review\" announcement every Sunday evening.",
    ],
  },
  {
    version: "0.8.24",
    date: "2026-11-19",
    entries: [
      "Guides: live auction prices — every shopping list and route shows today's cheapest price, and each tier totals what the full run will cost.",
      "Guides: tick off tiers as you level — your progress is remembered in your browser.",
      "Guides: shows who in the guild has the profession, and marks reagents we already have in our bags (✓).",
      "Deal badges on reagents priced 20%+ under their 7-day average.",
      "The site now uses the full width of your screen — guides, tables and the roster breathe.",
    ],
  },
  {
    version: "0.8.23",
    date: "2026-11-19",
    entries: [
      "Auction House: My bags — see what's sitting idle in your bags and what it's worth at today's prices (needs the addon + helper).",
      "Helper 0.7.2: uploads bag contents — updates itself automatically.",
    ],
  },
  {
    version: "0.8.22",
    date: "2026-11-19",
    entries: [
      "Auction House: Farming tab — what our professions should farm right now, ranked by daily market value, with zone hints from the guides.",
      "Listings and Crafting: 'Only ours' filter shows just what our guild can gather or craft.",
      "Deal alerts: a badge on the Auction House tab counts watched items currently on sale.",
      "The AI advisor now refreshes itself automatically (a few times a day).",
    ],
  },
  {
    version: "0.8.21",
    date: "2026-11-19",
    entries: [
      "Auction House: Money makers — flipping opportunities ranked by daily profit, plus vendor snipes (buy below vendor price).",
      "Crafting: sort by demand × profit to see what actually sells, not just what looks profitable.",
    ],
  },
  {
    version: "0.8.20",
    date: "2026-11-19",
    entries: [
      "Auction House: star items (★) to a personal watchlist with current price, deal status and a 7-day price trend.",
      "Auction House: 7-day sparklines on Deals and Listings — fake price spikes are visible at a glance.",
    ],
  },
  {
    version: "0.8.19",
    date: "2026-11-19",
    entries: [
      "MunkeHub AI: the Auction House now has an AI advisor — what to sell, what to farm, what to avoid, and epic mount progress.",
      "Suspicious prices are flagged with ⚠️ when someone listed far too high and skewed the averages.",
      "Characters now sync their professions and gold (addon update needed for full data).",
    ],
  },
  {
    version: "0.8.18",
    date: "2026-11-19",
    entries: [
      "New Auction House tab: live prices for our realm (Horde · RPPVP · EU) — deals, best things to sell, searchable listings and crafting profits. Refreshed hourly.",
    ],
  },
  {
    version: "0.8.17",
    date: "2026-11-19",
    entries: [
      "Guides: profession selector chips + collapsible sections (ranks, shopping list, route, trainers).",
    ],
  },
  {
    version: "0.8.16",
    date: "2026-11-19",
    entries: [
      "Guides tab now covers all professions: Alchemy, Blacksmithing, Enchanting, Engineering, Leatherworking, Tailoring, Mining, Herbalism, Skinning, First Aid and Fishing.",
    ],
  },
  {
    version: "0.8.15",
    date: "2026-11-19",
    entries: [
      "New Guides tab: Cooking 1-300 profession guide — ranks, shopping lists, leveling route, trainers (Alliance + Horde).",
    ],
  },
  {
    version: "0.8.14",
    date: "2026-11-19",
    entries: [
      "New Talents tab: full talent trees with points, rank badges and spell tooltips on hover — same look as the armory.",
    ],
  },
  {
    version: "0.8.13",
    date: "2026-11-18",
    entries: [
      "Gear icons now show WoW item tooltips on hover (Wowhead data — works for custom Forever items).",
      "The 3D character model is interactive: drag to rotate, scroll to zoom — same viewer as the armory.",
    ],
  },
  {
    version: "0.8.12",
    date: "2026-11-18",
    entries: [
      "Armory-style character sheet: 3D character model, gearscore, quality-bordered gear icons with item levels.",
    ],
  },
  {
    version: "0.8.11",
    date: "2026-11-18",
    entries: [
      "Gear now laid out exactly like the in-game character sheet (all 19 slots: shirt, tabard, rings, trinkets, ranged).",
    ],
  },
  {
    version: "0.8.10",
    date: "2026-11-18",
    entries: [
      "Paper-doll gear layout and avatar padding.",
    ],
  },
  {
    version: "0.8.9",
    date: "2026-11-18",
    entries: [
      "Characters now show first and last name (WoW: Forever surnames).",
      "New avatars: specialization icon, falling back to class icon.",
    ],
  },
  {
    version: "0.8.8",
    date: "2026-11-18",
    entries: [
      "Fixed the file-ID extraction bug that left gear icons blank.",
    ],
  },
  {
    version: "0.8.7",
    date: "2026-11-18",
    entries: [
      "All gear icons now show — including WoW: Forever custom items.",
    ],
  },
  {
    version: "0.8.6",
    date: "2026-11-18",
    entries: [
      "Fixed the server dropping item IDs — gear icons now appear on the roster.",
    ],
  },
  {
    version: "0.8.5",
    date: "2026-11-18",
    entries: [
      "Gear icons now resolve correctly (item ID → icon lookup on the server).",
    ],
  },
  {
    version: "0.8.4",
    date: "2026-11-18",
    entries: [
      "Fixed item icons, item levels, spec and played time — the add-on now uses the correct game APIs.",
    ],
  },
  {
    version: "0.8.3",
    date: "2026-11-18",
    entries: [
      "Fixed item icons not showing on character gear cards.",
      "Added this changelog and a clearer version display.",
    ],
  },
  {
    version: "0.8.2",
    date: "2026-11-18",
    entries: [
      "Version numbers now shown in the footer (website + API).",
      "First attempt at fixing item icons.",
    ],
  },
  {
    version: "0.8.1",
    date: "2026-11-18",
    entries: ["Item icons added to the gear cards."],
  },
  {
    version: "0.8.0",
    date: "2026-11-18",
    entries: [
      "Owner labels removed — everyone is equal on the roster.",
      "Characters are now tracked by name + realm (no duplicates).",
      "Friends can now use the website directly over the internet.",
    ],
  },
  {
    version: "0.7.1",
    date: "2026-11-17",
    entries: [
      "Fixed character details not loading.",
      "Helper asks for the server address the first time you run it.",
    ],
  },
  {
    version: "0.7.0",
    date: "2026-11-17",
    entries: [
      "New guild dashboard with live stats (characters, levels, item levels).",
      "Click a character row to see spec, zone, played time and gear.",
      "Class emblems next to every character.",
    ],
  },
  {
    version: "0.6.1",
    date: "2026-11-17",
    entries: ["MunkeHub Admin app — mint, list and revoke tokens locally."],
  },
  {
    version: "0.6.0",
    date: "2026-11-17",
    entries: ["The helper now updates itself — you never need to download it again."],
  },
  {
    version: "0.5.0",
    date: "2026-11-17",
    entries: [
      "Guild relay: your stats sync through Emil in-game — friends only need the add-on.",
      "Download button with a step-by-step Setup Guide.",
    ],
  },
  {
    version: "0.3.0",
    date: "2026-11-17",
    entries: ["Announcements board — guild news posted to the website."],
  },
  {
    version: "0.2.0",
    date: "2026-11-17",
    entries: ["First character roster with levels and classes."],
  },
];