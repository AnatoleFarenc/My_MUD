package server_test

import (
	"encoding/json"
	"strings"
	"testing"

	"tap/src/server"
)

func TestParseLineValid(t *testing.T) {
	tests := []struct {
		raw      string
		wantName string
		wantArgs string
	}{
		{"LOOK\n", "LOOK", ""},
		{"look\r\n", "LOOK", ""},
		{"Connect alice\n", "CONNECT", "alice"},
		{"TAKE White Chrysanthemums\n", "TAKE", "White Chrysanthemums"},
		{"CHAT GLOBAL Salut à tous 👋\n", "CHAT", "GLOBAL Salut à tous 👋"},
		{"GROUP INVITE bob\n", "GROUP", "INVITE bob"},
		{"TALK   Presence of the Lake  \n", "TALK", "Presence of the Lake"},
	}

	for _, tc := range tests {
		cmd, perr := server.ParseLine(tc.raw)
		if perr != nil {
			t.Fatalf("ParseLine(%q) unexpected err: %v", tc.raw, perr)
		}
		if cmd.Name != tc.wantName || cmd.Args != tc.wantArgs {
			t.Fatalf("ParseLine(%q) = (%q, %q), want (%q, %q)",
				tc.raw, cmd.Name, cmd.Args, tc.wantName, tc.wantArgs)
		}
	}
}

func TestParseLineErrors(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want *server.ProtoError
	}{
		{"empty", "\n", server.ErrInvalidCommand},
		{"leading space", " LOOK\n", server.ErrInvalidCommand},
		{"digits in command", "L00K\n", server.ErrInvalidCommand},
		{"invalid utf8", "CHAT GLOBAL \xff\xfe\n", server.ErrInvalidUTF8},
		{"ansi escape", "CHAT GLOBAL \x1b[31mred\n", server.ErrControlChar},
		{"nul byte", "CONNECT ali\x00ce\n", server.ErrControlChar},
		{"embedded cr", "CONNECT ali\rce\n", server.ErrControlChar},
		{"too long", "CHAT GLOBAL " + strings.Repeat("a", server.MaxLineBytes) + "\n", server.ErrLineTooLong},
	}

	for _, tc := range tests {
		_, perr := server.ParseLine(tc.raw)
		if perr != tc.want {
			t.Fatalf("%s: got %v, want %v", tc.name, perr, tc.want)
		}
	}
}

func TestValidateUsername(t *testing.T) {
	valid := []string{"alice", "Élodie_42", "玩家"}
	for _, u := range valid {
		if !server.ValidateUsername(u) {
			t.Fatalf("ValidateUsername(%q) = false, want true", u)
		}
	}
	invalid := []string{"", "SERVER", "server", "alice bob", "alice\tbob", "ali\x1bce", strings.Repeat("a", server.MaxUsernameRunes+1), "\xff"}
	for _, u := range invalid {
		if server.ValidateUsername(u) {
			t.Fatalf("ValidateUsername(%q) = true, want false", u)
		}
	}
}

func TestFormatHelpers(t *testing.T) {
	if got := server.FormatOK(""); got != "OK\n" {
		t.Fatalf("FormatOK empty = %q", got)
	}
	if got := server.FormatOK("connected"); got != "OK connected\n" {
		t.Fatalf("FormatOK = %q", got)
	}
	if got := server.ErrNameInUse.Line(); got != "ERR 201 NAME_IN_USE\n" {
		t.Fatalf("ErrNameInUse.Line = %q", got)
	}
	if got := server.FormatEvt("ROOM", "PRESENCE", "ENTER", "alice"); got != "EVT ROOM PRESENCE ENTER alice\n" {
		t.Fatalf("FormatEvt room = %q", got)
	}
	if got := server.FormatEvt("STATS", "players=3"); got != "EVT STATS players=3\n" {
		t.Fatalf("FormatEvt stats = %q", got)
	}

	look := server.LookData{Room: server.RoomInfo{ID: "loc.lobby", Name: "Lobby"}}
	look.Normalize()
	line, err := server.FormatOKJSON(look)
	if err != nil {
		t.Fatalf("FormatOKJSON err: %v", err)
	}
	if !strings.HasPrefix(line, "OK ") || !strings.HasSuffix(line, "\n") {
		t.Fatalf("unexpected LookData line: %q", line)
	}
	if strings.Contains(line, "null") {
		t.Fatalf("LookData JSON should not contain null: %q", line)
	}
	var decoded server.LookData
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(line, "OK "), "\n")), &decoded); err != nil {
		t.Fatalf("LookData invalid JSON: %v", err)
	}
}
