package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// --- Sniper (Gold tab) ------------------------------------------------------
//
// Option A: ADVISORY ONLY. The addon polls a small watchlist with the cheap
// browse API (no 15-min cooldown) while the AH window is open, the helper
// uploads the freshest prices, and this file decides which watched items are
// under their target *right now*. The website shows the hit list with an AI
// appraisal; the player confirms the buy in game. Nothing here spends gold.
//
// Freshness is honest: a row only counts as a live snipe when its price was
// seen within sniperStaleSeconds. Older data falls back to the full-scan /
// hourly baseline and is marked stale.

const (
	sniperStaleSeconds = 180 // browse poll is ~60s; 3 missed ticks = stale
	sniperMaxTokens    = 300
	sniperModelEnv     = "MUNKEHUB_SNIPER_MODEL" // default: free Baidu model
	sniperDefaultModel = "baidu/ernie-5.5-flash-preview:free"
)

type snipeRow struct {
	ItemID     int64   `json:"item_id"`
	Name       string  `json:"name"`
	Icon       string  `json:"icon"`
	Target     float64 `json:"target"`
	MinCopper  float64 `json:"min_copper"`
	Source     string  `json:"source"` // "live" | "scan" | "baseline"
	AgeSeconds int64   `json:"age_seconds"`
	Live       bool    `json:"live"`
	Hit        bool    `json:"hit"`
	Sold24h    int64   `json:"sold_24h"`
}

// snipeIndex is item_id -> {cheapest price, units} from the freshest source.
type snipeVal struct {
	price float64
	units int64
}

// snipeCurrent merges the three price sources, newest wins: live browse poll,
// then the full scan, then the hourly baseline.
func snipeCurrent(db *sql.DB) (map[int64]snipeVal, map[int64]string, map[int64]int64) {
	out := map[int64]snipeVal{}
	src := map[int64]string{}
	age := map[int64]int64{}

	// 1. baseline (oldest)
	for id, li := range listingIndex(db) {
		if li.MinAsk > 0 {
			out[id] = snipeVal{price: li.MinAsk, units: li.Units}
			src[id] = "baseline"
		}
	}
	// 2. full scan overrides baseline
	for id, v := range scanIndex(db) {
		out[id] = snipeVal{price: v[0], units: int64(v[1])}
		src[id] = "scan"
	}
	// 3. live browse poll overrides everything (only if fresh)
	var atUnix int64
	var body string
	if db.QueryRow(`SELECT at, body FROM ah_sniper_seen ORDER BY at DESC LIMIT 1`).Scan(&atUnix, &body) == nil {
		var live map[string]int64
		if json.Unmarshal([]byte(body), &live) == nil {
			now := time.Now().Unix()
			for k, p := range live {
				var id int64
				fmt.Sscanf(k, "%d", &id)
				if p <= 0 {
					continue
				}
				out[id] = snipeVal{price: float64(p)}
				src[id] = "live"
				age[id] = now - atUnix
			}
		}
	}
	return out, src, age
}

// ahSniperList serves GET /gold/sniper — watched items under target, live first.
func ahSniperList(c *gin.Context, db *sql.DB) {
	rows, err := db.Query(`SELECT item_id, name, icon, target FROM gold_alerts ORDER BY added_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type seed struct {
		id     int64
		name   string
		icon   string
		target float64
	}
	var seeds []seed
	for rows.Next() {
		var s seed
		if rows.Scan(&s.id, &s.name, &s.icon, &s.target) == nil {
			seeds = append(seeds, s)
		}
	}
	if len(seeds) == 0 {
		c.JSON(http.StatusOK, gin.H{"items": []snipeRow{}, "live": false})
		return
	}

	cur, src, age := snipeCurrent(db)
	listings := listingIndex(db)

	out := []snipeRow{}
	anyLive := false
	for _, s := range seeds {
		v, ok := cur[s.id]
		if !ok || v.price <= 0 {
			continue
		}
		a := age[s.id]
		live := src[s.id] == "live" && a <= sniperStaleSeconds
		if live {
			anyLive = true
		}
		hit := s.target > 0 && v.price <= s.target
		r := snipeRow{
			ItemID: s.id, Name: s.name, Icon: s.icon, Target: s.target,
			MinCopper: v.price, Source: src[s.id], AgeSeconds: a,
			Live: live, Hit: hit,
		}
		if li, known := listings[s.id]; known {
			r.Sold24h = li.Sold24h
		}
		out = append(out, r)
	}

	// live hits first, then biggest discount to target, then name
	sort.Slice(out, func(i, j int) bool {
		if out[i].Live != out[j].Live {
			return out[i].Live
		}
		if out[i].Hit != out[j].Hit {
			return out[i].Hit
		}
		return out[i].MinCopper < out[j].MinCopper
	})
	if len(out) > 50 {
		out = out[:50]
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "live": anyLive, "stale_seconds": sniperStaleSeconds})
}

// ahSniperSeen is the helper path: the addon's live browse-poll prices.
func ahSniperSeen(c *gin.Context, db *sql.DB) {
	var in struct {
		At    int64            `json:"at"`
		Items map[string]int64 `json:"items"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(in.Items) > 5000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "too many items"})
		return
	}
	at := in.At
	if at <= 0 {
		at = time.Now().Unix()
	}
	body, _ := json.Marshal(in.Items)
	if _, err := db.Exec(`INSERT OR REPLACE INTO ah_sniper_seen (at, body) VALUES (?, ?)`, at, string(body)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "items": len(in.Items)})
}

// ahSniperWanted serves GET /gold/sniper/ids — the item ids the helper should
// inject into the addon's snipeWanted (gold-alerts + watchlist). The addon
// polls these with the cheap browse API while the AH window is open.
//
// "targets" carries the alert price in COPPER (0 = watch only, no alert) so
// the addon can flash an in-game toast when a watched item drops under it.
func ahSniperWanted(c *gin.Context, db *sql.DB) {
	targets := map[int64]int64{}
	rows, err := db.Query(`SELECT item_id, target FROM gold_alerts`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	for rows.Next() {
		var id int64
		var target float64
		if rows.Scan(&id, &target) == nil && id > 0 {
			targets[id] = int64(math.Round(target * 10000)) // gold -> copper
		}
	}
	rows.Close()

	rows, err = db.Query(`SELECT item_id FROM ah_watchlist`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil && id > 0 {
			if _, ok := targets[id]; !ok {
				targets[id] = 0 // watch only
			}
		}
	}
	rows.Close()

	ids := make([]int64, 0, len(targets))
	for id := range targets {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	c.JSON(http.StatusOK, gin.H{"ids": ids, "targets": targets})
}

// --- AI appraisal -----------------------------------------------------------

type snipeAppraisal struct {
	ItemID   int64  `json:"item_id"`
	Verdict  string `json:"verdict"` // "buy" | "pass"
	Target   string `json:"target"`
	Reason   string `json:"reason"`
	Cached   bool   `json:"cached"`
}

// snipeAppraise serves GET /gold/sniper/appraise?item_id=… — one cached LLM
// call per item per hour. Advisory only; the player still buys in game.
func snipeAppraise(c *gin.Context, db *sql.DB) {
	id, _ := strconv.ParseInt(c.Query("item_id"), 10, 64)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "item_id required"})
		return
	}
	key := fmt.Sprintf("snipe_appraise:%d", id)

	var body, fetchedAt string
	if db.QueryRow(`SELECT body, fetched_at FROM ah_cache WHERE key = ?`, key).Scan(&body, &fetchedAt) == nil {
		if t, err := time.Parse("2006-01-02 15:04:05", fetchedAt); err == nil && time.Since(t) < time.Hour {
			var a snipeAppraisal
			if json.Unmarshal([]byte(body), &a) == nil {
				a.Cached = true
				c.JSON(http.StatusOK, a)
				return
			}
		}
	}

	apiKey := adviceKey()
	if apiKey == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI not configured (OPENROUTER_API_KEY missing)"})
		return
	}

	li, known := listingIndex(db)[id]
	if !known {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not in tracked listings"})
		return
	}
	cur, _, _ := snipeCurrent(db)
	price := 0.0
	if v, ok := cur[id]; ok {
		price = v.price
	}

	model := os.Getenv(sniperModelEnv)
	if model == "" {
		model = sniperDefaultModel
	}
	system := `You are the MunkeHub sniper appraiser for the WoW: Forever guild "Munkeklubben" (Horde, EU RPPVP).
You get ONE auction listing: item, current cheapest price, the 7-day usual price, and how many sold in 24h.
Decide if it is worth buying to resell. Be skeptical: a low price with zero sales is often a trap (stale or no demand).
Answer ONLY with this JSON shape, no markdown:
{"verdict":"buy"|"pass","target":"a price in gold like 12g 50s, or empty","reason":"under 15 words, plain English"}`
	user := fmt.Sprintf(`item: %s
current cheapest: %s
usual (7-day) price: %s
sold in 24h: %d`,
		li.Name, goldStr(price), goldStr(li.MinAsk), li.Sold24h)

	raw, err := callLLMModel(model, apiKey, system, user, sniperMaxTokens, 0.3)
	if err != nil {
		log.Printf("snipe: appraise %d: %v", id, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI request failed: " + err.Error()})
		return
	}
	var a snipeAppraisal
	if err := json.Unmarshal(raw, &a); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI returned invalid JSON"})
		return
	}
	a.ItemID = id
	if a.Verdict != "buy" && a.Verdict != "pass" {
		a.Verdict = "pass"
	}
	out, _ := json.Marshal(a)
	db.Exec(`INSERT INTO ah_cache (key, body, fetched_at) VALUES (?, ?, datetime('now'))
		ON CONFLICT (key) DO UPDATE SET body = excluded.body, fetched_at = datetime('now')`,
		key, string(out))
	c.JSON(http.StatusOK, a)
}

// --- connection health ------------------------------------------------------

// goldHealth serves GET /gold/health — one honest status for the three links
// the Gold tab depends on: MunkeHub API (always true if this answers),
// the helper (a recent presence heartbeat), and the in-game AH (a fresh
// browse poll or full scan). The website shows a 3-dot indicator.
func goldHealth(c *gin.Context, db *sql.DB) {
	// 1. helper: any presence row touched within the TTL? Also read ah_open.
	helperSeen := false
	ahWindowOpen := false
	var lastSeen string
	err := db.QueryRow(`SELECT MAX(last_seen) FROM presence`).Scan(&lastSeen)
	if err == nil && lastSeen != "" {
		if t, e := time.Parse("2006-01-02 15:04:05", lastSeen); e == nil && time.Since(t) < presenceTTL {
			helperSeen = true
			var open int
			if db.QueryRow(`SELECT ah_open FROM presence ORDER BY last_seen DESC LIMIT 1`).Scan(&open) == nil {
				ahWindowOpen = open == 1
			}
		}
	}

	// 2. in-game AH: fresh browse poll (the real "live" signal).
	ahLive := false
	ahAge := int64(-1)
	var atUnix int64
	var body string
	if db.QueryRow(`SELECT at, body FROM ah_sniper_seen ORDER BY at DESC LIMIT 1`).Scan(&atUnix, &body) == nil {
		ahAge = time.Now().Unix() - atUnix
		if ahAge >= 0 && ahAge <= sniperStaleSeconds {
			ahLive = true
		}
	}
	scanAge := int64(-1)
	if sc, ok := readNewestScan(db); ok && sc.At > 0 {
		scanAge = time.Now().Unix() - sc.At
	}

	c.JSON(http.StatusOK, gin.H{
		"api":    true, // we answered, so the API is up
		"helper": helperSeen,
		"ah":     ahLive,
		"ah_window_open": ahWindowOpen,
		"ah_live":        ahLive,
		"poll_age_seconds": ahAge,
		"scan_age_seconds": scanAge,
		"stale_seconds":    sniperStaleSeconds,
	})
}

// goldStr formats copper like the game (g/s/c) for the LLM prompt.
func goldStr(copper float64) string {
	c := int64(copper)
	if c < 100 {
		return fmt.Sprintf("%dc", c)
	}
	g := c / 10000
	s := (c % 10000) / 100
	r := c % 100
	if g == 0 {
		return fmt.Sprintf("%ds %dc", s, r)
	}
	return fmt.Sprintf("%dg %ds %dc", g, s, r)
}