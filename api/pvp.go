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

// --- PvP ------------------------------------------------------------------
//
// Munkeklubben is a PVP guild on an RPPVP server, so the site needs a PvP
// page: who is the deadliest, who is your nemesis, how did last night's
// battlegrounds go, and where does the guild actually fight.
//
// Data comes from the addon (SavedVariables) -> helper -> here:
//
//	pvpJSON      own honor / HK / rank / BG record / zone heatmap
//	pvpKillsJSON recent kill feed (killer, victim, zone, when)
//	pvpBGJSON    recent battleground results (map, win/loss, KB, deaths)
//
// WHAT THE CLIENT CANNOT GIVE US (verified against the installed addons):
//   - Classic PvP rank titles: UnitPVPRank does not exist on Forever
//     (Spy\Forever.lua says so explicitly). GetPVPRankInfo still answers.
//   - Arena teams / rated brackets: only stubs in Details' luaserver.
//   - COMBAT_LOG_EVENT_UNFILTERED: blocked for addons on this client, so the
//     kill feed is parsed from the combat log CHAT TAB text instead — the
//     same trick Headhunter_altar uses.
//
// Kill feed scope: only kills the addon WITNESSED (combat log range). That is
// fine for a guild page — it is our PvP story, not a server-wide armory.

type pvpStatsIn struct {
	Name         string             `json:"name" binding:"required"`
	Realm        string             `json:"realm"`
	Honor        int64              `json:"honor"`
	HonorToday   int64              `json:"honor_today"`
	HonorSession int64              `json:"honor_session"`
	HK           int64              `json:"hk"`
	HKSession    int64              `json:"hk_session"`
	Rank         int                `json:"rank"`
	RankName     string             `json:"rank_name"`
	BGWins       int                `json:"bg_wins"`
	BGLosses     int                `json:"bg_losses"`
	KB           int                `json:"kb"`
	Deaths       int                `json:"deaths"`
	Zones        map[string][2]int  `json:"zones"` // zone -> [kills, deaths]
}

type pvpKillIn struct {
	Killer string `json:"k"`
	Victim string `json:"v"`
	Zone   string `json:"z"`
	At     int64  `json:"t"`
	Death  bool   `json:"d"` // true = I died (victim is me)
}

type pvpKillsIn struct {
	Name  string      `json:"name" binding:"required"`
	Realm string      `json:"realm"`
	Kills []pvpKillIn `json:"kills"`
}

type pvpBGIn struct {
	Map    string `json:"map"`
	Result string `json:"result"` // win | loss
	KB     int    `json:"kb"`
	Deaths int    `json:"deaths"`
	Honor  int64  `json:"honor"`
	At     int64  `json:"t"`
}

type pvpBGsIn struct {
	Name  string    `json:"name" binding:"required"`
	Realm string    `json:"realm"`
	BGs   []pvpBGIn `json:"bgs"`
}

// pvpStatsPost stores one character's PvP counters (token-protected).
// POST /api/v1/pvp/stats
func pvpStatsPost(c *gin.Context, db *sql.DB) {
	var in pvpStatsIn
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tokenID := c.GetInt64("tokenID")

	// Zone heatmap as compact JSON: {"Durotar":[12,3],...}
	zones := "{}"
	if len(in.Zones) > 0 {
		if b, err := json.Marshal(in.Zones); err == nil {
			zones = string(b)
		}
	}

	_, err := db.Exec(`
		INSERT INTO pvp_stats
			(name, realm, token_id, honor, honor_today, honor_session, hk, hk_session,
			 rank, rank_name, bg_wins, bg_losses, kb, deaths, zones, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))
		ON CONFLICT (name, realm) DO UPDATE SET
			token_id = excluded.token_id,
			honor = excluded.honor,
			honor_today = excluded.honor_today,
			honor_session = excluded.honor_session,
			hk = excluded.hk,
			hk_session = excluded.hk_session,
			rank = excluded.rank,
			rank_name = excluded.rank_name,
			bg_wins = excluded.bg_wins,
			bg_losses = excluded.bg_losses,
			kb = excluded.kb,
			deaths = excluded.deaths,
			zones = excluded.zones,
			updated_at = datetime('now')`,
		in.Name, in.Realm, tokenID, in.Honor, in.HonorToday, in.HonorSession,
		in.HK, in.HKSession, in.Rank, in.RankName, in.BGWins, in.BGLosses,
		in.KB, in.Deaths, zones)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// pvpKillsPost stores witnessed kills/deaths. The addon re-sends its rolling
// buffer every flush, so the UNIQUE index makes this idempotent.
// POST /api/v1/pvp/kills
func pvpKillsPost(c *gin.Context, db *sql.DB) {
	var in pvpKillsIn
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tokenID := c.GetInt64("tokenID")
	added := 0
	for _, k := range in.Kills {
		if k.Killer == "" || k.Victim == "" || k.At <= 0 {
			continue
		}
		at := time.Unix(k.At, 0).UTC().Format("2006-01-02 15:04:05")
		death := 0
		if k.Death {
			death = 1
		}
		res, err := db.Exec(`
			INSERT OR IGNORE INTO pvp_kills
				(killer, victim, zone, death, token_id, at)
			VALUES (?, ?, ?, ?, ?, ?)`,
			truncateRunes(k.Killer, 60), truncateRunes(k.Victim, 60),
			truncateRunes(k.Zone, 60), death, tokenID, at)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				added++
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "added": added})
}

// pvpBGPost stores battleground results (idempotent on name+map+at).
// POST /api/v1/pvp/battlegrounds
func pvpBGPost(c *gin.Context, db *sql.DB) {
	var in pvpBGsIn
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tokenID := c.GetInt64("tokenID")
	added := 0
	for _, b := range in.BGs {
		if b.Map == "" || b.At <= 0 {
			continue
		}
		result := "loss"
		if b.Result == "win" {
			result = "win"
		}
		at := time.Unix(b.At, 0).UTC().Format("2006-01-02 15:04:05")
		res, err := db.Exec(`
			INSERT OR IGNORE INTO pvp_battlegrounds
				(name, realm, map, result, kb, deaths, honor, token_id, at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			in.Name, in.Realm, truncateRunes(b.Map, 60), result,
			b.KB, b.Deaths, b.Honor, tokenID, at)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				added++
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "added": added})
}

// --- read side -------------------------------------------------------------

type pvpLeaderRow struct {
	Name       string  `json:"name"`
	Realm      string  `json:"realm"`
	Class      string  `json:"class"`
	Level      int     `json:"level"`
	Honor      int64   `json:"honor"`
	HonorToday int64   `json:"honor_today"`
	HK         int64   `json:"hk"`
	RankName   string  `json:"rank_name"`
	BGWins     int     `json:"bg_wins"`
	BGLosses   int     `json:"bg_losses"`
	KB         int     `json:"kb"`
	Deaths     int     `json:"deaths"`
	KDRatio    float64 `json:"kd_ratio"`
	UpdatedAt  string  `json:"updated_at"`
}

type pvpKillRow struct {
	Killer string `json:"killer"`
	Victim string `json:"victim"`
	Zone   string `json:"zone"`
	Death  bool   `json:"death"`
	At     string `json:"at"`
}

type pvpBGRow struct {
	Name   string `json:"name"`
	Map    string `json:"map"`
	Result string `json:"result"`
	KB     int    `json:"kb"`
	Deaths int    `json:"deaths"`
	Honor  int64  `json:"honor"`
	At     string `json:"at"`
}

type pvpZoneRow struct {
	Zone   string `json:"zone"`
	Kills  int    `json:"kills"`
	Deaths int    `json:"deaths"`
}

type pvpReadiness struct {
	Name   string   `json:"name"`
	Class  string   `json:"class"`
	Level  int      `json:"level"`
	AvgIlv float64  `json:"avg_ilvl"`
	Issues []string `json:"issues"`
}

// pvpData serves the whole PvP page in one public call.
// GET /api/v1/pvp
func pvpData(c *gin.Context, db *sql.DB) {
	// 1. leaderboard — pvp_stats joined with characters for class/level
	leaderboard := []pvpLeaderRow{}
	rows, err := db.Query(`
		SELECT p.name, p.realm, COALESCE(ch.class,''), COALESCE(ch.level,0),
		       p.honor, p.honor_today, p.hk, p.rank_name,
		       p.bg_wins, p.bg_losses, p.kb, p.deaths, p.updated_at
		FROM pvp_stats p
		LEFT JOIN characters ch ON ch.name = p.name AND ch.realm = p.realm
		ORDER BY p.honor DESC, p.hk DESC LIMIT 100`)
	if err == nil {
		for rows.Next() {
			var r pvpLeaderRow
			if rows.Scan(&r.Name, &r.Realm, &r.Class, &r.Level, &r.Honor,
				&r.HonorToday, &r.HK, &r.RankName, &r.BGWins, &r.BGLosses,
				&r.KB, &r.Deaths, &r.UpdatedAt) == nil {
				if r.Deaths > 0 {
					r.KDRatio = float64(r.KB) / float64(r.Deaths)
				} else if r.KB > 0 {
					r.KDRatio = float64(r.KB)
				}
				r.UpdatedAt = sqliteToRFC3339(r.UpdatedAt)
				leaderboard = append(leaderboard, r)
			}
		}
		rows.Close()
	}

	// 2. recent kill feed (newest first)
	kills := []pvpKillRow{}
	krows, err := db.Query(`
		SELECT killer, victim, zone, death, at FROM pvp_kills
		ORDER BY at DESC, id DESC LIMIT 60`)
	if err == nil {
		for krows.Next() {
			var k pvpKillRow
			var death int
			if krows.Scan(&k.Killer, &k.Victim, &k.Zone, &death, &k.At) == nil {
				k.Death = death == 1
				k.At = sqliteToRFC3339(k.At)
				kills = append(kills, k)
			}
		}
		krows.Close()
	}

	// 3. nemesis (enemies who killed us most) + prey (enemies we killed most)
	nemesis := pvpNameCount(db, `SELECT killer, COUNT(*) FROM pvp_kills
		WHERE death = 1 GROUP BY killer ORDER BY COUNT(*) DESC LIMIT 10`)
	prey := pvpNameCount(db, `SELECT victim, COUNT(*) FROM pvp_kills
		WHERE death = 0 GROUP BY victim ORDER BY COUNT(*) DESC LIMIT 10`)

	// 4. battleground results
	bgs := []pvpBGRow{}
	brows, err := db.Query(`
		SELECT name, map, result, kb, deaths, honor, at FROM pvp_battlegrounds
		ORDER BY at DESC, id DESC LIMIT 40`)
	if err == nil {
		for brows.Next() {
			var b pvpBGRow
			if brows.Scan(&b.Name, &b.Map, &b.Result, &b.KB, &b.Deaths,
				&b.Honor, &b.At) == nil {
				b.At = sqliteToRFC3339(b.At)
				bgs = append(bgs, b)
			}
		}
		brows.Close()
	}

	// 5. zone heatmap — merged from every character's zones JSON
	zones := pvpZoneHeat(db)

	// 6. readiness — gear gaps from the synced detail JSON
	readiness := pvpReadinessList(db)

	// 7. guild totals
	var totalHonor, totalHK int64
	var totalKills, totalDeaths, totalWins, totalLosses int
	_ = db.QueryRow(`SELECT COALESCE(SUM(honor),0), COALESCE(SUM(hk),0),
		COALESCE(SUM(kb),0), COALESCE(SUM(deaths),0),
		COALESCE(SUM(bg_wins),0), COALESCE(SUM(bg_losses),0) FROM pvp_stats`).
		Scan(&totalHonor, &totalHK, &totalKills, &totalDeaths, &totalWins, &totalLosses)

	c.JSON(http.StatusOK, gin.H{
		"leaderboard":   leaderboard,
		"kills":         kills,
		"nemesis":       nemesis,
		"prey":          prey,
		"battlegrounds": bgs,
		"zones":         zones,
		"readiness":     readiness,
		"totals": gin.H{
			"honor":     totalHonor,
			"hk":        totalHK,
			"kills":     totalKills,
			"deaths":    totalDeaths,
			"bg_wins":   totalWins,
			"bg_losses": totalLosses,
		},
	})
}

// pvpNameCount runs a "name, count" query into [{name, kills}].
func pvpNameCount(db *sql.DB, q string) []gin.H {
	out := []gin.H{}
	rows, err := db.Query(q)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var n int
		if rows.Scan(&name, &n) == nil && name != "" {
			out = append(out, gin.H{"name": name, "kills": n})
		}
	}
	return out
}

// pvpZoneHeat merges every character's zone counters into one ranked list.
func pvpZoneHeat(db *sql.DB) []pvpZoneRow {
	merged := map[string][2]int{}
	rows, err := db.Query(`SELECT zones FROM pvp_stats WHERE zones <> ''`)
	if err == nil {
		for rows.Next() {
			var body string
			if rows.Scan(&body) != nil {
				continue
			}
			var z map[string][2]int
			if json.Unmarshal([]byte(body), &z) != nil {
				continue
			}
			for name, v := range z {
				cur := merged[name]
				cur[0] += v[0]
				cur[1] += v[1]
				merged[name] = cur
			}
		}
		rows.Close()
	}
	out := make([]pvpZoneRow, 0, len(merged))
	for name, v := range merged {
		out = append(out, pvpZoneRow{Zone: name, Kills: v[0], Deaths: v[1]})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Kills+out[i].Deaths > out[j].Kills+out[j].Deaths
	})
	if len(out) > 15 {
		out = out[:15]
	}
	return out
}

// pvpExpectedSlots is the gear a PvP-ready character should have filled.
var pvpExpectedSlots = []string{
	"Head", "Neck", "Shoulder", "Back", "Chest", "Wrist", "Hands", "Waist",
	"Legs", "Feet", "Ring1", "Ring2", "Trinket1", "Trinket2", "MainHand", "OffHand",
}

// pvpReadinessList flags gear gaps per character from the synced detail JSON.
// Honest limits: the addon sends slot/ilvl/quality only — no enchant or gem
// data — so this checks MISSING slots and slots far below the character's own
// average, nothing more.
func pvpReadinessList(db *sql.DB) []pvpReadiness {
	out := []pvpReadiness{}
	rows, err := db.Query(`
		SELECT name, COALESCE(class,''), COALESCE(level,0), COALESCE(detail,'')
		FROM characters WHERE detail <> '' ORDER BY level DESC LIMIT 100`)
	if err != nil {
		return out
	}
	defer rows.Close()

	type gearItem struct {
		Slot string  `json:"slot"`
		Ilvl float64 `json:"ilvl"`
	}
	for rows.Next() {
		var name, class, detail string
		var level int
		if rows.Scan(&name, &class, &level, &detail) != nil {
			continue
		}
		// The characters.detail column stores a BARE gear array
		// ([{slot,ilvl,...}]), not an object with a "gear" key. Accept both
		// shapes so this keeps working if the payload ever gains a wrapper.
		var gear []gearItem
		if json.Unmarshal([]byte(detail), &gear) != nil || len(gear) == 0 {
			var wrapped struct {
				Gear []gearItem `json:"gear"`
			}
			if json.Unmarshal([]byte(detail), &wrapped) != nil || len(wrapped.Gear) == 0 {
				continue
			}
			gear = wrapped.Gear
		}
		bySlot := map[string]float64{}
		var sum float64
		for _, g := range gear {
			bySlot[g.Slot] = g.Ilvl
			sum += g.Ilvl
		}
		avg := sum / float64(len(gear))
		issues := []string{}
		for _, slot := range pvpExpectedSlots {
			ilvl, ok := bySlot[slot]
			if !ok {
				issues = append(issues, "empty "+slot)
				continue
			}
			if avg > 0 && ilvl < avg*0.7 {
				issues = append(issues, slot+" ilvl "+strconv.FormatFloat(ilvl, 'f', 0, 64))
			}
		}
		if len(issues) == 0 {
			continue
		}
		out = append(out, pvpReadiness{
			Name: name, Class: class, Level: level,
			AvgIlv: float64(int(avg*10)) / 10,
			Issues: issues,
		})
	}
	return out
}

// pvpMe serves one character's own PvP record + their personal nemesis/prey.
// GET /api/v1/pvp/me?name=First (member token required)
func pvpMe(c *gin.Context, db *sql.DB) {
	tokenID := c.GetInt64("tokenID")
	if tokenID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "member token required"})
		return
	}
	name := strings.TrimSpace(c.Query("name"))
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}

	var r pvpLeaderRow
	err := db.QueryRow(`
		SELECT p.name, p.realm, COALESCE(ch.class,''), COALESCE(ch.level,0),
		       p.honor, p.honor_today, p.hk, p.rank_name,
		       p.bg_wins, p.bg_losses, p.kb, p.deaths, p.updated_at
		FROM pvp_stats p
		LEFT JOIN characters ch ON ch.name = p.name AND ch.realm = p.realm
		WHERE p.name = ? AND p.token_id = ?`, name, tokenID).
		Scan(&r.Name, &r.Realm, &r.Class, &r.Level, &r.Honor, &r.HonorToday,
			&r.HK, &r.RankName, &r.BGWins, &r.BGLosses, &r.KB, &r.Deaths, &r.UpdatedAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusOK, gin.H{"reported": false})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if r.Deaths > 0 {
		r.KDRatio = float64(r.KB) / float64(r.Deaths)
	}
	r.UpdatedAt = sqliteToRFC3339(r.UpdatedAt)

	nemesis := pvpNameCount(db, `SELECT killer, COUNT(*) FROM pvp_kills
		WHERE death = 1 AND token_id = `+strconv.FormatInt(tokenID, 10)+`
		GROUP BY killer ORDER BY COUNT(*) DESC LIMIT 5`)
	prey := pvpNameCount(db, `SELECT victim, COUNT(*) FROM pvp_kills
		WHERE death = 0 AND token_id = `+strconv.FormatInt(tokenID, 10)+`
		GROUP BY victim ORDER BY COUNT(*) DESC LIMIT 5`)

	c.JSON(http.StatusOK, gin.H{
		"reported": true,
		"stats":    r,
		"nemesis":  nemesis,
		"prey":     prey,
	})
}
