package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// --- Gold tab --------------------------------------------------------------
//
// Everything here answers one question: "what do I buy, what do I sell, and
// what did I make?" — the "play the auction house" loop.
//
// Data sources, cheapest first:
//   1. ah_scan      — the in-game full scan (C_AuctionHouse.ReplicateItems),
//                     minutes old. Powers LIVE flips + alert hit checks.
//   2. ah_cache     — blackwater's hourly snapshot (2,000 tracked items +
//                     per-profession crafting). Powers the baseline price.
//   3. gold_*       — the guild's own alerts, buy list and ledger.
//
// Nothing here calls an upstream. The scan arrives through the helper.

// ahScanIn is the addon payload: {"name","realm","at","items":[{i,p,c}]}.
type ahScanIn struct {
	Name  string `json:"name" binding:"required"`
	Realm string `json:"realm"`
	At    int64  `json:"at"`
	Items []struct {
		I int64 `json:"i"` // item id
		P int64 `json:"p"` // price per unit, copper
		C int64 `json:"c"` // count in that listing
	} `json:"items"`
}

// upsertAHScan stores a full auction house scan (token route, helper path).
func upsertAHScan(c *gin.Context, db *sql.DB) {
	var in ahScanIn
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(in.Items) > 200000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "scan too large"})
		return
	}
	body, _ := json.Marshal(in)
	_, err := db.Exec(`
		INSERT INTO ah_scan (name, realm, body, updated_at) VALUES (?, ?, ?, datetime('now'))
		ON CONFLICT (name, realm) DO UPDATE SET
			body = excluded.body, updated_at = datetime('now')`,
		in.Name, in.Realm, string(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Store an aggregated snapshot for the "movers" diff. Only the cheap
	// index (item -> cheapest price) is kept, never the raw listings — a
	// full scan is ~200k rows, the index is a few thousand.
	idx := map[int64]int64{}
	for _, it := range in.Items {
		if it.I <= 0 || it.P <= 0 {
			continue
		}
		if cur, seen := idx[it.I]; !seen || it.P < cur {
			idx[it.I] = it.P
		}
	}
	if len(idx) > 0 {
		hb, _ := json.Marshal(idx)
		now := time.Now().Unix()
		db.Exec(`INSERT OR REPLACE INTO ah_scan_history (at, items, body) VALUES (?, ?, ?)`,
			now, len(idx), string(hb))
		// keep the last 48 snapshots (~12h at 4 scans/hour)
		db.Exec(`DELETE FROM ah_scan_history WHERE at < ?`, now-48*900)
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "items": len(in.Items)})
}

// scanCache is the newest stored scan (any character — the AH is realm-wide).
type scanCache struct {
	Name   string
	Realm  string
	At     int64
	Items  []ahScanIn_Item
	Stored string
}

type ahScanIn_Item = struct {
	I int64 `json:"i"`
	P int64 `json:"p"`
	C int64 `json:"c"`
}

// readNewestScan loads the most recently stored scan.
func readNewestScan(db *sql.DB) (scanCache, bool) {
	var body, stored string
	var name, realm string
	err := db.QueryRow(`SELECT name, realm, body, updated_at FROM ah_scan ORDER BY updated_at DESC LIMIT 1`).
		Scan(&name, &realm, &body, &stored)
	if err != nil {
		return scanCache{}, false
	}
	var in ahScanIn
	if json.Unmarshal([]byte(body), &in) != nil {
		return scanCache{}, false
	}
	return scanCache{Name: name, Realm: realm, At: in.At, Items: in.Items, Stored: stored}, true
}

// ahScanStatus serves GET /ah/scan/status — when the last scan landed.
func ahScanStatus(c *gin.Context, db *sql.DB) {
	sc, ok := readNewestScan(db)
	if !ok {
		c.JSON(http.StatusOK, gin.H{"items": 0, "scanned_at": "", "age_seconds": -1})
		return
	}
	age := int64(-1)
	if sc.At > 0 {
		age = time.Now().Unix() - sc.At
	}
	c.JSON(http.StatusOK, gin.H{
		"items":       len(sc.Items),
		"name":        sc.Name,
		"scanned_at":  time.Unix(sc.At, 0).UTC().Format(time.RFC3339),
		"age_seconds": age,
		"stored_at":   sc.Stored,
	})
}

// scanIndex aggregates the newest scan into item_id -> cheapest price/units.
func scanIndex(db *sql.DB) map[int64][2]float64 {
	out := map[int64][2]float64{}
	sc, ok := readNewestScan(db)
	if !ok {
		return out
	}
	for _, it := range sc.Items {
		if it.I <= 0 || it.P <= 0 {
			continue
		}
		cur, seen := out[it.I]
		if !seen || float64(it.P) < cur[0] {
			out[it.I] = [2]float64{float64(it.P), float64(it.C)}
		} else {
			cur[1] += float64(it.C)
			out[it.I] = cur
		}
	}
	return out
}

// --- live flips ------------------------------------------------------------

type liveFlip struct {
	ItemID     int64   `json:"item_id"`
	Name       string  `json:"name"`
	Icon       string  `json:"icon"`
	BuyCopper  float64 `json:"buy_copper"`
	SellCopper float64 `json:"sell_copper"`
	ProfitEach float64 `json:"profit_each"`
	Margin     float64 `json:"margin"`
	Units      int64   `json:"units"`
	Sold24h    int64   `json:"sold_24h"`
	Source     string  `json:"source"` // "scan" | "baseline"
}

// ahLiveFlips serves GET /ah/live-flips — flips priced from the in-game scan
// (minutes old) with the blackwater baseline as the sell price.
func ahLiveFlips(c *gin.Context, db *sql.DB) {
	scan := scanIndex(db)
	live, _, liveAge := snipeCurrent(db)
	// liveSniping is true when the in-game browse poll is fresh — then flips
	// reprice every ~60s, not every 15 min.
	anyLive := false
	for _, a := range liveAge {
		if a <= sniperStaleSeconds {
			anyLive = true
			break
		}
	}
	if len(scan) == 0 && len(live) == 0 {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no auction scan yet — /mh scan in game"})
		return
	}
	listings := listingIndex(db)

	// auction cut: same default as the rest of the AH code
	cut := 0.05
	var cutRaw struct {
		Cut float64 `json:"auction_cut"`
	}
	var firstBody string
	if db.QueryRow(`SELECT body FROM ah_cache WHERE key = 'crafting:171:1'`).Scan(&firstBody) == nil {
		if json.Unmarshal([]byte(firstBody), &cutRaw) == nil && cutRaw.Cut > 0 && cutRaw.Cut < 1 {
			cut = cutRaw.Cut
		}
	}

	// buy price = freshest source (live poll > full scan)
	buy := map[int64]float64{}
	src := map[int64]string{}
	for id, v := range scan {
		buy[id] = v[0]
		src[id] = "scan"
	}
	for id, v := range live {
		buy[id] = v.price
		src[id] = "live"
	}

	rows := []liveFlip{}
	for id, buyCopper := range buy {
		li, known := listings[id]
		if !known || li.MinAsk <= 0 || buyCopper <= 0 {
			continue
		}
		profit := li.MinAsk*(1-cut) - buyCopper
		if profit <= 0 {
			continue
		}
		margin := 0.0
		if li.MinAsk > 0 {
			margin = profit / li.MinAsk
		}
		units := int64(0)
		if v, ok := scan[id]; ok {
			units = int64(v[1])
		}
		s := src[id]
		if s == "live" && liveAge[id] > sniperStaleSeconds {
			s = "stale"
		}
		rows = append(rows, liveFlip{
			ItemID: id, Name: li.Name, Icon: li.Icon,
			BuyCopper: buyCopper, SellCopper: li.MinAsk,
			ProfitEach: profit, Margin: margin,
			Units: units, Sold24h: li.Sold24h,
			Source: s,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ProfitEach > rows[j].ProfitEach })
	if len(rows) > 50 {
		rows = rows[:50]
	}
	c.JSON(http.StatusOK, gin.H{"items": rows, "auction_cut": cut,
		"scanned": len(scan), "live": anyLive})
}

// --- alerts ----------------------------------------------------------------

type goldAlert struct {
	ID       int64   `json:"id"`
	ItemID   int64   `json:"item_id"`
	Name     string  `json:"name"`
	Icon     string  `json:"icon"`
	Target   float64 `json:"target"`
	Note     string  `json:"note"`
	AddedAt  string  `json:"added_at"`
	// live facts
	MinCopper float64 `json:"min_copper"`
	Hit       bool    `json:"hit"`
	Source    string  `json:"source"`
}

// goldAlertsList serves GET /gold/alerts — targets + whether they hit now.
func goldAlertsList(c *gin.Context, db *sql.DB) {
	rows, err := db.Query(`SELECT item_id, name, icon, target, note, added_at FROM gold_alerts ORDER BY added_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type seed struct {
		itemID  int64
		name    string
		icon    string
		target  float64
		note    string
		addedAt string
	}
	var seeds []seed
	for rows.Next() {
		var s seed
		if rows.Scan(&s.itemID, &s.name, &s.icon, &s.target, &s.note, &s.addedAt) == nil {
			seeds = append(seeds, s)
		}
	}
	if len(seeds) == 0 {
		c.JSON(http.StatusOK, gin.H{"items": []goldAlert{}})
		return
	}

	listings := listingIndex(db)
	scan := scanIndex(db)
	out := []goldAlert{}
	for _, s := range seeds {
		a := goldAlert{
			ItemID: s.itemID, Name: s.name, Icon: s.icon,
			Target: s.target, Note: s.note, AddedAt: s.addedAt,
		}
		if li, ok := listings[s.itemID]; ok {
			a.MinCopper = li.MinAsk
			if s.target > 0 && li.MinAsk > 0 && li.MinAsk <= s.target {
				a.Hit = true
			}
			a.Source = "baseline"
		}
		if v, ok := scan[s.itemID]; ok {
			a.MinCopper = v[0]
			if s.target > 0 && v[0] > 0 && v[0] <= s.target {
				a.Hit = true
			}
			a.Source = "scan"
		}
		out = append(out, a)
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}

// goldAlertAdd posts a target price for an item.
func goldAlertAdd(c *gin.Context, db *sql.DB) {
	var in struct {
		ItemID int64   `json:"item_id" binding:"required"`
		Target float64 `json:"target" binding:"required"`
		Note   string  `json:"note"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	li, ok := listingIndex(db)[in.ItemID]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not in tracked listings"})
		return
	}
	_, err := db.Exec(`
		INSERT INTO gold_alerts (item_id, name, icon, target, note) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (item_id) DO UPDATE SET
			target = excluded.target, note = excluded.note, added_at = datetime('now')`,
		in.ItemID, li.Name, li.Icon, in.Target, in.Note)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "name": li.Name})
}

// goldAlertRemove deletes an alert.
func goldAlertRemove(c *gin.Context, db *sql.DB) {
	res, err := db.Exec(`DELETE FROM gold_alerts WHERE item_id = ?`, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// --- buy list --------------------------------------------------------------

type buyRow struct {
	ID       int64   `json:"id"`
	ItemID   int64   `json:"item_id"`
	Name     string  `json:"name"`
	Icon     string  `json:"icon"`
	Qty      int     `json:"qty"`
	Budget   float64 `json:"budget"`
	Note     string  `json:"note"`
	Done     bool    `json:"done"`
	MinCopper float64 `json:"min_copper"`
	Cost     float64 `json:"cost"`
}

// goldBuyList serves GET /gold/buylist — the shopping list with live cost.
func goldBuyList(c *gin.Context, db *sql.DB) {
	rows, err := db.Query(`SELECT id, item_id, name, qty, budget, note, done FROM gold_buylist ORDER BY done ASC, id DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	listings := listingIndex(db)
	scan := scanIndex(db)
	out := []buyRow{}
	total := 0.0
	for rows.Next() {
		var r buyRow
		var done int
		if rows.Scan(&r.ID, &r.ItemID, &r.Name, &r.Qty, &r.Budget, &r.Note, &done) != nil {
			continue
		}
		r.Done = done == 1
		if li, ok := listings[r.ItemID]; ok {
			r.Icon = li.Icon
			r.MinCopper = li.MinAsk
		}
		if v, ok := scan[r.ItemID]; ok {
			r.MinCopper = v[0]
		}
		r.Cost = r.MinCopper * float64(r.Qty)
		if !r.Done {
			total += r.Cost
		}
		out = append(out, r)
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "total": total})
}

// goldBuyAdd posts a buy-list line.
func goldBuyAdd(c *gin.Context, db *sql.DB) {
	var in struct {
		ItemID int64  `json:"item_id" binding:"required"`
		Qty    int    `json:"qty"`
		Budget float64 `json:"budget"`
		Note   string `json:"note"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if in.Qty <= 0 {
		in.Qty = 1
	}
	li, ok := listingIndex(db)[in.ItemID]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not in tracked listings"})
		return
	}
	res, err := db.Exec(`INSERT INTO gold_buylist (item_id, name, qty, budget, note) VALUES (?, ?, ?, ?, ?)`,
		in.ItemID, li.Name, in.Qty, in.Budget, in.Note)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(http.StatusOK, gin.H{"ok": true, "id": id, "name": li.Name})
}

// goldBuyUpdate toggles done / edits qty.
func goldBuyUpdate(c *gin.Context, db *sql.DB) {
	var in struct {
		Done *bool `json:"done"`
		Qty  int   `json:"qty"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var sets []string
	var args []any
	if in.Done != nil {
		sets = append(sets, "done = ?")
		args = append(args, boolInt(*in.Done))
	}
	if in.Qty > 0 {
		sets = append(sets, "qty = ?")
		args = append(args, in.Qty)
	}
	if len(sets) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nothing to update"})
		return
	}
	args = append(args, c.Param("id"))
	_, err := db.Exec(`UPDATE gold_buylist SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// goldBuyRemove deletes a buy-list line.
func goldBuyRemove(c *gin.Context, db *sql.DB) {
	res, err := db.Exec(`DELETE FROM gold_buylist WHERE id = ?`, c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- ledger ----------------------------------------------------------------

type ledgerRow struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Realm    string  `json:"realm"`
	Kind     string  `json:"kind"`
	ItemID   int64   `json:"item_id"`
	ItemName string  `json:"item_name"`
	Qty      int     `json:"qty"`
	Copper   float64 `json:"copper"`
	Note     string  `json:"note"`
	At       string  `json:"at"`
}

// goldLedger serves GET /gold/ledger?name=First — income/expenses.
func goldLedger(c *gin.Context, db *sql.DB) {
	name := c.Query("name")
	q := `SELECT id, name, realm, kind, item_id, item_name, qty, copper, note, at FROM gold_ledger`
	var args []any
	if name != "" {
		q += ` WHERE name = ?`
		args = append(args, name)
	}
	q += ` ORDER BY id DESC LIMIT 200`
	rows, err := db.Query(q, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	out := []ledgerRow{}
	var income, expense float64
	for rows.Next() {
		var r ledgerRow
		if rows.Scan(&r.ID, &r.Name, &r.Realm, &r.Kind, &r.ItemID, &r.ItemName, &r.Qty, &r.Copper, &r.Note, &r.At) != nil {
			continue
		}
		if r.Kind == "sale" || r.Kind == "income" {
			income += r.Copper
		} else {
			expense += r.Copper
		}
		out = append(out, r)
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "income": income, "expense": expense, "net": income - expense})
}

// goldLedgerAdd posts a ledger entry.
func goldLedgerAdd(c *gin.Context, db *sql.DB) {
	var in struct {
		Name     string  `json:"name" binding:"required"`
		Realm    string  `json:"realm"`
		Kind     string  `json:"kind" binding:"required"`
		ItemID   int64   `json:"item_id"`
		ItemName string  `json:"item_name"`
		Qty      int     `json:"qty"`
		Copper   float64 `json:"copper"`
		Note     string  `json:"note"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	switch in.Kind {
	case "sale", "buy", "craft", "income", "expense", "other":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad kind"})
		return
	}
	_, err := db.Exec(`
		INSERT INTO gold_ledger (name, realm, kind, item_id, item_name, qty, copper, note)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Name, in.Realm, in.Kind, in.ItemID, in.ItemName, in.Qty, in.Copper, in.Note)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// --- movers: biggest price drops since the previous scan --------------------

type moverRow struct {
	ItemID    int64   `json:"item_id"`
	Name      string  `json:"name"`
	Icon      string  `json:"icon"`
	NowCopper float64 `json:"now_copper"`
	WasCopper float64 `json:"was_copper"`
	DropPct   float64 `json:"drop_pct"`
	Sold24h   int64   `json:"sold_24h"`
}

// ahScanMovers serves GET /ah/scan/movers — items whose cheapest ask fell
// most between the last two stored scans. This is the real flip signal.
func ahScanMovers(c *gin.Context, db *sql.DB) {
	var at1, at2 int64
	var b1, b2 string
	err := db.QueryRow(`SELECT at, body FROM ah_scan_history ORDER BY at DESC LIMIT 1`).Scan(&at1, &b1)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"items": []moverRow{}, "reason": "no history yet"})
		return
	}
	if db.QueryRow(`SELECT at, body FROM ah_scan_history ORDER BY at DESC LIMIT 1 OFFSET 1`).Scan(&at2, &b2) != nil {
		c.JSON(http.StatusOK, gin.H{"items": []moverRow{}, "reason": "need two scans"})
		return
	}
	var cur, prev map[string]int64
	if json.Unmarshal([]byte(b1), &cur) != nil || json.Unmarshal([]byte(b2), &prev) != nil {
		c.JSON(http.StatusOK, gin.H{"items": []moverRow{}, "reason": "bad history"})
		return
	}
	listings := listingIndex(db)
	rows := []moverRow{}
	for k, now := range cur {
		var id int64
		fmt.Sscanf(k, "%d", &id)
		was, seen := prev[k]
		if !seen || was <= 0 || now >= was {
			continue
		}
		li, known := listings[id]
		if !known {
			continue
		}
		drop := float64(was-now) / float64(was) * 100
		rows = append(rows, moverRow{
			ItemID: id, Name: li.Name, Icon: li.Icon,
			NowCopper: float64(now), WasCopper: float64(was),
			DropPct: drop, Sold24h: li.Sold24h,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].DropPct > rows[j].DropPct })
	if len(rows) > 40 {
		rows = rows[:40]
	}
	c.JSON(http.StatusOK, gin.H{
		"items": rows, "from": time.Unix(at2, 0).UTC().Format(time.RFC3339),
		"to": time.Unix(at1, 0).UTC().Format(time.RFC3339),
	})
}

// --- net worth -------------------------------------------------------------

// goldNetWorth serves GET /gold/networth — gold + bags value + buy-list cost.
func goldNetWorth(c *gin.Context, db *sql.DB) {
	name := c.Query("name")

	var gold float64
	if name != "" {
		db.QueryRow(`SELECT COALESCE(SUM(CAST(gold AS REAL)), 0) FROM characters WHERE name = ?`, name).Scan(&gold)
	} else {
		db.QueryRow(`SELECT COALESCE(SUM(CAST(gold AS REAL)), 0) FROM characters`).Scan(&gold)
	}

	// bags: sum(count * cheapest known price)
	bagsValue := 0.0
	bagsItems := 0
	listings := listingIndex(db)
	scan := scanIndex(db)
	q := `SELECT body FROM bags`
	var args []any
	if name != "" {
		q += ` WHERE name = ?`
		args = append(args, name)
	}
	if rows, err := db.Query(q, args...); err == nil {
		for rows.Next() {
			var body string
			if rows.Scan(&body) != nil {
				continue
			}
			var bg struct {
				Items []struct {
					ID int64 `json:"id"`
					N  int   `json:"n"`
				} `json:"items"`
			}
			if json.Unmarshal([]byte(body), &bg) != nil {
				continue
			}
			for _, it := range bg.Items {
				bagsItems += it.N
				price := 0.0
				if v, ok := scan[it.ID]; ok {
					price = v[0]
				} else if li, ok := listings[it.ID]; ok {
					price = li.MinAsk
				}
				bagsValue += price * float64(it.N)
			}
		}
		rows.Close()
	}

	// queued buy-list cost (open lines only)
	buyCost := 0.0
	if rows, err := db.Query(`SELECT item_id, qty FROM gold_buylist WHERE done = 0`); err == nil {
		for rows.Next() {
			var id int64
			var qty int
			if rows.Scan(&id, &qty) != nil {
				continue
			}
			price := 0.0
			if v, ok := scan[id]; ok {
				price = v[0]
			} else if li, ok := listings[id]; ok {
				price = li.MinAsk
			}
			buyCost += price * float64(qty)
		}
		rows.Close()
	}

	c.JSON(http.StatusOK, gin.H{
		"gold": gold, "bags_value": bagsValue, "bags_items": bagsItems,
		"buy_cost": buyCost, "total": gold + bagsValue,
		"scanned": len(scan) > 0,
	})
}

// --- ledger stats ----------------------------------------------------------

// goldLedgerStats serves GET /gold/ledger/stats — real gold/hour, best day.
func goldLedgerStats(c *gin.Context, db *sql.DB) {
	name := c.Query("name")
	where := ""
	var args []any
	if name != "" {
		where = ` WHERE name = ?`
		args = append(args, name)
	}
	var income, expense float64
	var first, last string
	db.QueryRow(`SELECT COALESCE(SUM(CASE WHEN kind IN ('sale','income') THEN copper ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN kind NOT IN ('sale','income') THEN copper ELSE 0 END),0),
		COALESCE(MIN(at),''), COALESCE(MAX(at),'') FROM gold_ledger`+where, args...).
		Scan(&income, &expense, &first, &last)

	out := gin.H{"income": income, "expense": expense, "net": income - expense}
	if first == "" || last == "" {
		out["hours"] = 0.0
		out["per_hour"] = 0.0
		out["best_day"] = ""
		out["best_day_net"] = 0.0
		out["avg_sale"] = 0.0
		c.JSON(http.StatusOK, out)
		return
	}
	t1, e1 := time.Parse("2006-01-02 15:04:05", first)
	t2, e2 := time.Parse("2006-01-02 15:04:05", last)
	hours := 0.0
	if e1 == nil && e2 == nil && t2.After(t1) {
		hours = t2.Sub(t1).Hours()
	}
	perHour := 0.0
	if hours > 0 {
		perHour = (income - expense) / hours
	}

	// best calendar day by net
	type dayNet struct {
		day string
		net float64
	}
	byDay := map[string]float64{}
	if rows, err := db.Query(`SELECT substr(at,1,10) d,
		SUM(CASE WHEN kind IN ('sale','income') THEN copper ELSE -copper END) n
		FROM gold_ledger`+where+` GROUP BY d`, args...); err == nil {
		for rows.Next() {
			var d string
			var n float64
			if rows.Scan(&d, &n) == nil {
				byDay[d] = n
			}
		}
		rows.Close()
	}
	best := dayNet{}
	for d, n := range byDay {
		if n > best.net {
			best = dayNet{d, n}
		}
	}

	var avgSale float64
	db.QueryRow(`SELECT COALESCE(AVG(copper),0) FROM gold_ledger`+where+
		` AND kind IN ('sale','income')`, args...).Scan(&avgSale)

	out["hours"] = hours
	out["per_hour"] = perHour
	out["best_day"] = best.day
	out["best_day_net"] = best.net
	out["avg_sale"] = avgSale
	c.JSON(http.StatusOK, out)
}

// keep strconv + fmt imported for future use in this file
var _ = strconv.Itoa
var _ = fmt.Sprintf