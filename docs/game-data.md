# MunkeHub — What we can fetch from the game

Overview of everything the addon can read from WoW: Forever and push to the
website. Written 2026-11-17, based on the standard WoW addon API — some APIs
may differ in Forever (custom Classic fork), so verify in-game before
building on them (`/dump FunctionName`).

**Hard constraints (always):**
- ❌ **No HTTP from the addon** — everything goes through SavedVariables → helper → API
- ⏱️ Data only exists while the game runs; SavedVariables hit disk on `/reload` or logout
- 📡 Guild relay messages are small (~240 bytes each) and throttled — big data must go through the helper, not `CHAT_MSG_ADDON`
- 👁️ Only what the addon can see on *your* client (your character, guild roster, group members)

---

## ✅ Already used (v0.5+)

| Data | API | Used for |
|------|-----|----------|
| Name, realm, race, class, level | `UnitName`, `GetRealmName`, `UnitRace`, `UnitClass`, `UnitLevel` | Roster |
| Item level | `GetAverageItemLevel` | Roster |
| Owner label | `/mh label` (SavedVariables) | Grouping characters per member |

---

## 🎮 Character core

| Data | API (standard WoW) | Website idea |
|------|--------------------|--------------|
| Specialization / spec | `GetSpecialization`, `GetSpecializationInfo` | Show spec in roster (e.g. "Brix — Shadow") |
| Talents | `C_SpecializationInfo.GetConfigID`, talent tree APIs | Talent build pages, compare builds |
| Played time | `GetPlayedTime` | "Veteran" badges, activity stats |
| Rest/XP state | `GetRestState`, XP to next level | Leveling progress bars for alts |
| Titles | `GetNumTitles`, `GetTitleName` | RP flair on profiles |
| Current location | `GetZoneText`, `GetSubZoneText` | "Where is everyone now" map |
| Coordinates | `GetPlayerMapPosition` | Live map (needs frequent sync) |

## ⚔️ Gear & equipment

| Data | API | Website idea |
|------|-----|--------------|
| Equipped items (slot, name, ilvl, quality) | `GetInventoryItemLink`, `GetInventoryItemID` | Full gear page per character, slot-by-slot |
| Item stats on gear | `GetItemStats` | Gear analysis, best-in-slot checks |
| Equipment manager sets | `C_EquipmentSet` | Show saved sets (PvP/raid) |
| Transmog appearance | `C_TransmogCollection` | Cosmetic showcase (big data — helper only) |
| Bags / bank contents | `GetContainerItemInfo` | Guild bank overview, alt gear lookup |

## 📈 Progression

| Data | API | Website idea |
|------|-----|--------------|
| Raid boss kills | `GetAchievementInfo` (raid achievements) / `GetLootSpecialization` | Progress tracker: "Molten Core 8/10" |
| Mythic+ rating & best runs | `C_ChallengeMode` | M+ ladder, weekly bests |
| PvP rating (2v2/3v3/RBG) | `GetPersonalRatedInfo` | PvP ladder |
| Honor level | `GetHonorLevel` | PvP showcase |
| Quest log | `GetNumQuestLogEntries` | Alt questing progress |
| Achievements (points, recent) | `GetTotalAchievementPoints`, `GetAchievementInfo` | Achievement showcase, "rare" badges |

## 🏦 Economy

| Data | API | Website idea |
|------|-----|--------------|
| Gold on character | `GetMoney` | Wealth ranking (⚠️ privacy — maybe officer-only) |
| Currencies (badges, tokens) | `GetCurrencyInfo` | "What do I still need" tracker |
| Professions + skill level | `GetProfessions`, `GetProfessionInfo` | Crafting directory: "who can make X?" |
| Auction house (own listings) | `C_AuctionHouse` | Guild crafting orders (limited) |

## 🏰 Guild data (read anytime — no group needed)

| Data | API | Website idea |
|------|-----|--------------|
| Guild roster: name, class, rank, note, officer note, zone, **online status** | `GetGuildRosterInfo` | **Live roster with online dots** — big win, works even when members don't have the addon |
| Guild rank permissions | `GetGuildRankInfo` | Rank display |
| Guild news/events feed | `GetGuildEventInfo` | Auto news: "X reached level 60" |
| Guild bank tabs | `GetGuildBankInfo` (if permitted) | Bank overview |
| Guild MOTD | `GetGuildRosterMOTD` | Show on website header |
| Guild bank money | `GetGuildBankMoney` | Guild funds display |

> 💡 **Big insight:** the guild roster API gives us **everyone's online status,
> level, class and rank** from *your* client alone — no addon needed on their
> side. That's a live member list for free (synced while you're online).

## 👥 Social / group

| Data | API | Website idea |
|------|-----|--------------|
| Group/raid members + roles | `GetNumGroupMembers`, `UnitGroupRolesAssigned` | "Who's in the raid right now" |
| Friends list | `GetNumFriends`, `GetFriendInfo` | Alt tracking (if friends are alts) |
| Chat messages (guild/officer) | `CHAT_MSG_GUILD` etc. | ⚠️ RP server — chat logs are sensitive; only with clear consent, maybe just keyword highlights ("raid tonight") |
| **Chat log file** | `LoggingChat(true)` → `Logs/WoWChatLog.txt` | ✅ **AI RP coach (v0.8.60)** — helper tails the file, uploads say/yell/emote/party/raid/guild/whisper. Private per member, 30-min TTL. Officer chat excluded. |

## 📡 Communication (addon messages — already used for relay)

| Channel | Use |
|---------|-----|
| `CHAT_MSG_ADDON` guild broadcast | ✅ Stats relay (v0.5) |
| Addon message channels | Future: live sign-ups ("I'm in for raid"), polls, loot council votes — all in-game, no website needed |
| Addon message limits | ~240 bytes/message, throttled — send small events, not bulk data |

---

## 💡 My ideas beyond raw data (features)

1. **Live online roster** — guild roster API → green dots on the website (works with just you online)
2. **Event calendar + sign-ups** — raid nights, who's coming; sign-ups via addon message or website
3. **Progress tracker** — boss kills per raid tier, guild bests
4. **Crafting directory** — "who has Alchemy 300?" from professions data
5. **Alt tracker** — one member, many characters (already supported by `owner` label)
6. **Loot council / DKP** — loot history + points (needs officer workflow design)
7. **RP profiles** — RPPVP server: character bios, RP stories, titles (fits the server culture)
8. **Attendance log** — who showed up to raids (parse guild events or manual officer marks)
9. **Weekly digest** — auto-announcement: levels gained, new members, raid results
10. **In-game sign-up slash command** — `/mh signup friday` → broadcasts to guild → website shows the list

## ⛔ Not possible (don't plan on these)

| Idea | Why not |
|------|---------|
| Addon does HTTP directly | WoW blocks all network calls from Lua |
| Data while game is closed | Addon only runs inside the client |
| Other players' private data | Only what the API exposes to your client |

---

## 🤖 AI RP coach pipeline (v0.8.60)

```
WoW client ──LoggingChat(true)──> Logs/WoWChatLog.txt
                                        │ tail (5s poll, byte offset)
                                        ▼
                              helper.exe ──POST /rp/chatlog──> API (SQLite, 30-min TTL)
                                                                      │
Roleplay page ──POST /rp/coach {character, question}──────────────────┤
                                                                      ▼
                                                          OpenRouter (DeepSeek v4-flash)
                                                                      │
                              {reply, suggestions[], tip} <───────────┘
```

**Channels captured:** say, yell, emote, party, raid, guild, whisper.
**Excluded:** officer, trade, general, system messages.

**Privacy rules:**
- Lines are stored per `token_id` — only the member who uploaded them can read them.
- Pruned after 30 minutes on every upload; hard cap 300 lines per member.
- `/mh chatlog` in game turns logging off (and the addon stops re-enabling it).
- The coach only ever sees the requesting member's own lines.

**⚠️ Verify in game:** WoW may buffer the chat log and flush it on `/reload` or
logout rather than writing every line live. The tailer handles both (it reads
whatever has appeared), but run the helper with `-debug` and watch the
`chatlog: file N bytes` lines to see how live it actually is.

---

## 🧙 "Your character" dashboard (v0.8.67)

One call — `GET /api/v1/me/dashboard?name=First` (member token required) —
returns everything about the character the member picked on the site. It is
the personalised replacement for the generic guild stat cards at the top of
the Guild Roster.

```
characters  ─┐
quest_logs  ─┤
bags        ─┼──> meDashboard() ──> {character, online, quests, next_quests,
presence    ─┤                       bags, ledger, professions, rp_profile,
gold_ledger ─┤                       unlocks, talent, route}
rp_profiles ─┘
```

| Field | Source | Shown as |
|---|---|---|
| `character` | `characters` | name, level, race/class/spec, zone, iLvl, gold |
| `online` | `presence` (< 3 min) | "● In game now" / "○ Offline" |
| `quests` | `quest_logs` | XP bar (xp / xp_max), quests done / total |
| `next_quests` | `quest_logs` | "Do next" — 5 lowest-level open quests |
| `bags` | `bags` × market | bag value in gold + item count |
| `ledger` | `gold_ledger` | net + gold/hour for this character |
| `professions` | `characters.prof_levels` | "Tailoring 225, Enchanting 5" |
| `unlocks` | `unlocks.go` | "Coming up" — next 10 levels of spells |
| `talent` | `talents.go` | talent hint for the level bracket |
| `route` | `leveling.go` | "Level here" — zones for the level |

**Ownership:** the character must be synced under the caller's `token_id`
(404 otherwise) — nobody can read another member's private dashboard.
**Guests** and visitors without a token see the normal guild dashboard only.

| Real-time push to website | Chain is: game → SavedVariables (on reload/logout) → helper → API |
| Reading *their* SavedVariables | Each player's file is on their own PC — only their helper can read it |

---

## 💓 Guild pulse — activity feed (v0.8.68)

`GET /api/v1/activity?limit=30&since=…` (public, no token) returns one merged,
newest-first list of what the guild has been doing. **Derived, not stored** —
there is no `activity` table and no write hooks, so it works retroactively on
data that already exists and can never drift out of sync.

```
rp_journals   ─┐
rp_scenes     ─┤
rp_lore       ─┤
rp_profiles   ─┼──> UNION ALL ──> ORDER BY at DESC ──> {items:[{kind, icon,
orders (craft)─┤                                        actor, text, subject, at}]}
orders (LFM)  ─┤
events        ─┤
announcements ─┘
```

| kind | icon | text | actor |
|---|---|---|---|
| `journal` | 📖 | wrote a journal | character / author |
| `scene` | 🎭 | logged a scene | author / participants |
| `lore` | 📜 | added lore | author |
| `profile` | 🧙 | wrote an RP profile | character |
| `order` | 🔨 | needs crafted | wanted_by |
| `lfm` | 👥 | is looking for more | wanted_by |
| `event` | 📅 | scheduled an event | — |
| `announcement` | 📣 | posted an announcement | — |
| `levelup` | ⭐ | reached level N | character |

**Timestamps** are converted from SQLite's `"YYYY-MM-DD HH:MM:SS"` (UTC) to
RFC3339 with a `Z` suffix — without that the browser parses the bare string as
*local* time and every row shows the wrong "x ago". `since` accepts either
format. `limit` is clamped to 1–200 (bad values fall back to 30).

**Adding a source** = one more `UNION ALL` branch + one entry in `pulseMeta`.

### Clickable rows + filters (v0.8.69)

Each item carries a `ref` — the row id, or the character name for profiles.
The website uses it to jump to the source:

| kind | `ref` | jump target |
|---|---|---|
| `journal` / `scene` / `lore` | row id | Roleplay → Journals / Scenes / Lore |
| `profile` | character name | Roleplay → Characters |
| `order` / `lfm` / `event` | row id | Guild Board → Orders / LFM / Events |
| `announcement` | row id | Announcements |
| `levelup` | row id | Guild Roster (scrolls to the character row) |

Every target card carries `data-pulse-ref="<kind>:<ref>"`. Clicking a pulse row
switches tab + sub-tab, loads the data if needed, then scrolls the card into
view and flashes it (`.pulse-flash`).

**Filter chips** (`All` / `Roleplay` / `Board` / `News`) are pure client-side
filtering of the same feed — no extra requests.

**"N new" badge:** the newest item's timestamp is stored in
`localStorage.munkehub_pulse_seen` when the member leaves the Roster tab.
Anything newer is highlighted and counted on the next visit.

**Auto-refresh (v0.8.70):** while the Roster tab is visible the site polls
`/activity` every 60s (`startPulseLive` / `stopPulseLive`). The timer is
started/stopped by the `tab` watcher and skips ticks when `document.hidden`,
so a background tab costs nothing.

### ⭐ Level-ups (v0.8.70)

The one pulse source that **cannot** be derived: `characters.level` is
overwritten on every sync, so the old value is gone by the time anyone reads
it. `upsertChar` therefore reads the previous level *before* the upsert and
writes a `level_ups` row when a known character gains levels.

```
level_ups (id, name, realm, level, at)
```

| Rule | Why |
|---|---|
| `prevLevel == 0` → no row | First sighting: nothing to compare against, so a brand-new character does not announce "reached level 42". |
| `in.Level > prevLevel` → row | Only gains count. A level *down* (deleted/re-created character) logs nothing. |
| One row per sync | A jump from 40 → 45 logs one row at 45, not five. |

The feed renders it as `⭐ Kragor reached level 42` (no quoted subject — the
level is part of the sentence).

### ⚠️ Timezone rule (applies site-wide)

SQLite stores UTC as `"YYYY-MM-DD HH:MM:SS"`. **JS parses a bare string like
that as LOCAL time**, so every relative time was off by the timezone offset.
The frontend now normalises through `parseServerTime()` (appends `Z` to bare
timestamps) before `fmtAgo()` / `formatDate()`. Any new endpoint returning a
raw SQLite timestamp is handled automatically by those two helpers — but if you
add a *new* date formatter, route it through `parseServerTime()` too.

---

## Suggested next steps (by value/effort)

| Feature | Value | Effort | Note |
|---------|-------|--------|------|
| Live online roster (guild API) | 🔥 high | low | Works with only Emil online |
| Spec + gear in roster | 🔥 high | low | One more field in syncJSON |
| Event sign-ups | high | medium | Addon command + API table + website section |
| Progress tracker | medium | medium | Needs achievement parsing |
| Crafting directory | medium | low | Professions field in syncJSON |
| RP profiles | high (RP server!) | medium | Text fields, officer-editable |
---

## 🤖 MunkeAI — guild chat assistant (v0.8.71)

`POST /api/v1/ai/chat` — a plain chat endpoint (prose out, not JSON) that
answers anything about WoW: Forever and about this guild.

```
browser ──POST /ai/chat {messages[], character?, tailored?}──> API
                                                                 │
                                    3-layer grounded system prompt
                                    1. static game facts (level cap, zones, routes)
                                    2. live guild data (roster, gold, events, orders)
                                    3. ONE character's private data (token only)
                                                                 │
                                                    OpenRouter (DeepSeek V4.1 Flash)
                                                                 │
                                              {reply, model} <────┘
```

**Model:** `deepseek/deepseek-v4.1-flash-1017` (override: `MUNKEHUB_CHAT_MODEL`).
**Key:** reuses `adviceKey()` — `OPENROUTER_API_KEY`, falling back to `OPENAI_API_KEY`.

### Grounding layers

| Layer | Source | Who sees it |
|---|---|---|
| Game facts | `munkeAIGameFacts()` — level cap 60, prof cap 300, Horde races, Forever zones/dungeons, leveling routes from `leveling.go`, guide links | everyone |
| Guild data | `munkeAIGuildContext()` — roster (40 chars), professions union, gold total + mount goal, who is online, events, open orders, latest announcements | everyone |
| Character | `munkeAICharacterContext()` — level, race, class, spec, ilvl, professions, gold, quest log, next unlocks, talent hint, leveling route | **only** when the character is synced under the caller's `token_id` |

### Privacy

- The character block is built with `WHERE name = ? AND token_id = ?`. A token
  that does not own the character gets **no** private block — verified: a second
  token asking about "Kragor" was told "no character is attached to this chat".
- Client-supplied `system` messages are dropped; only `user`/`assistant` pass.
- The last message must be from the user.
- History capped at 20 messages / 4000 chars each / 14000 chars total.

### Rate limit

In-memory sliding window: **40 messages per 10 minutes** per token (or per IP
for guests). Exists to stop a runaway loop burning the OpenRouter key, not to
police anyone. Verified: 45 rapid requests → 36 × 200, 9 × 429.

### Frontend

**Floating chat window (v0.8.72)** — a 🤖 button fixed in the bottom-right
corner opens a chat panel above it. It is *not* a tab, so you can keep
browsing any page while talking to the AI.

| Piece | Behaviour |
|---|---|
| `.ai-fab` | Fixed bottom-right button. Shows ✕ when open, 🤖 when closed. |
| `.ai-fab-badge` | Red counter when a reply arrives while the window is closed. Cleared on open. |
| `.ai-window` | Fixed panel above the button. Conversation survives close/reopen (state lives in the component, not the DOM). |
| Mobile (`≤640px`) | Window becomes a full-width sheet; FAB shrinks and tucks in. |

Chat thread uses minimal safe markdown (`**bold**`, `*italic*`, `` `code` ``,
bullet lists) — HTML is escaped first, so the model can never inject markup
(verified with `<img onerror>` and `<script>` payloads).
"Tailor to <character>" checkbox appears when a character is picked;
guests get the same assistant without personal context.

### Autocomplete (v0.8.73)

`GET /api/v1/ai/autocomplete?q=benedi&limit=8` (public) suggests item and
quest names while you type in the chat box.

| Source | What it gives |
|---|---|
| `ah_cache` `items:%` | every tradeable item the auction poller has seen (name, id, icon, quality, subclass) |
| `quest_logs` | every quest title synced by any character (name, id) |
| `orders` | item names people asked for on the Guild Board |

**Ranking:** exact prefix → word-start prefix → contains; ties broken by
shorter name first. So `benedi` gives `Benediction`, `Benedict's Boots`,
`Benediction of the Light`, then `Staff of Benediction`.

**Frontend:** the word under the caret is looked up (debounced 180 ms, min 2
chars). Arrow keys move, Tab/Enter accepts, Escape closes, click accepts.
Only that word is replaced — the rest of the sentence is untouched.

### Cost

One call per message. System prompt is ~2–4k input tokens (game facts + guild
block), plus the conversation. At DeepSeek V4.1 Flash pricing that is a
fraction of a cent per message — a busy guild day is still pennies.

---

## 🎒 In-game addon UI (v0.8.54)

Three things the addon now shows *inside* the game, all built from data it
already had.

### Guild roster window — `/mh roster`

The addon already receives every guild member's stats through the relay
(`CHAT_MSG_ADDON` → `relayMap` → `relayJSON`). This window parses that JSON
and lists the guild.

| Column | Source field |
|---|---|
| Name (+ surname) | `name`, `last_name` |
| Lvl | `level` |
| Class | `class` |
| Professions | `professions` |
| Gold | `gold` (copper → `12g 40s`) |
| iLvl | `ilvl` |

Click any column header to sort (click again to reverse). The window refreshes
live when a new relay message arrives while it is open. Rows are pooled and
reused, so a 50-member guild costs 50 frames, not 50 per refresh.

**Parser note:** `ParseRelayEntry()` is a real scanner, not a `gmatch` on
`[^,}]+` — a naive pattern breaks on `"professions":"Tailoring,Enchanting"`
because the value itself contains a comma.

### Minimap button

| Action | Result |
|---|---|
| Left-click | Guild roster window |
| Right-click | Auction house scan window |
| Drag | Moves around the minimap ring; the angle is saved in `minimapAngle` |

### Sniper alert toast (in game)

The website's gold alerts already had a target price. Now the helper passes
that target to the addon, and the addon flashes a toast + plays a sound when a
watched item's live price drops to or under it.

```
website gold alert (target, gold)
        │
        ▼
GET /gold/sniper/ids  →  {ids:[…], targets:{id: copper}}
        │
        ▼
helper injectSnipeWanted()  →  SavedVariables snipeWanted + snipeTargets
        │  (only while WoW is closed — the file must not be touched live)
        ▼
addon PollSnipe() → browse results → CheckSnipeAlert(id, price)
        │
        ▼
toast + sound (once per item per 5 min)
```

| Piece | Detail |
|---|---|
| `snipeTargets` | `id → copper` (0 = watch only, no toast). Injected by the helper. |
| `CheckSnipeAlert()` | Fires when `price <= target`; cooldown `SNIPE_ALERT_COOLDOWN` = 300 s per item. |
| Toast | `.MunkeHubSnipeToast` frame, top-centre, auto-hides after 8 s. |
| Sound | `PlaySound(8959)` (checkbox-on), pcall-guarded. |

**API change:** `GET /gold/sniper/ids` now returns `targets` alongside `ids`.
Targets are converted gold → copper (`math.Round(target * 10000)`) so the addon
compares in the same unit as `buyoutAmount`.

---

## 🩺 Helper health badge (v0.8.76)

The helper runs hidden with no window, so there was no way to tell whether it
was working. It now serves its own state on the loopback token server, and the
website shows a badge in the header.

```
helper (hidden)                          browser
  │                                        │
  │  GET 127.0.0.1:4714/status             │
  │ <──────────────────────────────────────┤  probeHelperStatus()
  │                                        │
  └─ {ok, version, file, api, sync_count,  │
      last_sync_at, last_sync_age_seconds, │
      last_sync_ok, last_error,            │
      last_error_endpoint, uptime_seconds} │
                                           ▼
                              .helper-badge (header)
```

| Piece | Detail |
|---|---|
| `helperState` | Mutex-guarded struct in `helper/main.go`. Written by the sync loop, read by the HTTP handler. |
| `recordSync()` | Called after a successful file sync — sets `last_sync_at`, `sync_count++`. |
| `recordError(endpoint, err)` | Called from `postField` on any failed POST — stores the message and endpoint. |
| `GET /status` | Same CORS + loopback-only rules as `/token`. **Never includes the token.** |
| `.helper-badge` | Green dot + "synced 12s ago" when healthy; red dot + "sync failed" when not. |
| Tooltip | Version, watched file, API address, sync count, last sync time, last error. |

**Privacy:** the endpoint binds `127.0.0.1` only, so nothing on the LAN or the
internet can reach it. The badge is `v-if="helperStatus"` — guild members on
the public link never see it, because Chrome's Private Network Access policy
blocks a public page from fetching loopback.

**Verified:** healthy helper → `last_sync_ok: true, sync_count: 1`; bad token →
`last_sync_ok: false, last_error: "API 401: invalid token",
last_error_endpoint: "/api/v1/characters"`. Both states confirmed in the
browser (green "synced 1m ago", red "sync failed").

---

## ⚡ Live pipeline (v0.8.77)

The old pipeline was slow by design: SavedVariables only hit disk on `/reload`
or logout, so the website could lag by minutes. That is now fixed.

### The unlock: `SaveAddOnVariables`

This client exposes `SaveAddOnVariables` (and `C_AddOns.SaveAddOnVariables`),
which flushes SavedVariables to disk **without a reload**. Verified in
`RPHelper`, which uses it for exactly this purpose.

```lua
local function FlushSavedVariables()
    if flushApiWorks == false then return false end
    local ok = pcall(function()
        if SaveAddOnVariables then SaveAddOnVariables(ADDON_NAME)
        elseif C_AddOns and C_AddOns.SaveAddOnVariables then C_AddOns.SaveAddOnVariables(ADDON_NAME)
        else error("SaveAddOnVariables not available") end
    end)
    ...
end
```

⚠️ **Probed once, then trusted.** If the API is missing or silently fails,
`flushApiWorks` becomes `false` and the addon falls back to the old
flush-on-reload behaviour. `/mh status` says which mode is active.

### Cadence

| Stage | Before | Now |
|---|---|---|
| Addon → disk | `/reload` or logout only | **every 30 s** + immediately on level-up, money, zone, bags, gear, professions |
| Helper file poll | 10 s | **3 s** |
| Helper → API | on file change | on file change (so ~1–2 s after the addon writes) |
| Website presence | 30 s | **15 s** |
| Website guild pulse | 60 s | **20 s** |
| Website Gold tab | 30 s | **15 s** |
| Website helper badge | once at load | **10 s** |

**Measured:** a changed payload on disk reached the API in **1.5 s**.

### Addon events that flush immediately

| Event | Why |
|---|---|
| `PLAYER_LEVEL_UP` | level is the headline stat |
| `PLAYER_MONEY` | gold changes constantly |
| `ZONE_CHANGED_NEW_AREA` | "where is everyone" |
| `BAG_UPDATE_DELAYED` | bag value / auction view |
| `PLAYER_EQUIPMENT_CHANGED` | ilvl + gear detail |
| `SKILL_LINES_CHANGED` | profession skill-ups |
| `QUEST_LOG_UPDATE` / `QUEST_ACCEPTED` / `QUEST_TURNED_IN` | quest log |

`recipesJSON` is the one expensive builder (it walks the whole recipe cache),
so it refreshes every 5th flush (~2.5 min) instead of every tick.

### Cost

| Item | Impact |
|---|---|
| Disk writes | 1 file write per 30 s while playing — negligible |
| Helper CPU | one `stat()` every 3 s — negligible |
| API requests | only when the file actually changed |
| Website polling | 4 small GETs per 15–20 s while a tab is open |

No new API endpoints, no new database tables.

---

## ⚙️ In-game settings panel (v0.8.56)

**Game Menu → Options → AddOns → MunkeHub.** Five toggles, all applied
immediately — no reload.

| Toggle | DB key | Effect |
|---|---|---|
| Auto-scan the auction house when it opens | `autoScanAH` | On `AUCTION_HOUSE_SHOW`, if the 15-min cooldown is ready, `StartAHScan()` fires after 2 s |
| Live sync (write data every 30 seconds) | `liveFlush` | Starts/stops the `liveFlushTicker` immediately |
| Snipe alerts (toast + sound) | `snipeAlerts` | `CheckSnipeAlert()` returns early when off — prices still upload |
| Show the minimap button | `showMinimap` | `MiniBtn:Show()` / `:Hide()` |
| Show auction value on bag item tooltips | `bagTooltips` | Hooks `ContainerFrameItemButton_OnEnter` |

### Registration

Uses the modern API when present, falls back to the old one:

```lua
if Settings and Settings.RegisterCanvasLayoutCategory and Settings.RegisterAddOnCategory then
    local cat = Settings.RegisterCanvasLayoutCategory(SettingsPanel, "MunkeHub")
    Settings.RegisterAddOnCategory(cat)
elseif InterfaceOptions_AddCategory then
    InterfaceOptions_AddCategory(SettingsPanel)
end
```

Both paths verified present in this client (34 addons use the modern API,
12 use the old one).

### Bag tooltips (A6)

`ScanPriceFor(itemID)` reads the last full scan payload
(`{"i":<id>,"p":<copper>,"c":<count>}`) and returns the copper price. The
`ContainerFrameItemButton_OnEnter` hook appends:

```
MunkeHub value        12g 40s
```

⚠️ Only items present in the last scan show a value — an item nobody listed
has no price. The tooltip is silent rather than showing a wrong number.

### Verified APIs

| API | Status |
|---|---|
| `Settings.RegisterCanvasLayoutCategory` | ✅ 34 addons |
| `InterfaceOptions_AddCategory` | ✅ 12 addons |
| `InterfaceOptionsCheckButtonTemplate` | ✅ 6 addons |
| `ContainerFrameItemButton_OnEnter` | ✅ 2 addons |
| `GameFontDisableSmall` / `GameFontHighlightSmall` | ✅ 61 / 219 addons |

---

## 📮 Helper error reporting (v0.8.79)

The badge in v0.8.76 only worked on the PC running the helper, because it
probed `127.0.0.1:4714` — and Chrome blocks a public page from reaching
loopback. Failures stayed in `helper.log` on that member's disk.

Now the helper **pushes** its state to the API, so any device can read it.

```
helper (hidden)                          API                    browser
  │                                       │                       │
  │ POST /helper/report                   │                       │
  │  {version, file, api, sync_count,     │                       │
  │   last_sync_ok, last_sync_at,         │                       │
  │   last_error, last_error_endpoint}    │                       │
  ├──────────────────────────────────────>│ helper_status table   │
  │                                       │                       │
  │  (on every sync/error + 60s keepalive)│  GET /helper/status   │
  │                                       │<──────────────────────┤
  │                                       │  {reported, live, …}  │
```

### Table

```sql
CREATE TABLE IF NOT EXISTS helper_status (
    token_id            INTEGER PRIMARY KEY,   -- one row per member
    version             TEXT NOT NULL DEFAULT '',
    file                TEXT NOT NULL DEFAULT '',
    api                 TEXT NOT NULL DEFAULT '',
    sync_count          INTEGER NOT NULL DEFAULT 0,
    last_sync_ok        INTEGER NOT NULL DEFAULT 0,
    last_sync_at        TEXT NOT NULL DEFAULT '',
    last_error          TEXT NOT NULL DEFAULT '',
    last_error_at       TEXT NOT NULL DEFAULT '',
    last_error_endpoint TEXT NOT NULL DEFAULT '',
    uptime_seconds      INTEGER NOT NULL DEFAULT 0,
    reported_at         TEXT NOT NULL DEFAULT (datetime('now'))
);
```

One row per token, overwritten on every report — no history, no growth.

### Endpoints

| Route | Auth | Purpose |
|---|---|---|
| `POST /api/v1/helper/report` | member token | helper pushes its state |
| `GET /api/v1/helper/status` | member token | website reads its own helper state |

### Helper side

| Piece | Detail |
|---|---|
| `reportToAPI()` | POSTs `helperStatus()` as JSON |
| `startReporter()` | reports immediately at startup, then on every `reportNow` nudge, plus a 60 s keepalive |
| `nudgeReport()` | buffered channel (size 1) — `recordSync()` and `recordError()` fire it, so a change is reported within milliseconds |
| `reportNow` | never blocks the sync loop; a pending signal already covers the change |

### Website side

`helperView` computed prefers the **local probe** (instant, no token) and falls
back to `helperReported` from the API. The tooltip adds
`reported via the API (not this PC)` when the fallback is in use.

`live` is computed server-side: a report younger than 2 minutes. The helper
reports every 60 s, so two missed reports means it stopped.

### Privacy

- The report contains **no token** — the token is only the `Authorization` header.
- The file path is truncated to its last 200 characters (`…` prefix) so a full
  home directory never lands in the database.
- Error messages are capped at 300 characters.
- A member can only read **their own** row (`WHERE token_id = ?`).

### Verified

| Scenario | Result |
|---|---|
| Helper starts | `reported: true, live: true` within 1 s |
| Successful sync | `sync_count: 1, last_sync_ok: true` immediately |
| Bad token | report rejected (401) — the last good row is **not** overwritten |
| API unreachable | helper logs it, last good row stays intact |
| Local probe down, API up | badge shows `synced 1m ago` + `reported via the API (not this PC)` |
| Local probe up | badge shows `live` (local wins) |

---

## ?? PvP page (v0.8.80)

Munkeklubben is a PVP guild, so the site gets a PvP tab: honor leaderboard,
kill feed, nemesis/prey boards, battleground results, zone heatmap and a gear
readiness check.

### What the client actually gives us

Verified by grepping the installed addons in `_forever_\Interface\AddOns`:

| Data | API / event | Proof |
|---|---|---|
| Honor balance | `C_CurrencyInfo.GetCurrencyInfo(1792)` | `Headhunter_altar\Core.lua:1055` |
| Lifetime HK + highest rank | `GetPVPLifetimeStats("player")` | `Spy\SpyStats.lua:93` |
| Session HK + honor | `GetPVPSessionStats()` | `Headhunter_altar\Core.lua:1062` |
| Rank name | `GetPVPRankInfo(rank, unit)` | `Leatrix_Plus.lua:2981` |
| BG scoreboard (KB, deaths) | `C_PvP.GetScoreInfo(i)` + `GetNumBattlefieldScores` | `Plater.lua:11815` |
| BG winner | `GetBattlefieldWinner()` | `DBM-Core.lua` |
| BG status change | `UPDATE_BATTLEFIELD_STATUS` | `DBM-Core.lua:3419` |
| Honor gain | `CHAT_MSG_COMBAT_HONOR_GAIN` | `Headhunter_altar\Core.lua:1377` |
| HK counter change | `PLAYER_PVP_KILLS_CHANGED` | `Headhunter_altar\Core.lua:1297` |

### ?? What does NOT exist on Forever

| Thing | Why |
|---|---|
| Classic PvP rank **titles** (`UnitPVPRank`) | Spy's own comment: *"The Classic PvP ranks (UnitPVPRank) do not exist on Forever."* |
| Arena teams / rated brackets | Only stubs in `Details\luaserver.lua` |
| World PvP objectives | `GetNumWorldPVPAreas` = 0 usages |
| `COMBAT_LOG_EVENT_UNFILTERED` | **Blocked for addons** on this client (Headhunter says so) |

### Kill feed: parsing the combat log chat tab

Because the combat log event API is blocked, the addon hooks every chat
frame's `AddMessage` (the same trick `Headhunter_altar` uses) and parses
`PARTY_KILL` lines. Unit links carry GUIDs, so the killer and victim are
identified in any client language:

```
|Hunit:Player-6951-00EB3BEC:Brix|h[Brix]|h killed |Hunit:Player-6951-00AB1234:Grok|h[Grok]|h.
```

Scope is **"kills I witnessed"** � combat log range, not server-wide. That is
exactly what a guild page wants.

### Tables

```sql
CREATE TABLE IF NOT EXISTS pvp_stats (          -- one row per character
    name, realm, token_id,
    honor, honor_today, honor_session,
    hk, hk_session, rank, rank_name,
    bg_wins, bg_losses, kb, deaths,
    zones TEXT,                                  -- {"Durotar":[12,3],...}
    updated_at,
    PRIMARY KEY (name, realm)
);
CREATE TABLE IF NOT EXISTS pvp_kills (           -- witnessed kills/deaths
    id, killer, victim, zone, death, token_id, at,
    UNIQUE (killer, victim, at)                  -- re-sends are idempotent
);
CREATE TABLE IF NOT EXISTS pvp_battlegrounds (   -- BG results
    id, name, realm, map, result, kb, deaths, honor, token_id, at,
    UNIQUE (name, map, at)
);
```

### Endpoints

| Route | Auth | Purpose |
|---|---|---|
| `GET /api/v1/pvp` | public | whole page: leaderboard, kills, nemesis, prey, BGs, zones, readiness, totals |
| `GET /api/v1/pvp/me?name=` | member token | my own record + personal nemesis/prey |
| `POST /api/v1/pvp/stats` | member token | honor/HK/rank/BG/zone payload |
| `POST /api/v1/pvp/kills` | member token | witnessed kill feed (idempotent) |
| `POST /api/v1/pvp/battlegrounds` | member token | BG results (idempotent) |

### Addon side

| Piece | Detail |
|---|---|
| `BuildPvpJSON()` | honor, today's honor (baselined at first sync of the day), HK, rank, BG counters, zone heatmap |
| `BuildPvpKillsJSON()` | rolling 60-entry kill buffer |
| `BuildPvpBGJSON()` | rolling 30-entry BG buffer |
| `HookCombatLog()` | hooks the shared `AddMessage` widget method + every chat frame |
| `OnCombatLogText()` | parses `PARTY_KILL` lines, dedupes within 5 s |
| `FinishBattleground()` | on leaving a BG: reads the scoreboard, records win/loss |
| Events | `PLAYER_PVP_KILLS_CHANGED`, `CHAT_MSG_COMBAT_HONOR_GAIN`, `UPDATE_BATTLEFIELD_SCORE`, `UPDATE_BATTLEFIELD_STATUS`, `ZONE_CHANGED` |

### Readiness check � honest limits

The addon sends **slot + ilvl + quality only** � no enchant or gem data. So
the readiness check flags:

- **empty slots** (missing from the gear array)
- **slots below 70% of the character's own average ilvl**

It is a gear check, not a full audit. Do not claim more.

### Website side

`pvpSections` chips: Leaderboard � Kill feed � Battlegrounds � Zones �
Readiness. Live mode re-pulls every 20 s while the tab is open. The nav badge
shows guild HK.
