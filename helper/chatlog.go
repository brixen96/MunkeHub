package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// --- RP chat log tailer -----------------------------------------------------
//
// WoW writes Logs/WoWChatLog.txt live (line by line) while chat logging is on.
// The addon turns logging on at login; this tailer reads only the NEW bytes
// since the last tick and POSTs them to /api/v1/rp/chatlog.
//
// The API stores them privately per member token and prunes after 30 minutes.
// Nothing is uploaded while WoW is closed.

// chatLineRe parses one WoWChatLog.txt line. Modern WoW writes:
//
//	8/12 21:14:33.123  [SAY] Name-Realm: the text
//	8/12 21:14:33.123  [WHISPER] From Name-Realm: the text
//	8/12 21:14:33.123  [EMOTE] Name-Realm the text
//
// The timestamp is M/D (or D/M) + time with milliseconds. Some builds use a
// two-digit year or a different separator, so the prefix is matched loosely
// and only the bracketed channel tag is trusted.
var chatLineRe = regexp.MustCompile(`^\d+[/.-]\d+[/.-]?\d*\s+[\d:.,]+\s+\[([^\]]+)\]\s+(.*)$`)

// whisperFromRe / whisperToRe split the two whisper directions.
var (
	whisperFromRe = regexp.MustCompile(`^From\s+([^:]+):\s*(.*)$`)
	whisperToRe   = regexp.MustCompile(`^To\s+([^:]+):\s*(.*)$`)
	speakerRe     = regexp.MustCompile(`^([^:]+):\s*(.*)$`)
)

// chatChannels is the allow-list. Whispers are included (Emil's call) but
// officer chat is not — officer business stays officer-only.
var chatChannels = map[string]bool{
	"SAY":     true,
	"YELL":    true,
	"EMOTE":   true,
	"PARTY":   true,
	"RAID":    true,
	"GUILD":   true,
	"WHISPER": true,
}

// chatLogPath derives Logs/WoWChatLog.txt from the SavedVariables path:
//
//	...\_forever_\WTF\Account\ACCOUNT\SavedVariables\MunkeHub.lua
//	...\_forever_\Logs\WoWChatLog.txt
func chatLogPath(savedVarsPath string) string {
	// walk up from .../SavedVariables/MunkeHub.lua to the install root
	dir := filepath.Dir(savedVarsPath) // .../SavedVariables
	dir = filepath.Dir(dir)            // .../ACCOUNT
	dir = filepath.Dir(dir)            // .../Account
	dir = filepath.Dir(dir)            // .../WTF
	dir = filepath.Dir(dir)            // .../_forever_
	return filepath.Join(dir, "Logs", "WoWChatLog.txt")
}

// parseChatLine turns one raw log line into a payload line, or nil to skip.
func parseChatLine(raw string) *rpChatLineOut {
	m := chatLineRe.FindStringSubmatch(raw)
	if m == nil {
		return nil
	}
	// Normalise the channel tag: "SAY", "say", "1. General", "WHISPER"…
	channel := strings.ToUpper(strings.TrimSpace(m[1]))
	if i := strings.LastIndex(channel, " "); i >= 0 {
		channel = strings.TrimSpace(channel[i+1:]) // "1. GENERAL" -> "GENERAL"
	}
	if !chatChannels[channel] {
		return nil
	}
	rest := strings.TrimSpace(m[2])
	if rest == "" {
		return nil
	}

	speaker, body := "", rest
	switch channel {
	case "WHISPER":
		if w := whisperFromRe.FindStringSubmatch(rest); w != nil {
			speaker, body = strings.TrimSpace(w[1]), w[2]
		} else if w := whisperToRe.FindStringSubmatch(rest); w != nil {
			speaker, body = strings.TrimSpace(w[1]), w[2]
		}
	case "EMOTE":
		// "[EMOTE] Name-Realm waves." — no colon
		if i := strings.Index(rest, " "); i > 0 {
			speaker, body = rest[:i], rest[i+1:]
		}
	default:
		if s := speakerRe.FindStringSubmatch(rest); s != nil {
			speaker, body = strings.TrimSpace(s[1]), s[2]
		}
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return nil
	}
	return &rpChatLineOut{Channel: strings.ToLower(channel), Speaker: speaker, Body: body}
}

type rpChatLineOut struct {
	Channel string `json:"channel"`
	Speaker string `json:"speaker"`
	Body    string `json:"body"`
}

// startChatTailer polls the chat log and uploads new lines. It keeps a byte
// offset so only appended text is read. If the file shrinks (WoW restarted
// logging), the offset resets to 0.
//
// NOTE: WoW may buffer the chat log and flush it on /reload or logout rather
// than writing every line live. The tailer handles both cases — it just reads
// whatever has appeared since the last tick. -debug logs the file size so you
// can see whether it grows while playing.
func startChatTailer(apiURL, token, savedVarsPath string, getCharacter func() string) {
	logPath := chatLogPath(savedVarsPath)
	var offset int64
	var lastSize int64
	var warnedMissing bool
	var initialised bool

	go func() {
		for range time.Tick(5 * time.Second) {
			// NOTE: no wowRunning() gate here. WoW may buffer the chat log and
			// flush it on /reload or logout — i.e. exactly when the client is
			// closing. Reading is always safe (only injectSnipeWanted writes),
			// so we read whenever the file has grown.
			info, err := os.Stat(logPath)
			if err != nil {
				if !warnedMissing {
					warnedMissing = true
					logf("chatlog: %s not found yet — is chat logging on? (/mh chatlog in game)", logPath)
				}
				continue // logging not on yet
			}
			warnedMissing = false
			size := info.Size()
			// First sight of the file: start at the end. The log is appended
			// across sessions, so re-reading it would re-upload old lines.
			if !initialised {
				initialised = true
				offset, lastSize = size, size
				logf("chatlog: tailing %s from byte %d", logPath, size)
				continue
			}
			debugf("chatlog: file %d bytes (offset %d)", size, offset)
			if size < offset {
				offset = 0 // file was truncated / recreated
			}
			if size == lastSize && size == offset {
				continue // nothing new
			}
			lastSize = size
			if size <= offset {
				continue
			}

			f, err := os.Open(logPath)
			if err != nil {
				continue
			}
			if _, err := f.Seek(offset, io.SeekStart); err != nil {
				f.Close()
				continue
			}
			// cap a single read so a huge backlog can't blow memory
			chunk, err := io.ReadAll(io.LimitReader(f, 256<<10))
			f.Close()
			if err != nil || len(chunk) == 0 {
				continue
			}
			offset += int64(len(chunk))

			// Only complete lines — keep a trailing partial for next tick.
			if i := bytes.LastIndexByte(chunk, '\n'); i >= 0 {
				offset -= int64(len(chunk) - i - 1)
				chunk = chunk[:i]
			} else {
				continue // no newline yet, wait
			}

			lines := []rpChatLineOut{}
			for _, raw := range strings.Split(string(chunk), "\n") {
				if l := parseChatLine(strings.TrimRight(raw, "\r")); l != nil {
					lines = append(lines, *l)
				}
			}
			if len(lines) == 0 {
				continue
			}
			character := getCharacter()
			if character == "" {
				continue // no sync yet — can't attribute the lines
			}
			if err := postChatLines(apiURL, token, character, lines); err != nil {
				logf("chatlog: upload failed: %v", err)
				offset -= int64(len(chunk)) // retry this chunk next tick
				continue
			}
			debugf("chatlog: uploaded %d lines", len(lines))
		}
	}()
}

func postChatLines(apiURL, token, character string, lines []rpChatLineOut) error {
	body, _ := json.Marshal(map[string]any{"character": character, "lines": lines})
	req, err := http.NewRequest(http.MethodPost,
		strings.TrimRight(apiURL, "/")+"/api/v1/rp/chatlog", bytes.NewReader(body))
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
	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("API %d: %s", res.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}
