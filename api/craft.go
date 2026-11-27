package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// --- Craft Planner ---------------------------------------------------------
//
// "Forever Craft Assistant"-style planning, built from data we already have:
//
//   - recipe facts      web/src/recipes.js (2,250 recipes: skill, source,
//                       where to learn, crafted item, reagents)
//   - price data        our blackwater cache (/ah/crafting + /ah/listings)
//   - your state        craft_state (skill levels + Legacy talent ranks),
//                       learned_recipes, bags
//
// Three questions, three endpoints:
//
//   GET /craft/talents  the Legacy talent table + YOUR ranks, so the
//                       website can show what is active and why.
//   GET /craft/plan     the profit list for one profession: every recipe
//                       with reagent cost, sale price, AH cut and profit —
//                       with your Legacy perks folded in.
//   GET /craft/state    your raw synced state (skills + ranks), for the UI.
//
// POST /characters/craft stores that state (token route, helper path).
//
// Everything is plain math on cached data — no upstream calls, no AI, no
// extra polling cost. The poller already fetches /ah/crafting per prof.

// craftIn is the addon payload: "skills":"171:225,197:100",
// "legacy":{"masterChef":3,"bartering":2}.
type craftIn struct {
	Name   string         `json:"name" binding:"required"`
	Realm  string         `json:"realm"`
	Skills string         `json:"skills"`
	Legacy map[string]int `json:"legacy"`
}

// upsertCraft stores the caller's profession skill + Legacy ranks.
func upsertCraft(c *gin.Context, db *sql.DB) {
	var in craftIn
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(in.Skills) > 2000 || len(in.Legacy) > 32 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload too large"})
		return
	}
	body, _ := json.Marshal(in)
	_, err := db.Exec(`
		INSERT INTO craft_state (name, realm, body, updated_at) VALUES (?, ?, ?, datetime('now'))
		ON CONFLICT (name, realm) DO UPDATE SET
			body = excluded.body, updated_at = datetime('now')`,
		in.Name, in.Realm, string(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "skills": in.Skills, "legacy": len(in.Legacy)})
}

// craftState is the stored payload plus a timestamp.
type craftState struct {
	Name      string         `json:"name"`
	Realm     string         `json:"realm"`
	Skills    string         `json:"skills"`
	Legacy    map[string]int `json:"legacy"`
	UpdatedAt string         `json:"updated_at"`
}

// readCraftState loads one character's craft state (empty when never synced).
func readCraftState(db *sql.DB, name string) craftState {
	out := craftState{Name: name, Legacy: map[string]int{}}
	var body, updatedAt string
	err := db.QueryRow(`SELECT body, updated_at FROM craft_state WHERE name = ?`, name).
		Scan(&body, &updatedAt)
	if err != nil {
		return out
	}
	var in craftIn
	if json.Unmarshal([]byte(body), &in) == nil {
		out.Realm = in.Realm
		out.Skills = in.Skills
		if in.Legacy != nil {
			out.Legacy = in.Legacy
		}
	}
	out.UpdatedAt = updatedAt
	return out
}

// craftStateHandler serves GET /craft/state?name=First.
func craftStateHandler(c *gin.Context, db *sql.DB) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}
	c.JSON(http.StatusOK, readCraftState(db, name))
}

// skillLevels parses "171:225,197:100" into a map.
func skillLevels(s string) map[int]int {
	out := map[int]int{}
	for _, pair := range strings.Split(s, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		bits := strings.Split(pair, ":")
		if len(bits) != 2 {
			continue
		}
		id, err1 := strconv.Atoi(strings.TrimSpace(bits[0]))
		lvl, err2 := strconv.Atoi(strings.TrimSpace(bits[1]))
		if err1 == nil && err2 == nil && id > 0 {
			out[id] = lvl
		}
	}
	return out
}

// --- Legacy talents -------------------------------------------------------
//
// Names, max ranks and effects come from the live client's Professions
// talent tree (verified against the tree data + community datamining).
// Only the perks that change money maths matter here; the rest are listed
// so the website can show the whole tree with "no maths effect" noted.
//
// effectType:
//   yield          — chance for extra output: expected output × (1 + effect)
//   vendorDiscount — vendor prices × (1 - effect)
//   costRefund     — reagent cost × (1 - effect)
//   info           — no direct money effect (skill-up luck, gathering, etc.)

type craftTalent struct {
	Key         string  `json:"key"`
	Name        string  `json:"name"`
	MaxRank     int     `json:"max_rank"`
	EffectType  string  `json:"effect_type"`
	PerRank     float64 `json:"per_rank"`
	Professions []int   `json:"professions,omitempty"`
	Note        string  `json:"note"`
}

// craftTalents is the whole tree, in the order the in-game panel shows it.
var craftTalents = []craftTalent{
	{Key: "masterChef", Name: "Master Chef", MaxRank: 5, EffectType: "yield", PerRank: 0.10,
		Professions: []int{185},
		Note:        "Cooking recipes have a 10% chance per rank to make an extra result."},
	{Key: "meticulous", Name: "Meticulous", MaxRank: 5, EffectType: "yield", PerRank: 0.03,
		Professions: []int{171, 129},
		Note:        "Alchemy elixirs, potions, draughts and flasks, plus First Aid: 3% per rank for extra results."},
	{Key: "bartering", Name: "Bartering", MaxRank: 2, EffectType: "vendorDiscount", PerRank: 0.05,
		Note: "Cuts the gold price of every vendor item by 5% per rank."},
	{Key: "optimization", Name: "Optimization", MaxRank: 5, EffectType: "costRefund", PerRank: 0.01,
		Professions: []int{164, 165, 197, 202},
		Note:        "1% per rank chance to refund each material (Blacksmithing, Leatherworking, Tailoring, Engineering). Flagged not-yet-implemented in client data."},
	{Key: "workingOvertime", Name: "Working Overtime", MaxRank: 5, EffectType: "info", PerRank: 0.04,
		Note: "Adds 4% per rank to your skill-up chance — speeds up the climb, no gold maths."},
	{Key: "bountifulHarvest", Name: "Bountiful Harvest", MaxRank: 5, EffectType: "info", PerRank: 0.20,
		Note: "20% per rank more Scarce materials from Mining, Herbalism and Skinning."},
	{Key: "luremaster", Name: "Luremaster", MaxRank: 2, EffectType: "info", PerRank: 0.25,
		Note: "25% per rank chance for an extra fish while using a Lure."},
	{Key: "masterForager", Name: "Master Forager", MaxRank: 5, EffectType: "info", PerRank: 0,
		Note: "+1 gathering skill per rank (+5 Fishing) — skill padding, no gold maths."},
}

// craftTalentsHandler serves GET /craft/talents?name=First — the table plus
// the caller's ranks and the resulting effect fractions.
func craftTalentsHandler(c *gin.Context, db *sql.DB) {
	name := c.Query("name")
	st := craftState{Legacy: map[string]int{}}
	if name != "" {
		st = readCraftState(db, name)
	}

	type row struct {
		craftTalent
		Rank   int     `json:"rank"`
		Effect float64 `json:"effect"` // fraction, 0.30 = 30%
	}
	rows := make([]row, 0, len(craftTalents))
	for _, t := range craftTalents {
		rank := st.Legacy[t.Key]
		if rank < 0 {
			rank = 0
		}
		if rank > t.MaxRank {
			rank = t.MaxRank
		}
		rows = append(rows, row{craftTalent: t, Rank: rank, Effect: t.PerRank * float64(rank)})
	}
	c.JSON(http.StatusOK, gin.H{"name": name, "talents": rows, "updated_at": st.UpdatedAt})
}

// --- profit maths ---------------------------------------------------------

// craftProf is one priced recipe from our blackwater cache — only the fields
// the planner needs.
type craftProf struct {
	SpellID   int64   `json:"spell_id"`
	Name      string  `json:"name"`
	Icon      string  `json:"icon"`
	Learn     int     `json:"learn"`
	Yellow    int     `json:"yellow"`
	Gray      int     `json:"gray"`
	Cost      float64 `json:"cost_copper"`
	MinAsk    float64 `json:"minimum_ask_copper"`
	Vendor    float64 `json:"vendor_sell_copper"`
	Profit    float64 `json:"profit_copper"`
	Sold24h   int64   `json:"possible_24h"`
	Trainer   float64 `json:"trainer_cost"`
	Reagents  []craftReagent `json:"reagents"`
}

type craftReagent struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Qty      int     `json:"quantity"`
	Price    float64 `json:"price_copper"`
	Vendor   bool    `json:"vendor"`
}

// craftProfCache merges every cached page of one profession, newest first.
func craftProfCache(db *sql.DB, prof int) ([]craftProf, bool) {
	rows, err := db.Query(`
		SELECT body FROM ah_cache
		WHERE key LIKE ?
		ORDER BY CAST(SUBSTR(key, LENGTH(?) + 2) AS INTEGER)`,
		fmt.Sprintf("crafting:%d:%%", prof), fmt.Sprintf("crafting:%d", prof))
	if err != nil {
		return nil, false
	}
	defer rows.Close()

	type page struct {
		Recipes []craftProf `json:"recipes"`
	}
	var out []craftProf
	seen := map[int64]bool{}
	found := false
	for rows.Next() {
		var body string
		if rows.Scan(&body) != nil {
			continue
		}
		var pg page
		if json.Unmarshal([]byte(body), &pg) != nil {
			continue
		}
		found = true
		for _, r := range pg.Recipes {
			if r.SpellID == 0 || seen[r.SpellID] {
				continue
			}
			seen[r.SpellID] = true
			out = append(out, r)
		}
	}
	return out, found
}

// craftPlanRow is one recipe with the money maths done.
type craftPlanRow struct {
	SpellID    int64   `json:"spell_id"`
	Name       string  `json:"name"`
	Icon       string  `json:"icon"`
	Learn      int     `json:"learn"`
	Yellow     int     `json:"yellow"`
	Gray       int     `json:"gray"`
	Cost       float64 `json:"cost_copper"`
	Sale       float64 `json:"sale_copper"`
	Cut        float64 `json:"cut_copper"`
	Profit     float64 `json:"profit_copper"`
	Margin     float64 `json:"margin"` // profit / sale, 0 when nothing sells
	Sold24h    int64   `json:"sold_24h"`
	Trainer    float64 `json:"trainer_cost"`
	Learned    bool    `json:"learned"`
	YieldBonus float64 `json:"yield_bonus"` // from Legacy yield talents
	Refund     float64 `json:"refund"`      // from Optimization
	VendorCut  float64 `json:"vendor_cut"`  // from Bartering
	Reagents   []craftReagent `json:"reagents"`
}

// craftPlanHandler serves GET /craft/plan?profession=171&name=First.
//
// Profit = sale × (1 - auctionCut) × (1 + yieldBonus) - cost × (1 - refund)
// Sale is the cheapest ask (what you can sell at right now); the 7-day
// average is NOT used — the planner is about today's market.
func craftPlanHandler(c *gin.Context, db *sql.DB) {
	prof := c.Query("profession")
	if prof == "" {
		prof = "171"
	}
	profID, err := strconv.Atoi(prof)
	if err != nil || profID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad profession"})
		return
	}

	name := c.Query("name")
	st := craftState{Legacy: map[string]int{}}
	if name != "" {
		st = readCraftState(db, name)
	}

	// learned spell ids for this character (empty set when never synced)
	learned := map[int]bool{}
	if name != "" {
		var body string
		err := db.QueryRow(`SELECT body FROM learned_recipes WHERE name = ?`, name).Scan(&body)
		if err == nil && body != "" {
			var ids []int
			if json.Unmarshal([]byte(body), &ids) == nil {
				for _, id := range ids {
					learned[id] = true
				}
			}
		}
	}

	recipes, ok := craftProfCache(db, profID)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "crafting data not polled yet"})
		return
	}

	// auction cut: upstream sends a fraction (0.05); default to the classic 5%
	cut := 0.05
	var cutRaw struct {
		Cut float64 `json:"auction_cut"`
	}
	var firstBody string
	if db.QueryRow(`SELECT body FROM ah_cache WHERE key = ?`, fmt.Sprintf("crafting:%d:1", profID)).
		Scan(&firstBody) == nil {
		if json.Unmarshal([]byte(firstBody), &cutRaw) == nil && cutRaw.Cut > 0 && cutRaw.Cut < 1 {
			cut = cutRaw.Cut
		}
	}

	// Legacy effects that touch the money maths
	yieldBonus := 0.0
	switch profID {
	case 185: // Cooking
		yieldBonus = craftTalents[0].PerRank * float64(st.Legacy["masterChef"])
	case 171, 129: // Alchemy consumables + First Aid
		yieldBonus = craftTalents[1].PerRank * float64(st.Legacy["meticulous"])
	}
	refund := 0.0
	for _, t := range craftTalents {
		if t.Key != "optimization" {
			continue
		}
		for _, p := range t.Professions {
			if p == profID {
				refund = t.PerRank * float64(st.Legacy["optimization"])
			}
		}
	}
	vendorCut := craftTalents[2].PerRank * float64(st.Legacy["bartering"])

	rows := make([]craftPlanRow, 0, len(recipes))
	for _, r := range recipes {
		sale := r.MinAsk
		profit := sale*(1-cut)*(1+yieldBonus) - r.Cost*(1-refund)
		margin := 0.0
		if sale > 0 {
			margin = profit / sale
		}
		rows = append(rows, craftPlanRow{
			SpellID: r.SpellID, Name: r.Name, Icon: r.Icon,
			Learn: r.Learn, Yellow: r.Yellow, Gray: r.Gray,
			Cost: r.Cost, Sale: sale, Cut: sale * cut,
			Profit: profit, Margin: margin, Sold24h: r.Sold24h,
			Trainer: r.Trainer, Learned: learned[int(r.SpellID)],
			YieldBonus: yieldBonus, Refund: refund, VendorCut: vendorCut,
			Reagents: r.Reagents,
		})
	}

	// sort: "profit" (default) | "margin" | "demand" (profit × sold/24h)
	switch c.Query("sort") {
	case "margin":
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Margin > rows[j].Margin })
	case "demand":
		sort.SliceStable(rows, func(i, j int) bool {
			return rows[i].Profit*float64(rows[i].Sold24h) > rows[j].Profit*float64(rows[j].Sold24h)
		})
	default:
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Profit > rows[j].Profit })
	}

	// "only what I know" / "only what's left" filters
	switch c.Query("filter") {
	case "known":
		out := rows[:0]
		for _, r := range rows {
			if r.Learned {
				out = append(out, r)
			}
		}
		rows = out
	case "missing":
		out := rows[:0]
		for _, r := range rows {
			if !r.Learned {
				out = append(out, r)
			}
		}
		rows = out
	}

	skills := skillLevels(st.Skills)
	c.JSON(http.StatusOK, gin.H{
		"profession_id": profID,
		"name":          name,
		"skill":         skills[profID],
		"auction_cut":   cut,
		"yield_bonus":   yieldBonus,
		"refund":        refund,
		"vendor_cut":    vendorCut,
		"rows":          rows,
		"updated_at":    st.UpdatedAt,
	})
}