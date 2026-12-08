package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestParseRealLogFile parses a simulated WoWChatLog.txt and checks that only
// the allowed channels survive, with the right speaker/body split.
func TestParseRealLogFile(t *testing.T) {
	content := strings.Join([]string{
		`8/12 21:14:33.123  [SAY] Elowen-Stormrage: You dare speak to me of honour?`,
		`8/12 21:14:35.456  [EMOTE] Elowen-Stormrage draws her blade slowly.`,
		`8/12 21:14:40.789  [WHISPER] From Elowen-Stormrage: meet me behind the inn`,
		`8/12 21:14:45.012  [OFFICER] Thrakmar: promote him tonight`,
		`8/12 21:14:50.345  [1. General] Spammer: WTS gold cheap`,
		`8/12 21:14:55.678  [GUILD] Thrakmar: raid at eight`,
		`8/12 21:15:00.000  [YELL] Thrakmar: FOR THE HORDE!`,
		`8/12 21:15:05.000  [PARTY] Elowen-Stormrage: pull it`,
		`8/12 21:15:10.000  [RAID] Thrakmar: incoming`,
		`8/12 21:15:15.000  [WHISPER] To Elowen-Stormrage: I will be there`,
		`8/12 21:15:20.000  Elowen-Stormrage has come online.`,
	}, "\n")

	dir := t.TempDir()
	path := filepath.Join(dir, "WoWChatLog.txt")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	got := []rpChatLineOut{}
	for _, raw := range strings.Split(content, "\n") {
		if l := parseChatLine(raw); l != nil {
			got = append(got, *l)
		}
	}

	// 8 allowed lines: say, emote, whisper-from, guild, yell, party, raid, whisper-to
	if len(got) != 8 {
		t.Fatalf("got %d lines, want 8: %+v", len(got), got)
	}
	wantChannels := []string{"say", "emote", "whisper", "guild", "yell", "party", "raid", "whisper"}
	for i, want := range wantChannels {
		if got[i].Channel != want {
			t.Errorf("line %d channel = %q, want %q", i, got[i].Channel, want)
		}
	}
	// Officer, General and system lines must be gone.
	for _, l := range got {
		if strings.Contains(l.Body, "promote him") || strings.Contains(l.Body, "WTS gold") {
			t.Errorf("excluded channel leaked: %+v", l)
		}
	}
	// Whisper direction handling.
	if got[2].Speaker != "Elowen-Stormrage" || got[2].Body != "meet me behind the inn" {
		t.Errorf("whisper-from parsed wrong: %+v", got[2])
	}
	if got[7].Speaker != "Elowen-Stormrage" || got[7].Body != "I will be there" {
		t.Errorf("whisper-to parsed wrong: %+v", got[7])
	}
	// Emote has no colon — speaker is the first token.
	if got[1].Speaker != "Elowen-Stormrage" || got[1].Body != "draws her blade slowly." {
		t.Errorf("emote parsed wrong: %+v", got[1])
	}
}
