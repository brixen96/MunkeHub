// MunkeHub helper — watches the WoW SavedVariables file written by the
// MunkeHub addon and POSTs the character stats to the MunkeHub API.
//
// Two payloads:
//
//	syncJSON  — own character stats        -> POST /api/v1/characters
//	relayJSON — guild members received in-game -> POST /api/v1/relay
//
// NOTE: WoW names the SavedVariables file after the ADDON FOLDER
// (MunkeHub.lua), not the ## SavedVariables: variable (MunkeHubDB).
//
// WoW addons cannot do HTTP, so the addon stores stats in SavedVariables
// (written by the client on /reload or logout) and this helper bridges
// that file to the API.
//
// Usage:
//
//	munkehub-helper.exe -token <your-personal-token> [-api http://server:4711] [-file <path>] [-once]
//	munkehub-helper.exe -install     start silently with Windows
//	munkehub-helper.exe -uninstall   remove auto-start
//
// Self-update: at startup the helper asks GET /api/v1/version; if the
// server has a newer exe it downloads it, verifies the SHA256, swaps the
// file (Windows allows renaming a running exe) and restarts itself.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// version MUST match helperVersion in api/main.go.
const version = "0.8.9"

// defaultAPI is the public MunkeHub link — used when a first-run user just
// presses Enter at the server-address prompt.
const defaultAPI = "http://87.62.99.97:4712"

// Matches ["syncJSON"]="..." or syncJSON="..." in the SavedVariables file.
var syncRe = regexp.MustCompile(`\[?"syncJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["relayJSON"]="..." (array of relayed guild members).
var relayRe = regexp.MustCompile(`\[?"relayJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["detailJSON"]="..." (spec/zone/gear detail for expandable rows).
var detailRe = regexp.MustCompile(`\[?"detailJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["bagsJSON"]="..." (bag contents aggregated by itemID).
var bagsRe = regexp.MustCompile(`\[?"bagsJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["questJSON"]="..." (quest log + objectives for the Quests tab).
var questRe = regexp.MustCompile(`\[?"questJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["recipesJSON"]="..." (learned recipe spell IDs for the Guides tab).
var recipesRe = regexp.MustCompile(`\[?"recipesJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["craftJSON"]="..." (profession skill levels + Legacy talent ranks).
var craftRe = regexp.MustCompile(`\[?"craftJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["ahScanJSON"]="..." (full auction house scan for the Gold tab).
var ahScanRe = regexp.MustCompile(`\[?"ahScanJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["snipeJSON"]="..." (live browse-poll prices for watched items).
var snipeRe = regexp.MustCompile(`\[?"snipeJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["pvpJSON"]="..." (own honor/HK/rank/BG/zone payload).
var pvpRe = regexp.MustCompile(`\[?"pvpJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["pvpKillsJSON"]="..." (witnessed kill feed).
var pvpKillsRe = regexp.MustCompile(`\[?"pvpKillsJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["pvpBGJSON"]="..." (battleground results).
var pvpBGRe = regexp.MustCompile(`\[?"pvpBGJSON"?\]\s*=\s*"((?:\\.|[^"\\])*)"`)

// Matches ["ahOpen"]=true / false (is the in-game AH window open).
var ahOpenRe = regexp.MustCompile(`\[?"ahOpen"?\]\s*=\s*(true|false)`)

const defaultGlob = `C:\Program Files (x86)\World of Warcraft\_forever_\WTF\Account\*\SavedVariables\MunkeHub.lua`

// --- presence ---------------------------------------------------------------
//
// SavedVariables only hit disk on /reload, so file watching can't tell us
// whether someone is IN GAME. Instead we watch for the WoW client process
// (Wow.exe) and heartbeat to POST /api/v1/presence: on state change + a
// keepalive every 60s while online. The API marks a character online while
// keepalives are < 3 min old.

var nameRe = regexp.MustCompile(`"name":"([^"]*)"`)

// wowRunning reports whether the WoW client process is alive.
func wowRunning() bool {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq Wow.exe", "/NH").Output()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(out)), "wow.exe")
}

// startPresence heartbeats the online state until the process exits.
func startPresence(apiURL, token string, getContent func() []byte) {
	go func() {
		var lastOnline bool
		var lastPost time.Time
		var lastAHOpen bool
		for range time.Tick(60 * time.Second) {
			online := wowRunning()
			changed := online != lastOnline
			keepalive := online && time.Since(lastPost) >= 55*time.Second
			if !changed && !keepalive {
				continue
			}
			// character name comes from the last synced payload — the file
			// stores ESCAPED Lua strings, so unescape syncJSON first, then
			// pull the name out of the clean JSON.
			name := ""
			if content := getContent(); content != nil {
				if payload, err := extractField(content, syncRe, "syncJSON"); err == nil {
					if m := nameRe.FindStringSubmatch(payload); m != nil {
						name = m[1]
					}
				}
			}
			if name == "" {
				lastOnline = online
				continue // no sync yet — nothing to attribute the heartbeat to
			}
			// is the in-game auction house window open? (addon writes ahOpen)
			// SavedVariables only flush on /reload, so this is best-effort and
			// may lag — the addon also keeps the live poll fresh while open.
			observedAHOpen := false
			if content := getContent(); content != nil {
				if m := ahOpenRe.FindSubmatch(content); m != nil {
					observedAHOpen = string(m[1]) == "true"
				}
			}
			if observedAHOpen != lastAHOpen {
				lastAHOpen = observedAHOpen
				logf("presence: AH window %s", map[bool]string{true: "OPEN", false: "closed"}[observedAHOpen])
			}
			body, _ := json.Marshal(map[string]any{"name": name, "online": online, "ah_open": observedAHOpen})
			req, err := http.NewRequest("POST", strings.TrimRight(apiURL, "/")+"/api/v1/presence", bytes.NewReader(body))
			if err != nil {
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			client := &http.Client{Timeout: 10 * time.Second}
			res, err := client.Do(req)
			if err != nil {
				continue
			}
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				lastOnline, lastPost = online, time.Now()
				if changed {
					logf("presence: %s -> %s", name, map[bool]string{true: "online", false: "offline"}[online])
				}
			}
		}
	}()
}

func unescapeLua(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case '\\':
			b.WriteByte('\\')
		case '"':
			b.WriteByte('"')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'a':
			b.WriteByte(7)
		case 'b':
			b.WriteByte(8)
		case 'f':
			b.WriteByte(12)
		case 'v':
			b.WriteByte(11)
		default:
			if s[i] >= '0' && s[i] <= '9' {
				j := i
				for j < len(s) && j < i+3 && s[j] >= '0' && s[j] <= '9' {
					j++
				}
				n, _ := strconv.Atoi(s[i:j])
				b.WriteByte(byte(n))
				i = j - 1
			} else {
				b.WriteByte(s[i])
			}
		}
	}
	return b.String()
}

func extractField(content []byte, re *regexp.Regexp, field string) (string, error) {
	m := re.FindSubmatch(content)
	if m == nil {
		return "", fmt.Errorf("%s not found in file (has the addon synced yet? /reload in game first)", field)
	}
	return unescapeLua(string(m[1])), nil
}

// --- self-update -----------------------------------------------------------

type versionInfo struct {
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
	Size    int    `json:"size"`
}

// newerVersion reports whether remote is a higher semver-ish version.
func newerVersion(remote, local string) bool {
	rp := strings.Split(remote, ".")
	lp := strings.Split(local, ".")
	for i := 0; i < len(rp) && i < len(lp); i++ {
		r, _ := strconv.Atoi(rp[i])
		l, _ := strconv.Atoi(lp[i])
		if r != l {
			return r > l
		}
	}
	return len(rp) > len(lp)
}

// checkUpdate downloads a newer helper if available and restarts the
// process. Returns normally if already up to date (or on any error —
// an update problem must never stop the sync loop).
func checkUpdate(apiURL string) {
	client := &http.Client{Timeout: 15 * time.Second}

	res, err := client.Get(strings.TrimRight(apiURL, "/") + "/api/v1/version")
	if err != nil {
		logf("update check skipped: %v", err)
		return
	}
	defer res.Body.Close()
	var vi versionInfo
	if err := json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&vi); err != nil {
		logf("update check skipped: %v", err)
		return
	}
	if !newerVersion(vi.Version, version) {
		return // up to date
	}

	logf("update available: %s -> %s, downloading…", version, vi.Version)
	res2, err := client.Get(strings.TrimRight(apiURL, "/") + "/api/v1/helper.exe")
	if err != nil {
		logf("update download failed: %v", err)
		return
	}
	defer res2.Body.Close()
	if res2.StatusCode != http.StatusOK {
		logf("update download failed: HTTP %d", res2.StatusCode)
		return
	}
	data, err := io.ReadAll(io.LimitReader(res2.Body, 32<<20))
	if err != nil {
		logf("update download failed: %v", err)
		return
	}

	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != strings.ToLower(vi.SHA256) {
		logf("update rejected: checksum mismatch")
		return
	}
	if len(data) != vi.Size {
		logf("update rejected: size mismatch")
		return
	}

	exePath, err := os.Executable()
	if err != nil {
		logf("update failed: %v", err)
		return
	}
	newPath := exePath + ".new"
	if err := os.WriteFile(newPath, data, 0755); err != nil {
		logf("update failed: %v", err)
		return
	}
	// Windows allows renaming a running exe; old file becomes .old and is
	// cleaned up on next update.
	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)
	if err := os.Rename(exePath, oldPath); err != nil {
		logf("update failed: %v", err)
		_ = os.Remove(newPath)
		return
	}
	if err := os.Rename(newPath, exePath); err != nil {
		logf("update failed: %v", err)
		_ = os.Rename(oldPath, exePath) // roll back
		return
	}

	logf("updated to %s — restarting", vi.Version)
	cmd := exec.Command(exePath)
	cmd.Args = os.Args
	if silent {
		cmd.Args = append(cmd.Args, "-silent")
	}
	cmd.Dir = filepath.Dir(exePath)
	_ = cmd.Start()
	os.Exit(0)
}

// --- silent mode: log to file instead of console ---------------------------
var (
	silent  bool
	debug   bool // -debug: log every tick, every field, every POST
	logFile *os.File
)

func logf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if silent {
		if logFile != nil {
			fmt.Fprintf(logFile, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
		}
		return
	}
	fmt.Println(msg)
}

// debugf only speaks when -debug is on — used for per-tick noise.
func debugf(format string, args ...any) {
	if debug {
		logf(format, args...)
	}
}

// --- auto-start with Windows (HKCU Run key, no admin needed) --------------
const runKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
const runName = "MunkeHubHelper"

func installSelf(exePath string) error {
	dir := filepath.Dir(exePath)
	vbsPath := filepath.Join(dir, "munkehub-helper-hidden.vbs")
	// VBS launches the exe with NO console window
	vbs := fmt.Sprintf("CreateObject(\"WScript.Shell\").Run \"\"\"%s\"\" -silent\", 0, False", exePath)
	if err := os.WriteFile(vbsPath, []byte(vbs), 0644); err != nil {
		return err
	}
	out, err := exec.Command("reg", "add", runKey, "/v", runName, "/t", "REG_SZ",
		"/d", fmt.Sprintf("wscript.exe \"%s\"", vbsPath), "/f").CombinedOutput()
	if err != nil {
		return fmt.Errorf("reg add: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func uninstallSelf(exePath string) error {
	out, err := exec.Command("reg", "delete", runKey, "/v", runName, "/f").CombinedOutput()
	if err != nil && !strings.Contains(string(out), "unable to find") {
		return fmt.Errorf("reg delete: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	vbsPath := filepath.Join(filepath.Dir(exePath), "munkehub-helper-hidden.vbs")
	_ = os.Remove(vbsPath)
	return nil
}

// fileConfig is written by scripts/mint-token.ps1 next to the helper exe.
type fileConfig struct {
	API   string `json:"api"`
	Token string `json:"token"`
	// Site is the website URL the helper opens with the token in the URL
	// fragment. Defaults to defaultAPI (the guild link).
	Site string `json:"site"`
}

// siteFromAPI derives the WEBSITE url from the API url.
//
// The API and the website are separate containers on separate ports:
//
//	API      4711  (internal/diagnostics)
//	Website  4712  (what members open)
//
// The helper's -api flag points at the API, so opening that URL in a browser
// gives "404 page not found" — the API has no index page. Swap the port.
func siteFromAPI(apiURL string) string {
	u, err := url.Parse(apiURL)
	if err != nil || u.Host == "" {
		return defaultAPI
	}
	host := u.Hostname()
	port := u.Port()
	switch port {
	case "4711", "":
		port = "4712" // API port (or none) -> website port
	}
	u.Host = net.JoinHostPort(host, port)
	u.Path = ""
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

// openSiteWithToken launches the default browser at <site>#token=<token>.
//
// WHY: Chrome's Private Network Access policy blocks a public HTTP page from
// fetching http://127.0.0.1:4714 (loopback is a "more private address space"
// and the page is not a secure context). No CORS header can fix that — the
// browser refuses before the request is sent. So the helper pushes the token
// to the browser instead of the browser pulling it.
//
// The token travels in the URL *fragment*, which browsers never send to the
// server — it stays on the client. The site reads it, stores it, and strips
// it from the address bar.
func openSiteWithToken(site, token string) error {
	if site == "" {
		site = defaultAPI
	}
	// Strip any existing fragment so we never stack tokens.
	if i := strings.Index(site, "#"); i >= 0 {
		site = site[:i]
	}
	target := site + "#token=" + url.QueryEscape(token)
	logf("opening browser: %s#token=…", site)
	// `cmd /c start "" "<url>"` — the empty title argument is required so
	// Windows does not treat the URL as a window title.
	cmd := exec.Command("cmd", "/c", "start", "", target)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not open the browser: %w", err)
	}
	return nil
}

func loadConfig() fileConfig {
	var cfg fileConfig
	paths := []string{"config.json"}
	if exe, err := os.Executable(); err == nil {
		paths = append([]string{filepath.Join(filepath.Dir(exe), "config.json")}, paths...)
	}
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil {
			if json.Unmarshal(b, &cfg) == nil && (cfg.API != "" || cfg.Token != "") {
				return cfg
			}
		}
	}
	return cfg
}

func findFile(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	matches, err := filepath.Glob(defaultGlob)
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("MunkeHub.lua not found yet — log into WoW with the MunkeHub addon enabled, then /reload (or log out) so WoW writes the file, then run this again")
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("multiple WoW accounts found, use -file:\n  %s", strings.Join(matches, "\n  "))
	}
	return matches[0], nil
}

func post(apiURL, token, path, payload string) error {
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(apiURL, "/")+path,
		bytes.NewReader([]byte(payload)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
	if res.StatusCode >= 300 {
		return fmt.Errorf("API %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// injectSnipeWanted fetches the wanted item ids and writes them into the
// SavedVariables file as snipeWanted, so the addon polls them on next launch.
// Only called while WoW is closed — the file must not be touched live.
func injectSnipeWanted(apiURL, token, path string) {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(apiURL, "/")+"/api/v1/gold/sniper/ids", nil)
	if err != nil {
		logf("snipe: build request failed: %v", err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		logf("snipe: fetch wanted ids failed: %v", err)
		return
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		logf("snipe: fetch wanted ids HTTP %d", res.StatusCode)
		return
	}
	var out struct {
		IDs     []int64          `json:"ids"`
		Targets map[string]int64 `json:"targets"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		logf("snipe: bad ids payload: %v", err)
		return
	}
	if len(out.IDs) == 0 {
		debugf("snipe: no watched ids on the API")
		return
	}
	// build a Lua table literal: { [123]=true, [456]=true }
	var b strings.Builder
	b.WriteString("{")
	for _, id := range out.IDs {
		fmt.Fprintf(&b, "[%d]=true,", id)
	}
	b.WriteString("}")

	// targets: id -> alert price in copper (0 = watch only, no toast)
	var t strings.Builder
	t.WriteString("{")
	for id, copper := range out.Targets {
		if copper > 0 {
			fmt.Fprintf(&t, "[%s]=%d,", id, copper)
		}
	}
	t.WriteString("}")

	content, err := os.ReadFile(path)
	if err != nil {
		logf("snipe: read SavedVariables failed: %v", err)
		return
	}
	re := regexp.MustCompile(`\[?"snipeWanted"?\]\s*=\s*\{[^}]*\}`)
	repl := fmt.Sprintf(`["snipeWanted"] = %s`, b.String())
	updated := re.ReplaceAll(content, []byte(repl))

	// snipeTargets: same trick, separate key so the addon can read both
	tre := regexp.MustCompile(`\[?"snipeTargets"?\]\s*=\s*\{[^}]*\}`)
	trepl := fmt.Sprintf(`["snipeTargets"] = %s`, t.String())
	if tre.Match(updated) {
		updated = tre.ReplaceAll(updated, []byte(trepl))
	} else {
		// no line yet — append after the snipeWanted line we just wrote
		updated = bytes.Replace(updated, []byte(repl), []byte(repl+"\n"+trepl), 1)
	}

	if string(updated) == string(content) {
		debugf("snipe: wanted ids unchanged (%d)", len(out.IDs))
		return // nothing changed (no snipeWanted line yet, or same ids)
	}
	if err := os.WriteFile(path, updated, 0644); err != nil {
		logf("snipe: write failed: %v", err)
		return
	}
	logf("snipe: injected %d wanted ids (%d with targets)", len(out.IDs), len(out.Targets))
}

// --- live status (served on 127.0.0.1:4714/status) --------------------------
//
// The helper runs hidden with no window, so until now there was no way to see
// whether it was healthy. The website probes /status on load and shows a
// "helper online" badge with the last sync time and any recent error.
//
// Everything here is guarded by one mutex: the sync loop writes, the HTTP
// handler reads.

type helperState struct {
	mu sync.Mutex

	startedAt time.Time
	filePath  string
	apiURL    string

	lastSyncAt   time.Time
	lastSyncOK   bool
	lastCheckAt  time.Time // last time the file was polled (even if unchanged)
	lastError    string
	lastErrorAt  time.Time
	lastErrorEnd string // endpoint that failed

	syncCount int
}

var hstate = &helperState{startedAt: time.Now()}

// reportNow nudges the reporter loop to push state immediately. Buffered so a
// signal is never lost and never blocks the sync loop.
var reportNow = make(chan struct{}, 1)

func nudgeReport() {
	select {
	case reportNow <- struct{}{}:
	default: // already pending — one report covers it
	}
}

// recordSync notes a successful file sync.
func recordSync() {
	hstate.mu.Lock()
	hstate.lastSyncAt = time.Now()
	hstate.lastSyncOK = true
	hstate.syncCount++
	hstate.mu.Unlock()
	nudgeReport()
}

// recordError notes a failed POST so the website can show what broke.
func recordError(endpoint string, err error) {
	hstate.mu.Lock()
	hstate.lastSyncOK = false
	hstate.lastError = err.Error()
	hstate.lastErrorAt = time.Now()
	hstate.lastErrorEnd = endpoint
	hstate.mu.Unlock()
	nudgeReport()
}

// helperStatus is the JSON served on /status. Never includes the token.
func helperStatus() map[string]any {
	hstate.mu.Lock()
	defer hstate.mu.Unlock()

	out := map[string]any{
		"ok":             true,
		"version":        version,
		"uptime_seconds": int64(time.Since(hstate.startedAt).Seconds()),
		"file":           hstate.filePath,
		"api":            hstate.apiURL,
		"sync_count":     hstate.syncCount,
		"last_sync_ok":   hstate.lastSyncOK,
	}
	if !hstate.lastSyncAt.IsZero() {
		out["last_sync_at"] = hstate.lastSyncAt.UTC().Format(time.RFC3339)
		out["last_sync_age_seconds"] = int64(time.Since(hstate.lastSyncAt).Seconds())
	}
	if !hstate.lastCheckAt.IsZero() {
		out["last_check_age_seconds"] = int64(time.Since(hstate.lastCheckAt).Seconds())
	}
	if hstate.lastError != "" {
		out["last_error"] = hstate.lastError
		out["last_error_endpoint"] = hstate.lastErrorEnd
		out["last_error_at"] = hstate.lastErrorAt.UTC().Format(time.RFC3339)
	}
	return out
}

// reportToAPI pushes the helper's state to the MunkeHub API so the website can
// show failures instead of hiding them in helper.log (H2). Called on every
// state change and as a 60s keepalive. Failures here are logged but never
// retried aggressively — the next tick tries again.
func reportToAPI(apiURL, token string) {
	st := helperStatus()
	body, err := json.Marshal(st)
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost,
		strings.TrimRight(apiURL, "/")+"/api/v1/helper/report", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		debugf("helper report: %v", err)
		return
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		debugf("helper report: HTTP %d", res.StatusCode)
		return
	}
	debugf("helper report: ok")
}

// startReporter pushes helper state immediately on every sync/error, plus a
// 60s keepalive so the website can tell a quiet helper from a dead one.
func startReporter(apiURL, token string) {
	go func() {
		var lastPost time.Time
		// report once immediately so the website knows about us right away
		reportToAPI(apiURL, token)
		lastPost = time.Now()
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-reportNow:
				// a sync or error just happened — push it right away
				reportToAPI(apiURL, token)
				lastPost = time.Now()
			case <-ticker.C:
				if time.Since(lastPost) >= 60*time.Second {
					reportToAPI(apiURL, token)
					lastPost = time.Now()
				}
			}
		}
	}()
}

// startTokenServer serves the member's token on 127.0.0.1 so the MunkeHub
// website can pick it up automatically — no more pasting tokens into the
// browser. Loopback only: the listener binds 127.0.0.1, so nothing on the
// LAN (or the internet) can reach it. The website probes this on load.
//
// Endpoints:
//
//	GET /token  -> {"token":"…","version":"0.8.0"}  (CORS: any localhost page)
//	GET /health -> {"ok":true}
//	GET /status -> live helper state (see helperStatus)
func startTokenServer(token string) {
	mux := http.NewServeMux()
	cors := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("/token", cors(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"token": token, "version": version})
	}))
	mux.HandleFunc("/health", cors(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	mux.HandleFunc("/status", cors(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(helperStatus())
	}))

	ln, err := net.Listen("tcp", "127.0.0.1:4714")
	if err != nil {
		// Port busy = an older helper instance is already serving. Not fatal.
		logf("token server: %v (another helper instance running?)", err)
		return
	}
	logf("token server: http://127.0.0.1:4714 (website auto-login)")
	go func() {
		if err := http.Serve(ln, mux); err != nil {
			logf("token server stopped: %v", err)
		}
	}()
}

func main() {
	token := flag.String("token", "", "personal token from the MunkeHub admin (required)")
	apiURL := flag.String("api", "http://localhost:4711", "MunkeHub API base URL")
	file := flag.String("file", "", "path to MunkeHub.lua SavedVariables (default: auto-detect)")
	interval := flag.Duration("interval", 3*time.Second, "how often to check the file")
	once := flag.Bool("once", false, "sync once and exit (for testing)")
	install := flag.Bool("install", false, "start automatically with Windows (hidden, no window)")
	uninstall := flag.Bool("uninstall", false, "remove automatic startup")
	silentFlag := flag.Bool("silent", false, "run without console output (log to helper.log)")
	noUpdate := flag.Bool("noupdate", false, "skip the self-update check at startup")
	noOpen := flag.Bool("noopen", false, "do not open the website in the browser at startup")
	debugFlag := flag.Bool("debug", false, "verbose logging: every tick, every field, every POST")
	flag.Parse()

	silent = *silentFlag
	debug = *debugFlag
	if silent {
		exe, _ := os.Executable()
		logFile, _ = os.OpenFile(filepath.Join(filepath.Dir(exe), "helper.log"),
			os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		defer func() {
			if logFile != nil {
				logFile.Close()
			}
		}()
	}

	exePath, _ := os.Executable()
	if *install {
		if err := installSelf(exePath); err != nil {
			fmt.Println("install failed:", err)
			os.Exit(1)
		}
		fmt.Println("OK - MunkeHub helper now starts automatically with Windows (hidden).")
		fmt.Println("It runs in the background from now on - nothing to remember.")
		return
	}
	if *uninstall {
		if err := uninstallSelf(exePath); err != nil {
			fmt.Println("uninstall failed:", err)
			os.Exit(1)
		}
		fmt.Println("OK - automatic startup removed.")
		return
	}

	cfg := loadConfig()
	if *token == "" {
		*token = cfg.Token
	}
	tokenFromFlag, apiFromFlag := false, false
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "token":
			tokenFromFlag = true
		case "api":
			apiFromFlag = true
		}
	})
	if !apiFromFlag && cfg.API != "" {
		*apiURL = cfg.API
	}

	// Self-update FIRST — before any token prompt or file watching, so an
	// outdated helper always updates even if it can't sync yet. The update
	// endpoints are public (no token needed). Skipped with -once/-noupdate.
	if !*once && !*noUpdate {
		checkUpdate(*apiURL)
	}

	if *token == "" && silent {
		// Never block a background run waiting for input
		logf("no token configured - run munkehub-helper.exe once in a normal window first")
		return
	}
	if *token == "" {
		// First run (generic download): ask once, save for next time
		reader := bufio.NewReader(os.Stdin)
		if !apiFromFlag && cfg.API == "" {
			fmt.Printf("MunkeHub server address [%s]: ", defaultAPI)
			line, _ := reader.ReadString('\n')
			if s := strings.TrimSpace(line); s != "" {
				*apiURL = strings.TrimRight(s, "/")
			} else {
				*apiURL = defaultAPI // Enter = use the guild's public link
			}
		}
		fmt.Print("No token found. Paste your personal MunkeHub token (ask Emil): ")
		line, _ := reader.ReadString('\n')
		*token = strings.TrimSpace(line)
		if *token == "" {
			fmt.Fprintln(os.Stderr, "error: no token provided")
			os.Exit(1)
		}
		cfg.Token = *token
		if cfg.API == "" {
			cfg.API = *apiURL
		}
		cfgPath := "config.json"
		if exe, err := os.Executable(); err == nil {
			cfgPath = filepath.Join(filepath.Dir(exe), "config.json")
		}
		if b, err := json.MarshalIndent(cfg, "", "  "); err == nil {
			_ = os.WriteFile(cfgPath, b, 0600)
		}
		fmt.Println("Token saved — you won't be asked again.")
	}

	// Auto-login for the website: serve the token on localhost (loopback only).
	// Kept for same-origin/localhost use; the public site cannot reach it
	// (Chrome Private Network Access), so we also push the token via the
	// browser below.
	if *token != "" {
		startTokenServer(*token)
	}

	// Push the token to the browser: open the site with #token=… once per
	// helper start. This is the path that actually works from the public
	// guild link, where the loopback probe is blocked by the browser.
	//
	// The site is NOT the API: they are separate containers on separate
	// ports (API 4711, website 4712). Opening the API port gives
	// "404 page not found", so derive the website URL from the API URL
	// unless config.json sets an explicit "site".
	if *token != "" && !*once && !*noOpen {
		site := cfg.Site
		if site == "" {
			site = siteFromAPI(*apiURL)
		}
		if err := openSiteWithToken(site, *token); err != nil {
			logf("auto-login: %v", err)
		}
	}

	path, err := findFile(*file)
	if err != nil {
		if *once {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		// Set-and-forget: wait for WoW to write the file instead of exiting
		logf("waiting for SavedVariables… %v", err)
		for {
			time.Sleep(*interval)
			if p, ferr := findFile(*file); ferr == nil {
				path = p
				break
			}
		}
	}
	hstate.mu.Lock()
	hstate.filePath = path
	hstate.apiURL = *apiURL
	hstate.mu.Unlock()

	logf("watching: %s", path)
	logf("API:      %s", *apiURL)
	logf("version:  %s", version)
	if tokenFromFlag {
		logf("token:    from -token flag")
	} else {
		logf("token:    from config.json")
	}

	// presence: heartbeat while the WoW client process is running
	startPresence(*apiURL, *token, func() []byte {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		return b
	})

	// helper health: push state to the API so the website can show failures
	startReporter(*apiURL, *token)

	// RP chat log: tail Logs/WoWChatLog.txt and upload new lines so the
	// website's AI RP coach can see what is being said in game.
	startChatTailer(*apiURL, *token, path, func() string {
		b, err := os.ReadFile(path)
		if err != nil {
			return ""
		}
		payload, err := extractField(b, syncRe, "syncJSON")
		if err != nil {
			return ""
		}
		if m := nameRe.FindStringSubmatch(payload); m != nil {
			return m[1]
		}
		return ""
	})

	// Sniper: WoW addons cannot do HTTP, so while WoW is CLOSED we fetch the
	// wanted item ids and write them into the SavedVariables file. The addon
	// reads snipeWanted on the next launch and polls those ids live.
	go func() {
		for range time.Tick(60 * time.Second) {
			if wowRunning() {
				continue // never touch the file while the client is running
			}
			injectSnipeWanted(*apiURL, *token, path)
		}
	}()

	var lastMod time.Time
	var lastSize int64

	// postField logs what it found and how long the API took (debug mode),
	// then POSTs. Returns an error so the caller can retry next tick.
	postField := func(field, endpoint, payload string) error {
		t0 := time.Now()
		err := post(*apiURL, *token, endpoint, payload)
		took := time.Since(t0).Round(time.Millisecond)
		if err != nil {
			logf("%s: POST %s FAILED after %s: %v", field, endpoint, took, err)
			recordError(endpoint, err)
			return err
		}
		debugf("%s: POST %s ok (%d bytes, %s)", field, endpoint, len(payload), took)
		return nil
	}

	sync := func() {
		info, err := os.Stat(path)
		if err != nil {
			logf("stat error: %v", err)
			return
		}
		// keep the status snapshot fresh even when nothing changed, so the
		// website badge shows a live "last checked" age rather than a stale one
		hstate.mu.Lock()
		hstate.lastCheckAt = time.Now()
		hstate.mu.Unlock()
		if info.ModTime().Equal(lastMod) && info.Size() == lastSize {
			debugf("file unchanged (mod %s, %d bytes)", info.ModTime().Format("15:04:05"), info.Size())
			return // unchanged since last sync
		}
		logf("file changed: mod %s -> %s, %d bytes — syncing", lastMod.Format("15:04:05"),
			info.ModTime().Format("15:04:05"), info.Size())
		content, err := os.ReadFile(path)
		if err != nil {
			logf("read error: %v", err)
			return
		}
		// 1. Own stats
		if payload, err := extractField(content, syncRe, "syncJSON"); err == nil && strings.TrimSpace(payload) != "" {
			debugf("syncJSON: %d bytes", len(payload))
			if err := postField("syncJSON", "/api/v1/characters", payload); err != nil {
				return // don't update lastMod — retry next tick
			}
		} else if err != nil {
			logf("skip: %v", err)
		}

		// 2. Relayed guild members (received in-game via CHAT_MSG_ADDON)
		if relay, err := extractField(content, relayRe, "relayJSON"); err == nil && strings.TrimSpace(relay) != "" {
			if err := postField("relayJSON", "/api/v1/relay", relay); err != nil {
				return
			}
		}

		// 3. Own character detail (spec/zone/gear) — helper path only
		if detail, err := extractField(content, detailRe, "detailJSON"); err == nil && strings.TrimSpace(detail) != "" {
			if err := postField("detailJSON", "/api/v1/characters/detail", detail); err != nil {
				return
			}
		}

		// 4. Own bag contents (auction value view) — helper path only
		if bags, err := extractField(content, bagsRe, "bagsJSON"); err == nil && strings.TrimSpace(bags) != "" {
			if err := postField("bagsJSON", "/api/v1/characters/bags", bags); err != nil {
				return
			}
		}

		// 5. Own quest log (Quests tab) — helper path only
		if quest, err := extractField(content, questRe, "questJSON"); err == nil && strings.TrimSpace(quest) != "" {
			if err := postField("questJSON", "/api/v1/characters/quests", quest); err != nil {
				return
			}
		}

		// 6. Own learned recipes (Guides tab) — helper path only
		if recipes, err := extractField(content, recipesRe, "recipesJSON"); err == nil && strings.TrimSpace(recipes) != "" {
			if err := postField("recipesJSON", "/api/v1/characters/recipes", recipes); err != nil {
				return
			}
		}

		// 7. Own profession skill + Legacy talents (Craft Planner) — helper only
		if craft, err := extractField(content, craftRe, "craftJSON"); err == nil && strings.TrimSpace(craft) != "" {
			if err := postField("craftJSON", "/api/v1/characters/craft", craft); err != nil {
				return
			}
		}

		// 8. Full auction house scan (Gold tab) — helper only
		if scan, err := extractField(content, ahScanRe, "ahScanJSON"); err == nil && strings.TrimSpace(scan) != "" {
			if err := postField("ahScanJSON", "/api/v1/ah/scan", scan); err != nil {
				return
			}
		}

		// 9. Sniper live prices (Gold tab) — helper only
		if sn, err := extractField(content, snipeRe, "snipeJSON"); err == nil && strings.TrimSpace(sn) != "" {
			if err := postField("snipeJSON", "/api/v1/ah/sniper/seen", sn); err != nil {
				return
			}
		}

		// 10. PvP own stats (honor/HK/rank/BG/zone heatmap) — helper only
		if pvp, err := extractField(content, pvpRe, "pvpJSON"); err == nil && strings.TrimSpace(pvp) != "" {
			if err := postField("pvpJSON", "/api/v1/pvp/stats", pvp); err != nil {
				return
			}
		}

		// 11. PvP kill feed (witnessed kills/deaths) — helper only
		if pk, err := extractField(content, pvpKillsRe, "pvpKillsJSON"); err == nil && strings.TrimSpace(pk) != "" {
			if err := postField("pvpKillsJSON", "/api/v1/pvp/kills", pk); err != nil {
				return
			}
		}

		// 12. PvP battleground results — helper only
		if pbg, err := extractField(content, pvpBGRe, "pvpBGJSON"); err == nil && strings.TrimSpace(pbg) != "" {
			if err := postField("pvpBGJSON", "/api/v1/pvp/battlegrounds", pbg); err != nil {
				return
			}
		}
		lastMod, lastSize = info.ModTime(), info.Size()
		recordSync()
		logf("synced at %s", time.Now().Format("15:04:05"))
	}

	sync()
	if *once {
		return
	}
	for range time.Tick(*interval) {
		sync()
	}
}
