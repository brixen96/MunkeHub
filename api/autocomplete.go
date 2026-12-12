package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

// --- MunkeAI autocomplete ---------------------------------------------------
//
// GET /api/v1/ai/autocomplete?q=benedi&limit=8
//
// The chat box suggests item and quest names as you type, so nobody has to
// spell "Benediction" from memory. Sources, cheapest first:
//
//   ah_cache 'items:%'  — every tradeable item the auction poller has seen
//   quest_logs          — every quest title synced by any character
//   orders              — item names people asked for on the Guild Board
//
// Everything is a plain substring match on the lowercased name. Results are
// ranked: exact prefix > word-start prefix > contains, then by source.
//
// PUBLIC (no token): item and quest names are not private — the roster, the
// auction house and the board are all public reads already.

const (
	aiAutoMinChars = 2
	aiAutoMaxLimit = 20
)

type aiAutoItem struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"` // item | quest
	ID      int64  `json:"id,omitempty"`
	Icon    string `json:"icon,omitempty"`
	Quality string `json:"quality,omitempty"`
	Sub     string `json:"sub,omitempty"`
}

// aiAutocomplete serves GET /api/v1/ai/autocomplete.
func aiAutocomplete(c *gin.Context, db *sql.DB) {
	q := strings.ToLower(strings.TrimSpace(c.Query("q")))
	limit := atoiDefault(c.Query("limit"), 8)
	if limit < 1 || limit > aiAutoMaxLimit {
		limit = 8
	}
	if len([]rune(q)) < aiAutoMinChars {
		c.JSON(http.StatusOK, gin.H{"suggestions": []aiAutoItem{}})
		return
	}

	seen := map[string]bool{}
	out := []aiAutoItem{}

	add := func(it aiAutoItem) {
		key := strings.ToLower(it.Name)
		if it.Name == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, it)
	}

	// --- 1. auction house catalog (tradeable items) -------------------------
	rows, err := db.Query(`SELECT body FROM ah_cache WHERE key LIKE 'items:%'`)
	if err == nil {
		for rows.Next() {
			var body string
			if rows.Scan(&body) != nil {
				continue
			}
			var pg ahListingsPage
			if json.Unmarshal([]byte(body), &pg) != nil {
				continue
			}
			for _, it := range pg.Items {
				if strings.Contains(strings.ToLower(it.Name), q) {
					add(aiAutoItem{
						Name: it.Name, Kind: "item", ID: it.ID,
						Icon: it.Icon, Quality: it.Quality,
						Sub: strings.TrimSpace(it.Subclass),
					})
				}
			}
		}
		rows.Close()
	}

	// --- 2. quest titles from every synced quest log ------------------------
	qrows, err := db.Query(`SELECT body FROM quest_logs`)
	if err == nil {
		for qrows.Next() {
			var body string
			if qrows.Scan(&body) != nil {
				continue
			}
			var log questLogIn
			if json.Unmarshal([]byte(body), &log) != nil {
				continue
			}
			for _, qq := range log.Quests {
				if strings.Contains(strings.ToLower(qq.Title), q) {
					add(aiAutoItem{
						Name: qq.Title, Kind: "quest", ID: qq.ID,
						Sub: "quest",
					})
				}
			}
		}
		qrows.Close()
	}

	// --- 3. item names people asked for on the Guild Board ------------------
	orows, err := db.Query(`SELECT DISTINCT item_name FROM orders
		WHERE item_name NOT LIKE 'LFM: %'`)
	if err == nil {
		for orows.Next() {
			var name string
			if orows.Scan(&name) == nil && strings.Contains(strings.ToLower(name), q) {
				add(aiAutoItem{Name: name, Kind: "item", Sub: "crafting order"})
			}
		}
		orows.Close()
	}

	// --- rank: prefix beats word-start beats contains -----------------------
	rank := func(name string) int {
		n := strings.ToLower(name)
		switch {
		case strings.HasPrefix(n, q):
			return 0
		case wordStart(n, q):
			return 1
		default:
			return 2
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := rank(out[i].Name), rank(out[j].Name)
		if ri != rj {
			return ri < rj
		}
		// shorter names first — "Benediction" before "Benediction of the X"
		if len(out[i].Name) != len(out[j].Name) {
			return len(out[i].Name) < len(out[j].Name)
		}
		return out[i].Name < out[j].Name
	})

	if len(out) > limit {
		out = out[:limit]
	}
	c.JSON(http.StatusOK, gin.H{"suggestions": out})
}

// wordStart reports whether q begins a word inside s (space/punct boundary).
func wordStart(s, q string) bool {
	for i := 0; i+len(q) <= len(s); i++ {
		if !strings.HasPrefix(s[i:], q) {
			continue
		}
		if i == 0 {
			return true
		}
		switch s[i-1] {
		case ' ', '-', '\'', ':', ',', '(':
			return true
		}
	}
	return false
}
