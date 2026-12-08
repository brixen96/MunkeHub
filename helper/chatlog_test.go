package main

import (
	"path/filepath"
	"testing"
)

func TestParseChatLine(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantNil bool
		channel string
		speaker string
		body    string
	}{
		{
			name:    "say",
			raw:     `12/8 21:14:33.123  [SAY] Elowen-Stormrage: You dare speak to me of honour?`,
			channel: "say", speaker: "Elowen-Stormrage", body: "You dare speak to me of honour?",
		},
		{
			name:    "yell",
			raw:     `12/8 21:14:33.123  [YELL] Thrakmar: FOR THE HORDE!`,
			channel: "yell", speaker: "Thrakmar", body: "FOR THE HORDE!",
		},
		{
			name:    "emote has no colon",
			raw:     `12/8 21:14:33.123  [EMOTE] Elowen-Stormrage draws her blade slowly.`,
			channel: "emote", speaker: "Elowen-Stormrage", body: "draws her blade slowly.",
		},
		{
			name:    "whisper from",
			raw:     `12/8 21:14:33.123  [WHISPER] From Elowen-Stormrage: meet me behind the inn`,
			channel: "whisper", speaker: "Elowen-Stormrage", body: "meet me behind the inn",
		},
		{
			name:    "whisper to",
			raw:     `12/8 21:14:33.123  [WHISPER] To Elowen-Stormrage: I will be there`,
			channel: "whisper", speaker: "Elowen-Stormrage", body: "I will be there",
		},
		{
			name:    "guild",
			raw:     `12/8 21:14:33.123  [GUILD] Thrakmar: raid at eight`,
			channel: "guild", speaker: "Thrakmar", body: "raid at eight",
		},
		{
			name:    "party",
			raw:     `12/8 21:14:33.123  [PARTY] Elowen-Stormrage: pull it`,
			channel: "party", speaker: "Elowen-Stormrage", body: "pull it",
		},
		{
			name:    "raid",
			raw:     `12/8 21:14:33.123  [RAID] Thrakmar: incoming`,
			channel: "raid", speaker: "Thrakmar", body: "incoming",
		},
		{
			name:    "officer chat is excluded",
			raw:     `12/8 21:14:33.123  [OFFICER] Thrakmar: promote him`,
			wantNil: true,
		},
		{
			name:    "trade is excluded",
			raw:     `12/8 21:14:33.123  [TRADE] Thrakmar: WTS sword`,
			wantNil: true,
		},
		{
			name:    "general is excluded",
			raw:     `12/8 21:14:33.123  [1. General] Thrakmar: anyone selling bags`,
			wantNil: true,
		},
		{
			name:    "system line is excluded",
			raw:     `12/8 21:14:33.123  Elowen-Stormrage has come online.`,
			wantNil: true,
		},
		{
			name:    "empty body is excluded",
			raw:     `12/8 21:14:33.123  [SAY] Thrakmar: `,
			wantNil: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseChatLine(tc.raw)
			if tc.wantNil {
				if got != nil {
					t.Fatalf("expected nil, got %+v", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("expected a line, got nil")
			}
			if got.Channel != tc.channel {
				t.Errorf("channel = %q, want %q", got.Channel, tc.channel)
			}
			if got.Speaker != tc.speaker {
				t.Errorf("speaker = %q, want %q", got.Speaker, tc.speaker)
			}
			if got.Body != tc.body {
				t.Errorf("body = %q, want %q", got.Body, tc.body)
			}
		})
	}
}

func TestChatLogPath(t *testing.T) {
	in := filepath.FromSlash(`C:/Program Files (x86)/World of Warcraft/_forever_/WTF/Account/12345#1/SavedVariables/MunkeHub.lua`)
	want := filepath.FromSlash(`C:/Program Files (x86)/World of Warcraft/_forever_/Logs/WoWChatLog.txt`)
	if got := chatLogPath(in); got != want {
		t.Errorf("chatLogPath() = %q, want %q", got, want)
	}
}
