// API access. In production nginx proxies /api -> api container,
// in dev vue-cli proxies /api -> MUNKEHUB_API (see vue.config.js).
// So the base is always just "/api/v1" — no CORS, no hardcoded hosts.

async function get(path) {
	const res = await fetch(`/api/v1${path}`);
	if (!res.ok) throw new Error(`GET ${path} failed: ${res.status}`);
	return res.json();
}

// Auto-login: the MunkeHub helper serves the member's token on localhost
// (127.0.0.1:4714, loopback only). If it answers, the site fills the token
// automatically — no pasting. Resolves null when no helper is running.
//
// NOTE: this only works when the site itself is on localhost. Chrome's
// Private Network Access policy blocks a public HTTP page from reaching
// loopback, so from the guild link the helper pushes the token via the URL
// fragment instead (see takeTokenFromHash below).
export async function probeHelperToken() {
	try {
		const ctl = new AbortController();
		const t = setTimeout(() => ctl.abort(), 1500);
		const res = await fetch("http://127.0.0.1:4714/token", { signal: ctl.signal });
		clearTimeout(t);
		if (!res.ok) return null;
		const data = await res.json();
		return data && data.token ? data.token : null;
	} catch {
		return null; // no helper running — the site falls back to the pasted token
	}
}

// probeHelperStatus asks the local helper for its live state
// (127.0.0.1:4714/status). Resolves null when no helper is running — same
// Private Network Access caveat as probeHelperToken: this only works when the
// site itself is on localhost.
export async function probeHelperStatus() {
	try {
		const ctl = new AbortController();
		const t = setTimeout(() => ctl.abort(), 1500);
		const res = await fetch("http://127.0.0.1:4714/status", { signal: ctl.signal });
		clearTimeout(t);
		if (!res.ok) return null;
		return await res.json();
	} catch {
		return null;
	}
}

// Helper health reported through the API (H2). Unlike probeHelperStatus this
// works from the public guild link — the helper pushes its state to the API,
// so any browser can read it with the member's token.
export const helperStatusApi = (token) =>
	fetch("/api/v1/helper/status", {
		headers: token ? { Authorization: "Bearer " + token } : {},
	}).then((r) => (r.ok ? r.json() : null));

// takeTokenFromHash reads a token the helper put in the URL fragment
// (<site>#token=…), then strips it from the address bar so it is not left in
// history or copied when the member shares the link.
//
// The fragment never reaches the server — browsers do not send it — so the
// token stays on the client.
export function takeTokenFromHash() {
	const hash = window.location.hash || "";
	if (!hash || hash.indexOf("token=") < 0) return null;
	const params = new URLSearchParams(hash.replace(/^#/, ""));
	const token = params.get("token");
	if (!token) return null;
	// Remove the fragment without adding a history entry.
	const clean = window.location.pathname + window.location.search;
	window.history.replaceState(null, "", clean);
	return token;
}

// Bump on every release — shown in the footer so Emil can verify versions.
export const WEB_VERSION = "0.8.80";

export const api = {
	health: () => fetch("/health").then((r) => r.json()),
	guild: () => get("/guild"),
	announcements: () => get("/announcements"),
	createAnnouncement: (data, token) =>
		fetch("/api/v1/announcements", {
			method: "POST",
			headers: {
				"Content-Type": "application/json",
				Authorization: `Bearer ${token}`,
			},
			body: JSON.stringify(data),
		}).then(async (res) => {
			if (!res.ok) throw new Error(`POST failed: ${res.status}`);
			return res.json();
		}),
	characters: () => get("/characters"),
	stats: () => get("/stats"),
	// Guild pulse: merged "what has the guild been doing" feed (public).
	activity: (limit = 20) => get(`/activity?limit=${limit}`),
	// Character sheet {model, talents, classId} — proxied from the armory's
	// API (their site sends no CORS headers).
	charModel: (slug) => get("/charmodel/" + encodeURIComponent(slug)),
	// Talent tree layout for a class (grid positions, icons, prereqs) —
	// static per class, cached 24h server-side.
	talentLayout: (classId) => get("/talents/" + classId),
	// Auction House — all served from our SQLite cache of blackwater.exchange
	// (poller refreshes hourly), so these are instant and never hit upstream.
	ahSummary: () => get("/ah/summary"),
	ahDeals: () => get("/ah/deals"),
	ahSales: (days = "1") => get(`/ah/sales?days=${days}`),
	ahListings: (q = "", page = 1, limit = 50) =>
		get(
			`/ah/listings?q=${encodeURIComponent(q)}&page=${page}&limit=${limit}`
		),
	ahCrafting: (profession = "171", sort = "profit") =>
		get(`/ah/crafting?profession=${profession}&sort=${sort}`),
	ahStatus: () => get("/ah/status"),
	// Money makers: flipping opportunities + vendor snipes (pure math, no AI).
	ahFlips: () => get("/ah/flips"),
	ahVendorSnipes: () => get("/ah/vendor-snipes"),
	// Farming table: guild professions × market (ranked by market/day).
	ahFarming: () => get("/ah/farming"),
	// My bags: character bag contents valued against cached listings.
	ahBags: (name) => get(`/ah/bags?name=${encodeURIComponent(name)}`),
	// MunkeHub AI advisor — cached 6h server-side; refresh=1 forces a new call.
	ahAdvice: (refresh = false) => get(`/ah/advice${refresh ? "?refresh=1" : ""}`),
	// Price history: batched sparkline points for up to 60 items.
	ahHistory: (ids) => get(`/ah/history?ids=${ids.join(",")}`),
	// Current price + 7-day context for a batch (Guides tab shopping lists).
	ahPrices: (ids) => get(`/ah/prices?ids=${ids.join(",")}`),
	// Merged bag scans from every character (no ?name= → guild-wide).
	ahBagsAll: () => get("/ah/bags"),
	// Weekly AI digest preview (auto-posts on Sundays).
	ahDigest: (refresh = false) => get(`/ah/digest${refresh ? "?refresh=1" : ""}`),
	// Presence: who is in game right now (helper heartbeats).
	presence: () => get("/presence"),
	// Quest log: addon -> helper -> API, with bag progress merged in.
	quests: (name) => get(`/quests?name=${encodeURIComponent(name)}`),
	// AI quest advisor — cached 1h server-side; refresh=1 forces a new call.
	questAdvice: (name, refresh = false) =>
		get(`/quests/advice?name=${encodeURIComponent(name)}${refresh ? "&refresh=1" : ""}`),
	// Which quest IDs other characters share with this one (group-up chips).
	questOverlap: (name) => get(`/quests/overlap?name=${encodeURIComponent(name)}`),
	// Leveling route brackets for a level + race (facts from guides.md sources).
	leveling: (level, race) =>
		get(`/leveling?level=${level}&race=${encodeURIComponent(race || "")}`),
	// Learned recipe spell IDs for a character (Guides tab recipe list).
	recipes: (name) => get(`/recipes?name=${encodeURIComponent(name)}`),
	// Craft Planner: your synced skill + Legacy ranks, the plan, the talent table.
	craftState: (name) => get(`/craft/state?name=${encodeURIComponent(name)}`),
	craftPlan: (profession, name, sort = "profit", filter = "") =>
		get(
			`/craft/plan?profession=${profession}&name=${encodeURIComponent(name)}` +
			`&sort=${sort}${filter ? "&filter=" + filter : ""}`
		),
	craftTalents: (name) => get(`/craft/talents?name=${encodeURIComponent(name)}`),
	// Guild Board: crafting orders + events (reads public, writes member token).
	board: () => get("/board"),
	boardOrderAdd: (data, token) =>
		fetch("/api/v1/board/orders", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	boardOrderStatus: (id, data, token) =>
		fetch(`/api/v1/board/orders/${id}`, {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	boardOrderDelete: (id, token) =>
		fetch(`/api/v1/board/orders/${id}`, {
			method: "DELETE",
			headers: { Authorization: `Bearer ${token}` },
		}).then((r) => r.json()),
	boardEventAdd: (data, token) =>
		fetch("/api/v1/board/events", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	boardEventDelete: (id, token) =>
		fetch(`/api/v1/board/events/${id}`, {
			method: "DELETE",
			headers: { Authorization: `Bearer ${token}` },
		}).then((r) => r.json()),
	boardRsvp: (id, data, token) =>
		fetch(`/api/v1/board/events/${id}/rsvp`, {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	// Roleplay: profiles, journals, scenes, lore (reads public, writes member token).
	rp: () => get("/rp"),
	// "Who am I": my characters + my profiles (member token required).
	rpMe: (token) =>
		fetch("/api/v1/rp/me", { headers: { Authorization: `Bearer ${token}` } }).then((r) => r.json()),
	// Pick the character I play on the site (personalisation key).
	rpSetActive: (character, token) =>
		fetch("/api/v1/rp/active", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify({ character }),
		}).then((r) => r.json()),
	// AI full-profile draft from the character's game data (preview before save).
	rpProfileDraft: (character, token) =>
		fetch("/api/v1/rp/profiles/draft", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify({ character }),
		}).then((r) => r.json()),
	rpProfileSave: (data, token) =>
		fetch("/api/v1/rp/profiles", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	rpJournalAdd: (data, token) =>
		fetch("/api/v1/rp/journals", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	rpSceneAdd: (data, token) =>
		fetch("/api/v1/rp/scenes", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	rpLoreSave: (data, token) =>
		fetch("/api/v1/rp/lore", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	rpDelete: (kind, id, token) =>
		fetch(`/api/v1/rp/${kind}/${encodeURIComponent(id)}`, {
			method: "DELETE",
			headers: { Authorization: `Bearer ${token}` },
		}).then((r) => r.json()),
	// AI field suggestion (DeepSeek V4 Flash) — one call per button press.
	rpSuggest: (data, token) =>
		fetch("/api/v1/rp/suggest", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	// RP chat log: my own recent in-game chat lines (private, 30-min window).
	rpChatlog: (character, token) =>
		fetch(`/api/v1/rp/chatlog?character=${encodeURIComponent(character || "")}`, {
			headers: { Authorization: `Bearer ${token}` },
		}).then((r) => r.json()),
	// AI RP coach: reads my profile + recent chat, suggests what to say next.
	rpCoach: (data, token) =>
		fetch("/api/v1/rp/coach", {
			method: "POST",
			headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	// "Your character" dashboard: everything about MY character in one call.
	meDashboard: (name, token) =>
		fetch(`/api/v1/me/dashboard?name=${encodeURIComponent(name)}`, {
			headers: { Authorization: `Bearer ${token}` },
		}).then((r) => r.json()),
	// MunkeAI: the guild chat assistant. Works without a token (game questions);
	// a token + tailored=true adds the member's own character as context.
	aiStatus: () => get("/ai/status"),
	// Item + quest name suggestions for the chat box (public).
	aiAutocomplete: (q, limit = 8) =>
		get(`/ai/autocomplete?q=${encodeURIComponent(q)}&limit=${limit}`),
	aiChat: (messages, token, character, tailored) =>
		fetch("/api/v1/ai/chat", {
			method: "POST",
			headers: {
				"Content-Type": "application/json",
				...(token ? { Authorization: `Bearer ${token}` } : {}),
			},
			body: JSON.stringify({ messages, character, tailored }),
		}).then(async (res) => {
			const data = await res.json().catch(() => ({}));
			if (!res.ok) throw new Error(data.error || `AI request failed: ${res.status}`);
			return data;
		}),
	// Guild watchlist (⭐) — friends-only site, no auth by design.
	ahWatchlist: () => get("/ah/watchlist"),
	ahWatchAdd: (id) =>
		fetch(`/api/v1/ah/watchlist`, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ item_id: id }),
		}).then(async (res) => {
			if (!res.ok) throw new Error(`POST failed: ${res.status}`);
			return res.json();
		}),
	ahWatchRemove: (id) =>
		fetch(`/api/v1/ah/watchlist/${id}`, { method: "DELETE" }).then(async (res) => {
			if (!res.ok) throw new Error(`DELETE failed: ${res.status}`);
			return res.json();
		}),
	// --- Gold tab ---
	// In-game full scan status (minutes old, not the hourly snapshot).
	ahScanStatus: () => get("/ah/scan/status"),
	// Live flips priced from the in-game scan.
	ahLiveFlips: () => get("/ah/live-flips"),
	// Biggest price drops since the previous scan (the real flip signal).
	ahScanMovers: () => get("/ah/scan/movers"),
	// Gold + bags value + queued buy cost.
	goldNetWorth: (name = "") =>
		get(`/gold/networth${name ? "?name=" + encodeURIComponent(name) : ""}`),
	// Real gold/hour, best day, average sale from the ledger.
	goldLedgerStats: (name = "") =>
		get(`/gold/ledger/stats${name ? "?name=" + encodeURIComponent(name) : ""}`),
	// Alerts: target price per item + whether it hit now.
	goldAlerts: () => get("/gold/alerts"),
	goldAlertAdd: (itemId, target, note = "") =>
		fetch("/api/v1/gold/alerts", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ item_id: itemId, target, note }),
		}).then((r) => r.json()),
	goldAlertRemove: (id) =>
		fetch(`/api/v1/gold/alerts/${id}`, { method: "DELETE" }).then((r) => r.json()),
	// Buy list: shopping lines with live cost.
	goldBuyList: () => get("/gold/buylist"),
	goldBuyAdd: (itemId, qty = 1, budget = 0, note = "") =>
		fetch("/api/v1/gold/buylist", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ item_id: itemId, qty, budget, note }),
		}).then((r) => r.json()),
	goldBuyUpdate: (id, data) =>
		fetch(`/api/v1/gold/buylist/${id}`, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	goldBuyRemove: (id) =>
		fetch(`/api/v1/gold/buylist/${id}`, { method: "DELETE" }).then((r) => r.json()),
	// Ledger: income/expenses per character.
	goldLedger: (name = "") => get(`/gold/ledger${name ? "?name=" + encodeURIComponent(name) : ""}`),
	goldLedgerAdd: (data) =>
		fetch("/api/v1/gold/ledger", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(data),
		}).then((r) => r.json()),
	// Sniper (Option A, advisory): watched items under target, live first.
	goldSniper: () => get("/gold/sniper"),
	// One cached AI appraisal per item (free Baidu model server-side).
	goldSniperAppraise: (itemId) => get(`/gold/sniper/appraise?item_id=${itemId}`),
	// Connection health: API / helper / in-game AH (3-dot indicator).
	goldHealth: () => get("/gold/health"),
	// PvP: leaderboard, kill feed, nemesis/prey, battlegrounds, zones, readiness.
	pvp: () => get("/pvp"),
	// My own PvP record + personal nemesis/prey (member token required).
	pvpMe: (name, token) =>
		fetch(`/api/v1/pvp/me?name=${encodeURIComponent(name)}`, {
			headers: token ? { Authorization: "Bearer " + token } : {},
		}).then((r) => (r.ok ? r.json() : null)),
};