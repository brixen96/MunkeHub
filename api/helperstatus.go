package main

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// --- helper error reporting (H2) --------------------------------------------
//
// The helper runs hidden on each member's PC. Until now a failure (bad token,
// API down, unreadable SavedVariables) only landed in helper.log on that
// member's disk — invisible to everyone else.
//
// The helper now POSTs its state here whenever something changes, and the
// website shows it. This is deliberately tiny: one row per token, overwritten
// on every report. No history, no growth.

type helperReportIn struct {
	Version     string `json:"version"`
	File        string `json:"file"`
	API         string `json:"api"`
	SyncCount   int    `json:"sync_count"`
	LastSyncOK  bool   `json:"last_sync_ok"`
	LastSyncAt  string `json:"last_sync_at"`
	LastError   string `json:"last_error"`
	LastErrorAt string `json:"last_error_at"`
	LastErrorEP string `json:"last_error_endpoint"`
	UptimeSecs  int64  `json:"uptime_seconds"`
}

// helperReport stores the caller's helper state (token-protected).
// POST /api/v1/helper/report
func helperReport(c *gin.Context, db *sql.DB) {
	var in helperReportIn
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tokenID := c.GetInt64("tokenID")

	// Trim anything that could be huge or sensitive. The file path is useful
	// for debugging but must not leak a full home directory — keep the tail.
	file := in.File
	if len(file) > 200 {
		file = "…" + file[len(file)-197:]
	}
	errMsg := in.LastError
	if len(errMsg) > 300 {
		errMsg = errMsg[:300]
	}

	ok := 0
	if in.LastSyncOK {
		ok = 1
	}
	_, err := db.Exec(`
		INSERT INTO helper_status
			(token_id, version, file, api, sync_count, last_sync_ok, last_sync_at,
			 last_error, last_error_at, last_error_endpoint, uptime_seconds, reported_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))
		ON CONFLICT (token_id) DO UPDATE SET
			version = excluded.version,
			file = excluded.file,
			api = excluded.api,
			sync_count = excluded.sync_count,
			last_sync_ok = excluded.last_sync_ok,
			last_sync_at = excluded.last_sync_at,
			last_error = excluded.last_error,
			last_error_at = excluded.last_error_at,
			last_error_endpoint = excluded.last_error_endpoint,
			uptime_seconds = excluded.uptime_seconds,
			reported_at = datetime('now')`,
		tokenID, in.Version, file, in.API, in.SyncCount, ok, in.LastSyncAt,
		errMsg, in.LastErrorAt, in.LastErrorEP, in.UptimeSecs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// helperStatusGet serves the caller's own helper state.
// GET /api/v1/helper/status (token-protected)
func helperStatusGet(c *gin.Context, db *sql.DB) {
	tokenID := c.GetInt64("tokenID")
	var (
		version, file, api, lastSyncAt, lastError, lastErrorAt, lastErrorEP, reportedAt string
		syncCount, uptime                                                               int64
		lastSyncOK                                                                      int
	)
	err := db.QueryRow(`
		SELECT version, file, api, sync_count, last_sync_ok, last_sync_at,
		       last_error, last_error_at, last_error_endpoint, uptime_seconds, reported_at
		FROM helper_status WHERE token_id = ?`, tokenID).
		Scan(&version, &file, &api, &syncCount, &lastSyncOK, &lastSyncAt,
			&lastError, &lastErrorAt, &lastErrorEP, &uptime, &reportedAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusOK, gin.H{"reported": false})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// "live" = the helper reported within the last 2 minutes. The helper
	// reports every 60s, so two missed reports means it stopped.
	live := false
	if t, e := time.Parse("2006-01-02 15:04:05", reportedAt); e == nil {
		live = time.Since(t) < 2*time.Minute
	}

	c.JSON(http.StatusOK, gin.H{
		"reported":            true,
		"live":                live,
		"version":             version,
		"file":                file,
		"api":                 api,
		"sync_count":          syncCount,
		"last_sync_ok":        lastSyncOK == 1,
		"last_sync_at":        sqliteToRFC3339(lastSyncAt),
		"last_error":          lastError,
		"last_error_at":       sqliteToRFC3339(lastErrorAt),
		"last_error_endpoint": lastErrorEP,
		"uptime_seconds":      uptime,
		"reported_at":         sqliteToRFC3339(reportedAt),
	})
}
