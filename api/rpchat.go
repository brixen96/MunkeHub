package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// --- RP chat log + AI coach -------------------------------------------------
//
// The addon turns on WoW's chat logging at login; the helper tails
// Logs/WoWChatLog.txt and POSTs new lines here. The Roleplay page's AI coach
// reads the member's own recent lines as context so it can suggest what to
// say next in an ongoing scene.
//
// PRIVACY: lines are stored per token_id, pruned after 30 minutes, and only
// ever returned to the member who uploaded them. Nothing here is public —
// unlike profiles/journals/scenes/lore, chat is never served without a token.

const (
	rpChatTTLMinutes  = 30  // lines older than this are deleted on every upload
	rpChatMaxLines    = 300 // hard cap per member (ring buffer)
	rpChatPromptLines = 60  // how many lines the coach actually sees
	rpCoachMaxTokens  = 1200
)

type rpChatLine struct {
	Channel string `json:"channel"`
	Speaker string `json:"speaker"`
	Body    string `json:"body"`
}

// rpChatLogPost handles POST /rp/chatlog — the helper uploads new lines.
// Body: {character, lines:[{channel,speaker,body}]}
func rpChatLogPost(c *gin.Context, db *sql.DB) {
	myID := c.GetInt64("tokenID")
	var in struct {
		Character string       `json:"character"`
		Lines     []rpChatLine `json:"lines"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.Character = strings.TrimSpace(in.Character)
	if in.Character == "" || len(in.Lines) == 0 {
		c.JSON(http.StatusOK, gin.H{"ok": true, "stored": 0})
		return
	}

	stored := 0
	for _, l := range in.Lines {
		body := strings.TrimSpace(l.Body)
		if body == "" {
			continue
		}
		if len(body) > 500 {
			body = body[:500]
		}
		_, err := db.Exec(`
			INSERT INTO rp_chatlog (character, channel, speaker, body, token_id)
			VALUES (?, ?, ?, ?, ?)`,
			in.Character, strings.TrimSpace(l.Channel), strings.TrimSpace(l.Speaker), body, myID)
		if err == nil {
			stored++
		}
	}

	// Prune: drop expired lines, then keep only the newest N for this member.
	db.Exec(`DELETE FROM rp_chatlog WHERE at < datetime('now', ?)`,
		fmt.Sprintf("-%d minutes", rpChatTTLMinutes))
	db.Exec(`DELETE FROM rp_chatlog WHERE token_id = ? AND id NOT IN (
		SELECT id FROM rp_chatlog WHERE token_id = ? ORDER BY id DESC LIMIT ?)`,
		myID, myID, rpChatMaxLines)

	c.JSON(http.StatusOK, gin.H{"ok": true, "stored": stored})
}

// rpChatLogGet handles GET /rp/chatlog?character=X — the member's own recent
// lines, oldest first. Used by the coach panel to show what it can see.
func rpChatLogGet(c *gin.Context, db *sql.DB) {
	myID := c.GetInt64("tokenID")
	character := strings.TrimSpace(c.Query("character"))

	q := `SELECT channel, speaker, body, at FROM rp_chatlog WHERE token_id = ?`
	args := []any{myID}
	if character != "" {
		q += ` AND character = ?`
		args = append(args, character)
	}
	q += ` ORDER BY id DESC LIMIT 200`

	rows, err := db.Query(q, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type line struct {
		Channel string `json:"channel"`
		Speaker string `json:"speaker"`
		Body    string `json:"body"`
		At      string `json:"at"`
	}
	out := []line{}
	for rows.Next() {
		var l line
		if rows.Scan(&l.Channel, &l.Speaker, &l.Body, &l.At) == nil {
			out = append(out, l)
		}
	}
	// reverse to chronological order
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	c.JSON(http.StatusOK, gin.H{"lines": out})
}

// rpCoach handles POST /rp/coach {character, question} — the AI RP coach.
// It reads the member's character profile + their own recent in-game chat and
// answers with suggested lines to say next.
func rpCoach(c *gin.Context, db *sql.DB) {
	myID := c.GetInt64("tokenID")
	var in struct {
		Character string `json:"character"`
		Question  string `json:"question"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.Question = strings.TrimSpace(in.Question)
	if in.Question == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "question required"})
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

	// 1. The member's character profile (may not exist yet).
	var summary, backstory, appearance, personality, rpRules string
	if in.Character != "" {
		_ = db.QueryRow(`
			SELECT summary, backstory, appearance, personality, rp_rules
			FROM rp_profiles WHERE character = ?`, in.Character).
			Scan(&summary, &backstory, &appearance, &personality, &rpRules)
	}

	// 2. The member's own recent chat lines (newest N, chronological).
	chat := []string{}
	if in.Character != "" {
		rows, err := db.Query(`
			SELECT channel, speaker, body FROM rp_chatlog
			WHERE token_id = ? AND character = ?
			ORDER BY id DESC LIMIT ?`, myID, in.Character, rpChatPromptLines)
		if err == nil {
			for rows.Next() {
				var ch, sp, bd string
				if rows.Scan(&ch, &sp, &bd) == nil {
					chat = append(chat, fmt.Sprintf("[%s] %s: %s", ch, sp, bd))
				}
			}
			rows.Close()
		}
		for i, j := 0, len(chat)-1; i < j; i, j = i+1, j-1 {
			chat[i], chat[j] = chat[j], chat[i]
		}
	}

	system := `You are the MunkeHub RP Coach for "Munkeklubben", a private guild on WoW: Forever (Horde, EU RPPVP — a roleplay server).
You help guild members who are new to roleplay decide what to say next in an ongoing scene.
You may be given the member's character profile and the recent in-game chat (say, yell, party, raid, guild, officer, whisper, emote).
Rules:
- Stay in the fiction. Never mention being an AI, the website, MunkeHub, or that you are giving advice inside the suggestions.
- Match the tone of the scene: tense if it is tense, warm if it is warm. Respect the other characters.
- Give 2-3 short lines the player can paste into /say or /emote. Each under 200 characters. Write them in first person as the member's character.
- If the chat is empty or unrelated, still answer from the profile and the question.
- Add one short OOC tip (1-2 sentences) about RP etiquette for this moment.
Answer ONLY with this JSON shape, no markdown:
{"reply":"1-2 sentences answering their question","suggestions":["line 1","line 2","line 3"],"tip":"OOC advice"}`

	var user strings.Builder
	if in.Character != "" {
		fmt.Fprintf(&user, "My character: %s\n", in.Character)
	}
	if strings.TrimSpace(summary) != "" {
		fmt.Fprintf(&user, "Summary: %s\n", summary)
	}
	if strings.TrimSpace(backstory) != "" {
		fmt.Fprintf(&user, "Backstory: %s\n", truncate(backstory, 900))
	}
	if strings.TrimSpace(appearance) != "" {
		fmt.Fprintf(&user, "Appearance: %s\n", truncate(appearance, 400))
	}
	if strings.TrimSpace(personality) != "" {
		fmt.Fprintf(&user, "Personality: %s\n", truncate(personality, 400))
	}
	if strings.TrimSpace(rpRules) != "" {
		fmt.Fprintf(&user, "My RP rules: %s\n", truncate(rpRules, 400))
	}
	if len(chat) > 0 {
		user.WriteString("\nRecent in-game chat (oldest first):\n")
		user.WriteString(strings.Join(chat, "\n"))
		user.WriteString("\n")
	} else {
		user.WriteString("\n(No recent in-game chat available.)\n")
	}
	fmt.Fprintf(&user, "\nMy question: %s", in.Question)

	raw, err := callLLMModel(model, apiKey, system, user.String(), rpCoachMaxTokens, 0.8)
	if err != nil {
		log.Printf("rp: coach %s: %v", in.Character, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI request failed: " + err.Error()})
		return
	}

	var out struct {
		Reply       string   `json:"reply"`
		Suggestions []string `json:"suggestions"`
		Tip         string   `json:"tip"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || (out.Reply == "" && len(out.Suggestions) == 0) {
		// DeepSeek sometimes double-encodes (JSON string wrapping the object).
		var s string
		if json.Unmarshal(raw, &s) == nil {
			if err2 := json.Unmarshal([]byte(s), &out); err2 != nil || (out.Reply == "" && len(out.Suggestions) == 0) {
				out.Reply = s // plain text answer — use it directly
			}
		} else {
			c.JSON(http.StatusBadGateway, gin.H{"error": "AI returned an unexpected shape"})
			return
		}
	}

	// Trim empties so the UI never renders blank bullets.
	sugg := []string{}
	for _, s := range out.Suggestions {
		if t := strings.TrimSpace(s); t != "" {
			sugg = append(sugg, t)
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"reply":       strings.TrimSpace(out.Reply),
		"suggestions": sugg,
		"tip":         strings.TrimSpace(out.Tip),
		"chat_lines":  len(chat),
	})
}
