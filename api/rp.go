package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// --- Roleplay: profiles, journals, scenes, lore ----------------------------
//
// RPPVP server — this is the guild's in-character hub. Four content types:
//
//	rp_profiles — one RP profile per character (bio, appearance, RP rules)
//	rp_journals — in-character journal/story entries, newest first
//	rp_scenes   — logged RP scenes (title, participants, when, full log)
//	rp_lore     — collaborative lore wiki entries (places, factions, history)
//
// Same trust model as the Guild Board: reads are public (friends-only site),
// writes need a member token (or admin). Author names come from the request
// body — there is no login, the website offers a roster picker.

type rpProfile struct {
	Character  string `json:"character"`
	Author     string `json:"author"`
	Summary    string `json:"summary"`
	Backstory  string `json:"backstory"`
	Appearance string `json:"appearance"`
	Personality string `json:"personality"`
	RPRules    string `json:"rp_rules"`
	TokenID    int64  `json:"token_id"` // owning member (0 = unclaimed)
	UpdatedAt  string `json:"updated_at"`
}

type rpJournal struct {
	ID        int64  `json:"id"`
	Character string `json:"character"`
	Author    string `json:"author"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	TokenID   int64  `json:"token_id"` // owning member (0 = unclaimed)
	CreatedAt string `json:"created_at"`
}

type rpScene struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Participants string `json:"participants"`
	WhenText     string `json:"when_text"`
	Location     string `json:"location"`
	Body         string `json:"body"`
	Author       string `json:"author"`
	TokenID      int64  `json:"token_id"` // owning member (0 = unclaimed)
	CreatedAt    string `json:"created_at"`
}

type rpLore struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Category  string `json:"category"`
	Body      string `json:"body"`
	Author    string `json:"author"`
	TokenID   int64  `json:"token_id"` // owning member (0 = unclaimed)
	UpdatedAt string `json:"updated_at"`
}

// rpData serves all four collections in one call — the Roleplay tab loads
// everything up front (guild-sized data, no pagination needed).
func rpData(c *gin.Context, db *sql.DB) {
	profiles := []rpProfile{}
	rows, err := db.Query(`
		SELECT character, author, summary, backstory, appearance, personality, rp_rules, token_id, updated_at
		FROM rp_profiles ORDER BY character`)
	if err == nil {
		for rows.Next() {
			var p rpProfile
			if rows.Scan(&p.Character, &p.Author, &p.Summary, &p.Backstory,
				&p.Appearance, &p.Personality, &p.RPRules, &p.TokenID, &p.UpdatedAt) == nil {
				profiles = append(profiles, p)
			}
		}
		rows.Close()
	}

	journals := []rpJournal{}
	jrows, err := db.Query(`
		SELECT id, character, author, title, body, token_id, created_at
		FROM rp_journals ORDER BY id DESC LIMIT 500`)
	if err == nil {
		for jrows.Next() {
			var j rpJournal
			if jrows.Scan(&j.ID, &j.Character, &j.Author, &j.Title, &j.Body, &j.TokenID, &j.CreatedAt) == nil {
				journals = append(journals, j)
			}
		}
		jrows.Close()
	}

	scenes := []rpScene{}
	srows, err := db.Query(`
		SELECT id, title, participants, when_text, location, body, author, token_id, created_at
		FROM rp_scenes ORDER BY id DESC LIMIT 200`)
	if err == nil {
		for srows.Next() {
			var s rpScene
			if srows.Scan(&s.ID, &s.Title, &s.Participants, &s.WhenText,
				&s.Location, &s.Body, &s.Author, &s.TokenID, &s.CreatedAt) == nil {
				scenes = append(scenes, s)
			}
		}
		srows.Close()
	}

	lore := []rpLore{}
	lrows, err := db.Query(`
		SELECT id, title, category, body, author, token_id, updated_at
		FROM rp_lore ORDER BY category, title`)
	if err == nil {
		for lrows.Next() {
			var l rpLore
			if lrows.Scan(&l.ID, &l.Title, &l.Category, &l.Body, &l.Author, &l.TokenID, &l.UpdatedAt) == nil {
				lore = append(lore, l)
			}
		}
		lrows.Close()
	}

	c.JSON(http.StatusOK, gin.H{
		"profiles": profiles,
		"journals": journals,
		"scenes":   scenes,
		"lore":     lore,
	})
}

// rpUpsertProfile creates or replaces the RP profile for one character.
// The character name is the key — editing your own profile just overwrites.
//
// OWNERSHIP: the first member to save a profile claims it (token_id).
// Later saves from other members are rejected with 403. Admin writes
// (tokenID 0, no member token) bypass the check. Unclaimed rows (0) can
// be claimed by anyone — covers profiles written before this rule existed.
func rpUpsertProfile(c *gin.Context, db *sql.DB) {
	var in rpProfile
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.Character = strings.TrimSpace(in.Character)
	if in.Character == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "character required"})
		return
	}
	myID := c.GetInt64("tokenID") // 0 = admin header (requireMemberOrAdmin)
	var owner int64
	err := db.QueryRow(`SELECT token_id FROM rp_profiles WHERE character = ?`, in.Character).Scan(&owner)
	if err == nil && owner != 0 && myID != 0 && owner != myID {
		c.JSON(http.StatusForbidden, gin.H{"error": "this profile belongs to another member"})
		return
	}
	// Claim on first save: unclaimed rows take the writer's token.
	claim := owner
	if claim == 0 {
		claim = myID
	}
	_, err = db.Exec(`
		INSERT INTO rp_profiles (character, author, summary, backstory, appearance, personality, rp_rules, token_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(character) DO UPDATE SET
			author = excluded.author, summary = excluded.summary,
			backstory = excluded.backstory, appearance = excluded.appearance,
			personality = excluded.personality, rp_rules = excluded.rp_rules,
			token_id = CASE WHEN rp_profiles.token_id = 0 THEN excluded.token_id ELSE rp_profiles.token_id END,
			updated_at = datetime('now')`,
		in.Character, in.Author, in.Summary, in.Backstory,
		in.Appearance, in.Personality, in.RPRules, claim)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// rpMe serves GET /rp/me — "who am I on this site". With the member's
// token: their synced characters (token_id link) + the RP profiles they
// own. The website uses it to pre-select their name and lock the profile
// form to their own characters.
func rpMe(c *gin.Context, db *sql.DB) {
	myID := c.GetInt64("tokenID")
	if myID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "member token required"})
		return
	}
	type myChar struct {
		Name     string `json:"name"`
		LastName string `json:"last_name"`
		Realm    string `json:"realm"`
		Class    string `json:"class"`
		Level    int    `json:"level"`
	}
	chars := []myChar{}
	rows, err := db.Query(`
		SELECT name, last_name, realm, class, level FROM characters
		WHERE token_id = ? ORDER BY level DESC, name`, myID)
	if err == nil {
		for rows.Next() {
			var ch myChar
			if rows.Scan(&ch.Name, &ch.LastName, &ch.Realm, &ch.Class, &ch.Level) == nil {
				chars = append(chars, ch)
			}
		}
		rows.Close()
	}
	profiles := []string{}
	prows, err := db.Query(`SELECT character FROM rp_profiles WHERE token_id = ? ORDER BY character`, myID)
	if err == nil {
		for prows.Next() {
			var name string
			if prows.Scan(&name) == nil {
				profiles = append(profiles, name)
			}
		}
		prows.Close()
	}
	// The character this member plays on the site ("who am I"). Empty until
	// they pick one; the website falls back to their highest-level character.
	var active string
	_ = db.QueryRow(`SELECT active_character FROM tokens WHERE id = ?`, myID).Scan(&active)
	c.JSON(http.StatusOK, gin.H{
		"token_id":         myID,
		"characters":       chars,
		"profiles":         profiles,
		"active_character": active,
	})
}

// rpSetActive handles POST /rp/active {character} — remember which character
// this member plays on the site. Personalisation (quest helper, bags, coach,
// roster highlight) all key off this one choice.
//
// The character must belong to the member's token, so nobody can claim
// someone else's character as their identity.
func rpSetActive(c *gin.Context, db *sql.DB) {
	myID := c.GetInt64("tokenID")
	if myID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "member token required"})
		return
	}
	var in struct {
		Character string `json:"character"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.Character = strings.TrimSpace(in.Character)
	if in.Character == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "character required"})
		return
	}
	// Ownership check: the character must be synced under this token.
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM characters WHERE name = ? AND token_id = ?`,
		in.Character, myID).Scan(&n); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if n == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "that character is not yours — sync it in game first (/reload)"})
		return
	}
	if _, err := db.Exec(`UPDATE tokens SET active_character = ? WHERE id = ?`, in.Character, myID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "active_character": in.Character})
}

// rpCreateJournal posts one in-character journal entry.
func rpCreateJournal(c *gin.Context, db *sql.DB) {
	var in rpJournal
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || strings.TrimSpace(in.Body) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and body required"})
		return
	}
	res, err := db.Exec(`
		INSERT INTO rp_journals (character, author, title, body, token_id) VALUES (?, ?, ?, ?, ?)`,
		in.Character, in.Author, in.Title, in.Body, c.GetInt64("tokenID"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"ok": true, "id": id})
}

// rpCreateScene logs one RP scene (a played-out encounter, transcribed).
func rpCreateScene(c *gin.Context, db *sql.DB) {
	var in rpScene
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || strings.TrimSpace(in.Body) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and body required"})
		return
	}
	res, err := db.Exec(`
		INSERT INTO rp_scenes (title, participants, when_text, location, body, author, token_id)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		in.Title, in.Participants, in.WhenText, in.Location, in.Body, in.Author, c.GetInt64("tokenID"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"ok": true, "id": id})
}

// rpUpsertLore creates or replaces a lore entry by title — the wiki's
// "same title = edit existing" rule keeps collaboration simple without ids.
func rpUpsertLore(c *gin.Context, db *sql.DB) {
	var in rpLore
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || strings.TrimSpace(in.Body) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and body required"})
		return
	}
	// Lore is a wiki: anyone may edit an entry, but the member who created
	// it keeps ownership (token_id is never overwritten on edit) so only
	// they — or an admin — can delete it.
	_, err := db.Exec(`
		INSERT INTO rp_lore (title, category, body, author, token_id)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(title) DO UPDATE SET
			category = excluded.category, body = excluded.body,
			author = excluded.author, updated_at = datetime('now')`,
		in.Title, in.Category, in.Body, in.Author, c.GetInt64("tokenID"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// --- AI suggestions ---------------------------------------------------------
//
// POST /rp/suggest — one uncached LLM call per button press. The Roleplay
// page puts a ✎ AI button next to every writing field; the model drafts a
// suggestion the writer can insert or discard. Advisory only — nothing is
// saved until the user posts.
//
// Model: DeepSeek V4 Flash (cheap, fast, good at RP prose). Override with
// MUNKEHUB_RP_MODEL if it ever gets retired.

const (
	// DeepSeek v4-flash is a reasoning model: hidden reasoning tokens count
	// against max_tokens, so 700 was too small (truncated replies). 1500
	// covers reasoning + a long field suggestion.
	rpSuggestMaxTokens = 1500
	rpSuggestDefaultModel = "deepseek/deepseek-v4-flash-0731"
)

// rpFieldSpec describes what each suggestable field is and how to write it.
type rpFieldSpec struct {
	Label string // shown in the prompt so the model knows which box it fills
	What  string // writing instruction
}

var rpFields = map[string]rpFieldSpec{
	"summary":      {"one-line character summary", "one sentence, under 160 characters, hooks the reader (who they are + what they want)"},
	"backstory":    {"character backstory", "3-5 short paragraphs, past → inciting incident → why they are here now. Concrete details, no name-dropping of real players"},
	"appearance":   {"character appearance", "2-3 sentences: build, face, scars, gear style, one memorable tell"},
	"personality":  {"character personality", "2-3 sentences: temper, habits, how they treat strangers, one contradiction that makes them interesting"},
	"rp_rules":     {"RP rules / how others should play with this character", "2-4 sentences, OOC tone: consent expectations, limits, how to approach them in RP"},
	"journal_title": {"journal entry title", "under 100 characters, evocative, in-character flavour (not a summary)"},
	"journal_body":  {"in-character journal entry", "2-4 short paragraphs, first person, sensory detail, ends on an open feeling or question"},
	"scene_title":   {"RP scene title", "under 100 characters, names the place or the tension of the encounter"},
	"scene_body":    {"RP scene transcript", "3-6 short paragraphs: setting line, dialogue with action beats, a turn, and how it ends. Dialogue in quotes"},
	"lore_title":    {"lore entry title", "under 100 characters, a proper noun or place name that reads like a wiki headword"},
	"lore_body":     {"lore wiki entry", "3-5 short paragraphs, encyclopaedic third person, present tense, concrete history and why it matters to the guild"},
}

// rpSuggest handles POST /rp/suggest {field, context?, text?}.
// context = character/title/what exists so far; text = current draft (the
// model continues or rewrites it). Returns {suggestion}.
func rpSuggest(c *gin.Context, db *sql.DB) {
	var in struct {
		Field   string `json:"field" binding:"required"`
		Context string `json:"context"`
		Text    string `json:"text"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	spec, ok := rpFields[in.Field]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unknown field"})
		return
	}
	apiKey := adviceKey()
	if apiKey == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI not configured (OPENROUTER_API_KEY missing)"})
		return
	}
	model := os.Getenv("MUNKEHUB_RP_MODEL")
	if model == "" {
		model = rpSuggestDefaultModel
	}

	system := fmt.Sprintf(`You write for the Roleplay page of MunkeHub, a private guild site for "Munkeklubben" on WoW: Forever (Horde, EU RPPVP server).
Write as a skilled roleplayer: vivid, concrete, respectful of the RPPVP server culture. Never mention being an AI, never mention MunkeHub or the website.
Your task: write the %s — %s.
Answer ONLY with this JSON shape, no markdown:
{"suggestion":"the text itself"}`, spec.Label, spec.What)

	var user strings.Builder
	if strings.TrimSpace(in.Context) != "" {
		fmt.Fprintf(&user, "Context:\n%s\n\n", strings.TrimSpace(in.Context))
	}
	if strings.TrimSpace(in.Text) != "" {
		fmt.Fprintf(&user, "Current draft (improve or continue it):\n%s", strings.TrimSpace(in.Text))
	} else {
		user.WriteString("No draft yet — write it from scratch.")
	}

	raw, err := callLLMModel(model, apiKey, system, user.String(), rpSuggestMaxTokens, 0.8)
	if err != nil {
		log.Printf("rp: suggest %s: %v", in.Field, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI request failed: " + err.Error()})
		return
	}
	var out struct {
		Suggestion string `json:"suggestion"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || strings.TrimSpace(out.Suggestion) == "" {
		// DeepSeek sometimes double-encodes (JSON string wrapping the object)
		// or answers with a bare string. Unwrap once, then retry the object;
		// only fall back to using the raw text if it isn't JSON at all.
		var s string
		if json.Unmarshal(raw, &s) == nil {
			if err2 := json.Unmarshal([]byte(s), &out); err2 != nil || strings.TrimSpace(out.Suggestion) == "" {
				out.Suggestion = s // plain text answer — use it directly
			}
		} else {
			c.JSON(http.StatusBadGateway, gin.H{"error": "AI returned an unexpected shape"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"suggestion": strings.TrimSpace(out.Suggestion)})
}

// rpProfileDraft handles POST /rp/profiles/draft {character} — one LLM call
// that writes a COMPLETE profile (all five fields) from the character's real
// game data. Aimed at members new to roleplay: they get a ready-made draft
// to preview, tweak and save instead of a blank page.
func rpProfileDraft(c *gin.Context, db *sql.DB) {
	var in struct {
		Character string `json:"character" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.Character = strings.TrimSpace(in.Character)
	apiKey := adviceKey()
	if apiKey == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI not configured (OPENROUTER_API_KEY missing)"})
		return
	}
	model := os.Getenv("MUNKEHUB_RP_MODEL")
	if model == "" {
		model = rpSuggestDefaultModel
	}

	// Pull the character's real game facts — the draft must fit the roster.
	var race, class, zone, spec, profs string
	var level int
	err := db.QueryRow(`
		SELECT race, class, level, zone, spec, professions FROM characters
		WHERE name = ? ORDER BY level DESC LIMIT 1`, in.Character).
		Scan(&race, &class, &level, &zone, &spec, &profs)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "character not in the roster — sync it in-game first (/reload)"})
		return
	}

	system := `You write for the Roleplay page of MunkeHub, a private guild site for "Munkeklubben" on WoW: Forever (Horde, EU RPPVP server).
The members are NEW to roleplay and need a strong starting point — write a complete, ready-to-use character profile from the game facts you get.
Ground everything in the given race/class/level/zone/professions. Keep it vanilla-WoW flavoured (no expansions lore the fresh server hasn't seen). Never mention being an AI or the website.
Answer ONLY with this JSON shape, no markdown:
{"summary":"one sentence under 160 chars","backstory":"3-5 short paragraphs","appearance":"2-3 sentences","personality":"2-3 sentences","rp_rules":"2-4 sentences, OOC, how others should RP with this character"}`
	user := fmt.Sprintf(`Character: %s
Race: %s
Class: %s
Level: %d
Zone: %s
Spec: %s
Professions: %s`,
		in.Character, race, class, level, zone, spec, profs)

	// 3000 tokens: DeepSeek v4-flash is a REASONING model — its hidden
	// reasoning counts against max_tokens (probe: 345 reasoning + 623 content
	// on a typical draft). At 1400-2000 a long reasoning pass truncated the
	// JSON mid-string and callLLMModel rejected it. 3000 leaves headroom;
	// a draft costs ~$0.0003.
	raw, err := callLLMModel(model, apiKey, system, user, 3000, 0.8)
	if err != nil {
		log.Printf("rp: profile draft %s: %v", in.Character, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI request failed: " + err.Error()})
		return
	}
	var draft rpProfile
	if err := json.Unmarshal(raw, &draft); err != nil {
		// DeepSeek sometimes double-encodes: a JSON *string* containing the
		// object. Unwrap once and retry.
		var wrapped string
		if json.Unmarshal(raw, &wrapped) == nil {
			err = json.Unmarshal([]byte(wrapped), &draft)
		}
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "AI returned invalid JSON"})
			return
		}
	}
	if strings.TrimSpace(draft.Summary) == "" && strings.TrimSpace(draft.Backstory) == "" {
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI returned an empty draft"})
		return
	}
	draft.Character = in.Character
	c.JSON(http.StatusOK, gin.H{"draft": draft})
}

// rpDelete removes one entry. kind: profiles | journals | scenes | lore.
// Profiles are keyed by character name (passed as the id).
//
// OWNERSHIP: every kind is author-locked. Only the member who created the
// entry (token_id) may delete it; admin (tokenID 0) bypasses. Unclaimed
// rows (token_id 0, written before this rule) stay deletable by anyone.
func rpDelete(c *gin.Context, db *sql.DB) {
	kind := c.Param("kind")
	id := c.Param("id")
	myID := c.GetInt64("tokenID") // 0 = admin header (requireMemberOrAdmin)

	// denyIfNotOwner returns true when the request was already rejected.
	denyIfNotOwner := func(owner int64) bool {
		if owner != 0 && myID != 0 && owner != myID {
			c.JSON(http.StatusForbidden, gin.H{"error": "this entry belongs to another member"})
			return true
		}
		return false
	}

	var (
		q   string
		err error
	)
	switch kind {
	case "profiles":
		var owner int64
		if e := db.QueryRow(`SELECT token_id FROM rp_profiles WHERE character = ?`, id).Scan(&owner); e == nil {
			if denyIfNotOwner(owner) {
				return
			}
		}
		q = `DELETE FROM rp_profiles WHERE character = ?`
		_, err = db.Exec(q, id)
	case "journals", "scenes", "lore":
		table := map[string]string{
			"journals": "rp_journals",
			"scenes":   "rp_scenes",
			"lore":     "rp_lore",
		}[kind]
		var n int64
		n, err = strconv.ParseInt(id, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad id"})
			return
		}
		var owner int64
		if e := db.QueryRow(`SELECT token_id FROM `+table+` WHERE id = ?`, n).Scan(&owner); e == nil {
			if denyIfNotOwner(owner) {
				return
			}
		}
		q = `DELETE FROM ` + table + ` WHERE id = ?`
		_, err = db.Exec(q, n)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad kind"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}