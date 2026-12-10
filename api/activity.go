package main

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// --- guild pulse -----------------------------------------------------------
//
// "What has the guild been doing lately?" — one merged, time-ordered feed
// built from the tables we already write (journals, scenes, lore, profiles,
// crafting orders, LFM groups, events, announcements).
//
// Deliberately NO new table and NO write hooks: the feed is derived, so it
// works retroactively on data that already exists, can never drift out of
// sync with the real tables, and adding a new source is one line in the
// UNION below.

type pulseItem struct {
	Kind    string `json:"kind"`
	Icon    string `json:"icon"`
	Actor   string `json:"actor"`
	Text    string `json:"text"`
	Subject string `json:"subject"`
	Ref     string `json:"ref"` // row id (or character name) — lets the UI jump to it
	At      string `json:"at"`
}

// pulseMeta maps a source kind to its icon + verb. Keep in sync with the
// UNION in activityFeed.
var pulseMeta = map[string]struct{ icon, text string }{
	"journal":      {"📖", "wrote a journal"},
	"scene":        {"🎭", "logged a scene"},
	"lore":         {"📜", "added lore"},
	"profile":      {"🧙", "wrote an RP profile"},
	"order":        {"🔨", "needs crafted"},
	"lfm":          {"👥", "is looking for more"},
	"event":        {"📅", "scheduled an event"},
	"announcement": {"📣", "posted an announcement"},
	"levelup":      {"⭐", "reached level"},
}

// activityFeed serves GET /activity?limit=30&since=YYYY-MM-DD HH:MM:SS
//
// Public read — the guild pulse is not private. `since` lets the website
// poll for "anything new?" without re-rendering the whole list.
func activityFeed(c *gin.Context, db *sql.DB) {
	limit := 30
	if v, err := strconv.Atoi(c.Query("limit")); err == nil && v > 0 && v <= 200 {
		limit = v
	}
	since := strings.TrimSpace(c.Query("since"))
	// Accept RFC3339 (what the feed returns) as well as SQLite's own format,
	// so a client can feed a timestamp straight back in.
	if t, err := time.Parse(time.RFC3339, since); err == nil {
		since = t.UTC().Format("2006-01-02 15:04:05")
	}

	// Every source is already timestamped in SQLite's "YYYY-MM-DD HH:MM:SS"
	// format, so a plain lexicographic ORDER BY is correct.
	q := `
		SELECT kind, actor, subject, ref, at FROM (
			SELECT 'journal' AS kind,
			       COALESCE(NULLIF(character, ''), author) AS actor,
			       title AS subject, CAST(id AS TEXT) AS ref, created_at AS at
			  FROM rp_journals
			UNION ALL
			SELECT 'scene', COALESCE(NULLIF(author, ''), participants), title, CAST(id AS TEXT), created_at
			  FROM rp_scenes
			UNION ALL
			SELECT 'lore', author, title, CAST(id AS TEXT), updated_at
			  FROM rp_lore
			UNION ALL
			SELECT 'profile', character, summary, character, updated_at
			  FROM rp_profiles
			UNION ALL
			SELECT 'order', wanted_by, item_name, CAST(id AS TEXT), created_at
			  FROM orders WHERE item_name NOT LIKE 'LFM: %'
			UNION ALL
			SELECT 'lfm', wanted_by, item_name, CAST(id AS TEXT), created_at
			  FROM orders WHERE item_name LIKE 'LFM: %'
			UNION ALL
			SELECT 'event', '', title, CAST(id AS TEXT), created_at
			  FROM events
			UNION ALL
			SELECT 'announcement', '', title, CAST(id AS TEXT), created_at
			  FROM announcements
			UNION ALL
			SELECT 'levelup', name, 'level ' || level, CAST(id AS TEXT), at
			  FROM level_ups
		)`
	args := []any{}
	if since != "" {
		q += ` WHERE at >= ?`
		args = append(args, since)
	}
	q += ` ORDER BY at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := db.Query(q, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	items := []pulseItem{}
	for rows.Next() {
		var kind, actor, subject, ref, at string
		if rows.Scan(&kind, &actor, &subject, &ref, &at) != nil {
			continue
		}
		meta, ok := pulseMeta[kind]
		if !ok {
			continue
		}
		// LFM rows are stored as "LFM: <title>" — strip the marker.
		if kind == "lfm" {
			subject = strings.TrimPrefix(subject, "LFM: ")
		}
		// Level-ups read better as "reached level 42" than "reached level “level 42”".
		if kind == "levelup" {
			items = append(items, pulseItem{
				Kind:    kind,
				Icon:    meta.icon,
				Actor:   strings.TrimSpace(actor),
				Text:    meta.text + " " + strings.TrimPrefix(subject, "level "),
				Subject: "",
				Ref:     ref,
				At:      sqliteToRFC3339(at),
			})
			continue
		}
		items = append(items, pulseItem{
			Kind:    kind,
			Icon:    meta.icon,
			Actor:   strings.TrimSpace(actor),
			Text:    meta.text,
			Subject: truncateRunes(strings.TrimSpace(subject), 90),
			Ref:     ref,
			At:      sqliteToRFC3339(at),
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// sqliteToRFC3339 converts SQLite's "2006-01-02 15:04:05" (UTC) into an
// RFC3339 string with a Z suffix. Without this the browser parses the bare
// string as LOCAL time and every row shows the wrong "x ago".
func sqliteToRFC3339(s string) string {
	t, err := time.Parse("2006-01-02 15:04:05", s)
	if err != nil {
		return s
	}
	return t.UTC().Format(time.RFC3339)
}

// truncateRunes cuts s to at most n runes, adding an ellipsis when cut.
// Rune-based so emoji and accented names are never split mid-character.
func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n])) + "…"
}
