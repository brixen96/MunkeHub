// MunkeHub changelog — shown on the website's Changelog tab.
// Newest first. Keep entries short and guild-friendly (plain English).
export const CHANGELOG = [
	{
		version: "0.8.80",
		date: "2026-12-14",
		entries: [
			"New PvP tab — Munkeklubben is a PVP guild, so the site now tracks the battlefield.",
			"Honor leaderboard: lifetime honor, honor earned today, honorable kills, PvP rank, killing blows, deaths, K/D and battleground record per character.",
			"Kill feed: kills and deaths the addon witnessed in your combat log, with zone and time.",
			"Nemesis and prey boards: who kills the guild most, and who the guild kills most. Your own record shows your personal nemesis and prey.",
			"Battleground results: map, win/loss, your killing blows and deaths, captured automatically when you leave a battleground.",
			"Zone heatmap: which zones the guild fights in most, green for kills and red for deaths.",
			"PvP readiness: flags empty gear slots and slots far below a character's average item level.",
			"The addon reads honor, HK, rank and the battleground scoreboard from the game, and parses the combat log chat tab for kills (the combat log event API is blocked for addons on this client).",
			"Honest limits: Classic PvP rank titles and arena teams do not exist on Forever, so the page shows the rank name the client does expose and no arena data.",
		],
	},
	{
		version: "0.8.79",
		date: "2026-12-14",
		entries: [
			"The helper now reports its own health to the server, so the Helper badge works from any device — not just the PC running the helper.",
			"If your helper is failing (bad token, server down, unreadable file), the badge turns red and the tooltip shows the exact error and which upload failed.",
			"The helper reports the moment something changes — a successful sync or a failure — plus a keepalive every minute so you can tell a quiet helper from a dead one.",
			"Hover the badge to see the helper version, the file it watches, the API address, the sync count and the last sync time.",
		],
	},
	{
		version: "0.8.78",
		date: "2026-12-14",
		entries: [
			"New in-game settings panel: Game Menu → Options → AddOns → MunkeHub. Five toggles, all applied instantly with no reload.",
			"Auto-scan the auction house: when you open the AH and the 15-minute cooldown is ready, the scan starts by itself.",
			"Live sync toggle: turn the 30-second disk write off if you ever see stutter.",
			"Snipe alerts toggle: silence the toast and sound without losing the price tracking.",
			"Minimap button toggle: hide it if you do not want it on your minimap.",
			"Bag tooltips: hover any item in your bags to see what the last auction house scan says it is worth.",
		],
	},
	{
		version: "0.8.77",
		date: "2026-12-14",
		entries: [
			"The addon now writes your character data to disk every 30 seconds while you play — no more waiting for /reload or logout. Level-ups, gold changes, zone changes, bag changes, gear changes and profession changes flush immediately.",
			"The helper checks the file every 3 seconds instead of 10, so a change in game reaches the website in about 1-2 seconds.",
			"The website refreshes faster too: who is online every 15s, the guild pulse every 20s, the Gold tab every 15s, and the helper badge every 10s.",
			"The helper badge now says 'live' when the helper is actively checking, so you can tell at a glance that the pipeline is running.",
			"/mh status now shows whether live flush is working, how many flushes have happened and when the last one was.",
		],
	},
	{
		version: "0.8.76",
		date: "2026-12-14",
		entries: [
			"The helper now reports its own health. When you open the site on the same PC as the helper, a small badge in the header shows whether it is syncing, how long ago the last sync was, and the exact error if something failed.",
			"Hover the badge to see the helper version, which SavedVariables file it watches, the API address and the sync count.",
			"The badge only appears when the helper is reachable — guild members on the public link see nothing different.",
		],
	},
	{
		version: "0.8.75",
		date: "2026-12-13",
		entries: [
			"The addon now has a guild roster window: /mh roster (or left-click the new minimap button) lists every guild member it has heard from — level, class, professions, gold and item level. Click a column header to sort.",
			"New minimap button: left-click opens the roster, right-click opens the auction house scan window. Drag it around the minimap ring.",
			"Sniper alerts in game: when a watched item drops to or under the target price you set on the website, the addon flashes a toast and plays a sound while the auction house is open.",
			"The helper now sends your alert targets to the addon, so the in-game snipe toast knows your price.",
		],
	},
	{
		version: "0.8.74",
		date: "2026-12-12",
		entries: [
			"The MunkeAI chat window is bigger now — more room to read long answers without scrolling.",
			"The floating 🤖 button hides while the chat is open, so it no longer sits on top of the window. Use the ✕ in the window's header to close it.",
		],
	},
	{
		version: "0.8.73",
		date: "2026-12-12",
		entries: [
			"MunkeAI now autocompletes item and quest names as you type. Start typing 'Benedi' and it offers 'Benediction' — press Tab or click to accept.",
			"It suggests items from the auction house catalog, quests from every synced quest log, and item names people asked for on the Guild Board.",
			"Arrow keys move through the list, Tab or Enter accepts, Escape closes it. Only the word you are typing is replaced, so the rest of your sentence stays.",
		],
	},
	{
		version: "0.8.72",
		date: "2026-12-12",
		entries: [
			"MunkeAI is now a floating chat window in the bottom-right corner instead of its own tab. Press the 🤖 button to open it, and keep browsing any tab while you talk to it.",
			"The window remembers your conversation when you close and reopen it, and shows a red badge when a reply arrives while it is closed.",
			"On phones the window becomes a full-width sheet so it stays readable.",
		],
	},
	{
		version: "0.8.71",
		date: "2026-12-11",
		entries: [
			"New tab: 🤖 MunkeAI — a chat assistant you can ask anything about WoW: Forever or the guild. Leveling routes, professions, what to do next, who can craft something, where to farm.",
			"It knows the live guild: roster, professions, gold, who is online, events and open crafting orders.",
			"Pick your character in the header and tick 'Tailor answers' — MunkeAI then sees your level, class, spec, professions, quest log, next unlocks and where to level next.",
			"Guests can use it too, just without the personal character context.",
			"Powered by DeepSeek V4.1 Flash via OpenRouter. It can be wrong — verify game facts in game.",
		],
	},
	{
		version: "0.8.70",
		date: "2026-12-10",
		entries: [
			"Level-ups now show up in the Guild pulse: 'Kragor reached level 42'. The site remembers each character's level, so it can tell when someone gains one.",
			"New 'Progress' filter on the pulse, so you can see just the level-ups.",
			"Clicking a level-up jumps to that character's row in the roster and flashes it.",
			"The pulse now refreshes itself every minute while you are on the Guild Roster — no need to reload the page. It stops polling when you switch tabs.",
		],
	},
	{
		version: "0.8.69",
		date: "2026-12-10",
		entries: [
			"Guild pulse rows are now clickable: click a journal, scene, lore entry, profile, order, LFM group, event or announcement and the site jumps straight to it and flashes the card.",
			"Filter chips on the pulse: All / Roleplay / Board / News — see only the part of the guild you care about.",
			"A 'N new' badge highlights everything posted since your last visit, so you can tell at a glance what changed while you were away.",
			"Fixed every 'x ago' and date on the site: timestamps were being read as local time instead of UTC, so they were off by your timezone offset (a journal written a minute ago showed '1h ago').",
		],
	},
	{
		version: "0.8.68",
		date: "2026-12-10",
		entries: [
			"New 'Guild pulse' feed on the Guild Roster: a running list of what the guild has actually been doing — journals written, scenes logged, lore added, RP profiles, crafting orders, LFM groups, events and announcements — newest first.",
			"It is built from data the site already had, so it works retroactively: everything posted before today shows up too.",
			"Public and read-only — no new buttons, nothing to maintain.",
		],
	},
	{
		version: "0.8.67",
		date: "2026-12-09",
		entries: [
			"New 'Your character' panel at the top of the Guild Roster: pick your character and the site shows YOUR level progress, gold, bag value, quests done, ledger net and gold/hour — instead of only guild-wide numbers.",
			"It also lists your next quests to do, what you unlock in the next 10 levels, your professions and where to level next.",
			"Guests and visitors without a character still see the normal guild dashboard.",
		],
	},
	{
		version: "0.8.66",
		date: "2026-12-09",
		entries: [
			"Fixed the helper opening the wrong address: it pointed the browser at the API port (4711) instead of the website (4712), which showed '404 page not found'. Helper 0.8.4 now derives the website address from the API address.",
			"Opening the API port in a browser now explains where the website is instead of showing a bare 404.",
		],
	},
	{
		version: "0.8.65",
		date: "2026-12-09",
		entries: [
			"Fixed auto-login from the guild link: browsers block a public page from reaching the helper on your own PC, so the helper now opens the site with your token instead. Start the helper and the site signs you in automatically.",
			"Helper 0.8.3: opens the website with your token at startup (use -noopen to skip). The token is passed in the URL fragment, which never reaches the server and is removed from the address bar immediately.",
		],
	},
	{
		version: "0.8.64",
		date: "2026-12-08",
		entries: [
			"The header now greets you by name: 'Hello, Thrakmar Doomhammer' — so you can always tell at a glance which character the site is tailored to.",
			"Guests see 'Browsing as guest' instead, and the header stays tidy on one line at any width.",
		],
	},
	{
		version: "0.8.63",
		date: "2026-12-08",
		entries: [
			"The monkey in the header is now your character's avatar — one glance and you know exactly who you are signed in as. Hover it to see the name.",
			"Guests still see the guild monkey, so it is always obvious when the site is not personalised.",
		],
	},
	{
		version: "0.8.62",
		date: "2026-12-08",
		entries: [
			"First visit now asks who you are: a welcome pop-up lists your characters — pick one and the whole site tailors itself to you.",
			"Not in the mood to pick? Choose 'Just browsing' and use the site as a guest — everything is readable, just not personalised.",
			"You can switch between your characters and Guest any time from the 'Playing as…' picker in the header.",
		],
	},
	{
		version: "0.8.61",
		date: "2026-12-08",
		entries: [
			"The site now knows who you are: pick your character once in the header ('Playing as…') and it follows you everywhere — quest helper, bags, the AI coach and your posts all default to that character.",
			"Your character is highlighted in the guild roster with a 'you' badge, so you can always spot yourself.",
			"Your choice is saved on the server, so it follows you to any browser or PC — no need to pick again.",
		],
	},
	{
		version: "0.8.60",
		date: "2026-12-08",
		entries: [
			"New 🤖 AI Roleplay Coach on the Roleplay page: stuck on what to say? Ask it and get 2-3 lines you can paste straight into the game, plus a short RP tip.",
			"The coach reads your character profile and your recent in-game chat — say, yell, emote, party, raid, guild and whisper — so its suggestions fit the scene you are actually in.",
			"Your chat is private: only you can see it, it is deleted after 30 minutes, and you can turn it off any time with /mh chatlog in game.",
			"Addon 0.8.53 turns on WoW chat logging at login so the helper can read it. Helper 0.8.2 uploads new chat lines while you play.",
		],
	},
	{
		version: "0.8.59",
		date: "2026-12-07",
		entries: [
			"Journals, scenes and lore entries are now yours: only the member who wrote an entry can delete it — everyone can still read them, and lore stays editable by anyone (wiki style).",
			"The ✕ button only appears on entries you own, so nobody deletes a guildmate's story by accident.",
		],
	},
	{
		version: "0.8.58",
		date: "2026-12-02",
		entries: [
			"New to roleplay? One click writes your whole character profile: '✨ Write my profile with AI' builds a full draft from your character's real game data (race, class, level, zone, professions) and shows it as a preview — read it, tweak it, then use or discard.",
			"The profile form now pre-selects your character automatically — nothing to pick by hand.",
		],
	},
	{
		version: "0.8.57",
		date: "2026-12-02",
		entries: [
			"The site now knows who you are: with the helper running, your name is picked automatically and the Roleplay forms only offer YOUR characters to write as.",
			"Character profiles are yours: only the member who wrote a profile can edit or delete it — everyone else can read it, nobody can touch it.",
			"Relayed guild members no longer accidentally claim ownership of characters — your own sync always wins.",
		],
	},
	{
		version: "0.8.56",
		date: "2026-12-02",
		entries: [
			"The guild link is now baked in everywhere: the helper defaults to http://87.62.99.97:4712 on first run (just press Enter), and the setup README and guide show it — one link for the whole guild.",
			"Helper 0.8.1: first-run server prompt pre-filled with the guild link.",
		],
	},
	{
		version: "0.8.55",
		date: "2026-12-02",
		entries: [
			"No more pasting tokens: if the MunkeHub helper is running on your PC, the website picks up your member token from it automatically (served on your own machine only — never over the network).",
			"Helper 0.8.0: serves the auto-login endpoint and updates itself as usual.",
			"Admin: a flush command that wipes test characters and sync data for a fresh start (real characters re-sync from the game within minutes).",
		],
	},
	{
		version: "0.8.54",
		date: "2026-12-02",
		entries: [
			"Roleplay page got a ✨ AI button on every writing field — summaries, backstories, appearances, personalities, RP rules, journal entries, scene transcripts and lore. One click drafts a suggestion you can edit or discard before posting (DeepSeek V4 Flash).",
			"The AI sees what you have already written (character, title, current draft) so suggestions fit your entry instead of being generic.",
		],
	},
	{
		version: "0.8.53",
		date: "2026-12-02",
		entries: [
			"New Roleplay tab — our RPPVP home in four sections: character profiles (backstory, appearance, personality, RP rules), in-character journals, a scene archive for played-out encounters, and a collaborative lore wiki for places, factions and history.",
			"Everything is tied to the roster: pick who you're writing as, and posts show both the character and the player. Same trust model as the Guild Board — everyone can read, posting needs your member token.",
			"Lore works like a wiki: same title = edit the existing entry, with categories (Places, Factions, People, Events, Bestiary).",
		],
	},
	{
		version: "0.8.52",
		date: "2026-12-02",
		entries: [
			"Fixed /mh scan hanging forever with no reply: the scan's event listener was consumed by a stray auction house event and never re-armed, so the server's answer went unheard. Scans now re-register every time, show a heartbeat every 20s, and fail loudly after 90s instead of hanging.",
			"Scans now refuse to start with the auction house closed, and report exactly where they are (waiting for server / reading listings / done) — plus a full pipeline report with /mh status: AH window, scan, sniper, and the /reload reminder.",
			"Sniper polls now listen for the correct browse-results event and retry items that never come back (items with no auctions used to be silenced forever).",
			"Helper 0.7.9: -debug flag for verbose logging (every file change, field size, POST timing), plus loud errors where it used to fail silently (sniper id injection, presence).",
		],
	},
	{
		version: "0.8.51",
		date: "2026-12-02",
		entries: [
			"Fixed the helper timing out ('context deadline exceeded') — the previous database fix limited the API to one connection, which could deadlock when a handler ran a second query while reading rows. The busy-wait fix stays; the connection limit is relaxed.",
		],
	},
	{
		version: "0.8.50",
		date: "2026-11-28",
		entries: [
			"Fixed 'database is locked (SQLITE_BUSY)' errors: the API now waits up to 5s for a busy database instead of failing immediately.",
		],
	},
	{
		version: "0.8.49",
		date: "2026-11-28",
		entries: [
			"The Connection indicator now actually detects the in-game auction house window: the addon reports AH open/closed through the helper heartbeat, so the dot turns amber the moment you open the AH and green once live prices arrive.",
		],
	},
	{
		version: "0.8.48",
		date: "2026-11-28",
		entries: [
			"Gold tab now shows a Connection indicator: three dots for MunkeHub (API), the Helper, and the in-game AH — so you can see at a glance which link is down.",
			"If the in-game dot is amber, open the auction house in game to make prices go live.",
		],
	},
	{
		version: "0.8.47",
		date: "2026-11-28",
		entries: [
			"Fixed the Gold tab sometimes showing 'Could not load the gold data.' — the Movers time label crashed the whole load once two scans existed. The page now always shows whatever loaded.",
		],
	},
	{
		version: "0.8.46",
		date: "2026-11-28",
		entries: [
			"Live flips are now TRULY live: while the auction house is open in game, flips reprice every ~60s from the live browse poll (not just the 15-minute full scan). A green dot marks each live-priced row.",
			"The Gold tab auto-refreshes every 30s while it is open — perfect for the second monitor while you play the AH.",
		],
	},
	{
		version: "0.8.45",
		date: "2026-11-28",
		entries: [
			"New Sniper section on the Gold tab: live prices for your watched items, polled in game every minute while the auction house is open — no 15-minute cooldown.",
			"Rows turn green the instant an item is at or under your target. Advisory only: you confirm the buy in game, nothing spends gold on its own.",
			"The 🤖 button asks the AI (free Baidu model) whether a live under-target item is actually worth buying — cached an hour per item.",
			"Addon 0.8.45 + helper 0.7.8: the addon polls the cheap browse query and the helper uploads the live prices; the wanted list is injected while WoW is closed.",
		],
	},
	{
		version: "0.8.44",
		date: "2026-11-28",
		entries: [
			"Gold tab: net worth card (gold + bags value + queued buys) and a scan cooldown countdown so you know when the next scan is allowed.",
			"New Movers section: the biggest price drops since your previous scan — the real flip signal, not just what is cheap.",
			"Live flips got filters: only items that actually sold in 24h, plus a minimum profit threshold.",
			"Ledger now shows real gold/hour, average sale and your best day by net.",
			"Buy list shows how many you already have in guild bags, and one click logs a purchase to the ledger.",
			"Craft Planner: the 🛒 button queues every missing reagent on the Gold buy list in one click.",
		],
	},
	{
		version: "0.8.42",
		date: "2026-11-28",
		entries: [
			"Global search now also finds trainers and vendors (from every profession guide), not just items and recipes.",
		],
	},
	{
		version: "0.8.41",
		date: "2026-11-28",
		entries: [
			"Global search dropdown now shows above the tab bar (was clipped behind it).",
		],
	},
	{
		version: "0.8.40",
		date: "2026-11-28",
		entries: [
			"Global search box in the header — type once to find items, recipes, NPCs/vendors, quests and guild characters. Items and recipes link straight to Wowhead.",
		],
	},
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