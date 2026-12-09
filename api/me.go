package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// parseDBTime reads SQLite's "2006-01-02 15:04:05" (UTC) into a time.Time.
func parseDBTime(s string) time.Time {
	t, err := time.Parse("2006-01-02 15:04:05", s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// ledgerStatsFor returns income/expense/per-hour for one character, or nil
// when the ledger has no rows for them.
func ledgerStatsFor(db *sql.DB, name string) *meLedger {
	var income, expense float64
	var first, last string
	err := db.QueryRow(`SELECT
		COALESCE(SUM(CASE WHEN kind IN ('sale','income') THEN copper ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN kind NOT IN ('sale','income') THEN copper ELSE 0 END),0),
		COALESCE(MIN(at),''), COALESCE(MAX(at),'')
		FROM gold_ledger WHERE name = ?`, name).Scan(&income, &expense, &first, &last)
	if err != nil {
		return nil
	}
	out := &meLedger{Income: income, Expense: expense, Net: income - expense}
	t1, e1 := time.Parse("2006-01-02 15:04:05", first)
	t2, e2 := time.Parse("2006-01-02 15:04:05", last)
	if e1 == nil && e2 == nil && t2.After(t1) {
		if hours := t2.Sub(t1).Hours(); hours > 0 {
			out.PerHour = out.Net / hours
		}
	}
	return out
}

// --- "Your character" dashboard -------------------------------------------
//
// One call that answers "what is going on with MY character right now?" —
// the personalised replacement for the generic guild stat cards.
//
// Everything here is already synced by the addon + helper:
//   characters  — level, class, race, spec, ilvl, gold, zone, /played, profs
//   quest_logs  — the quest log + XP progress
//   bags        — bag contents (valued against the cached market)
//   presence    — is the character in game right now
//   gold_ledger — real income/expense for this character
//   rp_profiles — do they have an RP profile yet
//
// Plus the static facts we already serve elsewhere: upcoming level unlocks
// (unlocks.go), the talent hint for their level (talents.go) and the leveling
// route bracket (leveling.go).
//
// OWNERSHIP: the character must be synced under the caller's token, so nobody
// can read another member's private dashboard.

type meProfession struct {
	Name  string `json:"name"`
	Skill int    `json:"skill"`
}

type meQuestSummary struct {
	Total     int    `json:"total"`
	Complete  int    `json:"complete"`
	XP        int    `json:"xp"`
	XPMax     int    `json:"xp_max"`
	XPPct     int    `json:"xp_pct"`
	UpdatedAt string `json:"updated_at"`
}

type meNextQuest struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Level    int    `json:"level"`
	Complete bool   `json:"complete"`
}

type meBags struct {
	Items int     `json:"items"`
	Value float64 `json:"value"` // copper
}

type meLedger struct {
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Net     float64 `json:"net"`
	PerHour float64 `json:"per_hour"`
}

// meDashboard serves GET /me/dashboard?name=First (member token required).
func meDashboard(c *gin.Context, db *sql.DB) {
	myID := c.GetInt64("tokenID")
	if myID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "member token required"})
		return
	}
	name := strings.TrimSpace(c.Query("name"))
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}

	// The character row — and the ownership check in one query.
	var ch Character
	var updatedAt string
	err := db.QueryRow(`
		SELECT id, token_id, name, last_name, realm, race, class, level, ilvl,
		       spec, spec_icon, bid, zone, played, professions, prof_levels, gold,
		       detail, updated_at
		FROM characters WHERE name = ? AND token_id = ?`, name, myID).
		Scan(&ch.ID, &ch.TokenID, &ch.Name, &ch.LastName, &ch.Realm, &ch.Race, &ch.Class,
			&ch.Level, &ch.ILvl, &ch.Spec, &ch.SpecIcon, &ch.Bid, &ch.Zone, &ch.Played,
			&ch.Professions, &ch.ProfLevels, &ch.Gold, &ch.Detail, &updatedAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "that character is not yours — sync it in game first (/reload)"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ch.UpdatedAt = parseDBTime(updatedAt)

	// --- quest log + XP progress ---
	quests := meQuestSummary{}
	nextQuests := []meNextQuest{}
	var qbody, qupdated string
	if err := db.QueryRow(`SELECT body, updated_at FROM quest_logs WHERE name = ?`, name).
		Scan(&qbody, &qupdated); err == nil {
		var log questLogIn
		if json.Unmarshal([]byte(qbody), &log) == nil {
			quests.Total = len(log.Quests)
			quests.XP = log.XP
			quests.XPMax = log.XPMax
			quests.UpdatedAt = qupdated
			if log.XPMax > 0 {
				quests.XPPct = int(float64(log.XP) / float64(log.XPMax) * 100)
				if quests.XPPct > 100 {
					quests.XPPct = 100
				}
			}
			for _, q := range log.Quests {
				if q.Complete {
					quests.Complete++
				}
			}
			// "Do next": incomplete quests, lowest level first (turn-ins first).
			open := make([]questEntry, 0, len(log.Quests))
			for _, q := range log.Quests {
				if !q.Complete && !q.Failed {
					open = append(open, q)
				}
			}
			sort.SliceStable(open, func(i, j int) bool {
				return open[i].Level < open[j].Level
			})
			for i, q := range open {
				if i >= 5 {
					break
				}
				nextQuests = append(nextQuests, meNextQuest{
					ID: q.ID, Title: q.Title, Level: q.Level, Complete: q.Complete,
				})
			}
		}
	}

	// --- bags value (count × cheapest known price) ---
	bags := meBags{}
	listings := listingIndex(db)
	scan := scanIndex(db)
	var bbody string
	if err := db.QueryRow(`SELECT body FROM bags WHERE name = ?`, name).Scan(&bbody); err == nil {
		var items []struct {
			ID int64 `json:"id"`
			N  int   `json:"n"`
		}
		if json.Unmarshal([]byte(bbody), &items) == nil {
			for _, it := range items {
				bags.Items += it.N
				price := 0.0
				if v, ok := scan[it.ID]; ok {
					price = v[0]
				} else if li, ok := listings[it.ID]; ok {
					price = li.MinAsk
				}
				bags.Value += price * float64(it.N)
			}
		}
	}

	// --- presence: in game right now? ---
	online := false
	var pOnline int
	var pSeen string
	if err := db.QueryRow(`SELECT online, last_seen FROM presence WHERE name = ?`, name).
		Scan(&pOnline, &pSeen); err == nil {
		if t := parseDBTime(pSeen); !t.IsZero() {
			online = pOnline == 1 && time.Since(t) < presenceTTL
		}
	}

	// --- gold ledger for this character ---
	ledger := meLedger{}
	if stats := ledgerStatsFor(db, name); stats != nil {
		ledger = *stats
	}

	// --- professions "Tailoring:225,Enchanting:5" ---
	profs := []meProfession{}
	for _, one := range strings.Split(ch.ProfLevels, ",") {
		one = strings.TrimSpace(one)
		if one == "" {
			continue
		}
		parts := strings.SplitN(one, ":", 2)
		p := meProfession{Name: strings.TrimSpace(parts[0])}
		if len(parts) == 2 {
			p.Skill, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
		}
		if p.Name != "" {
			profs = append(profs, p)
		}
	}

	// --- RP profile exists? ---
	hasProfile := false
	var n int
	if db.QueryRow(`SELECT COUNT(*) FROM rp_profiles WHERE character = ?`, name).Scan(&n) == nil {
		hasProfile = n > 0
	}

	// --- static facts: unlocks, talent hint, leveling route ---
	unlocks := unlocksFor(ch.Class, ch.Level)
	talent := gin.H{}
	if g, b := talentHintFor(ch.Class, ch.Level); b != nil {
		talent = gin.H{"spec": g.Spec, "min": b.Min, "max": b.Max, "hint": b.Hint}
	}
	route := routeFor(ch.Level, ch.Race)

	c.JSON(http.StatusOK, gin.H{
		"character":   ch,
		"online":      online,
		"quests":      quests,
		"next_quests": nextQuests,
		"bags":        bags,
		"ledger":      ledger,
		"professions": profs,
		"rp_profile":  hasProfile,
		"unlocks":     unlocks,
		"talent":      talent,
		"route":       route,
	})
}
