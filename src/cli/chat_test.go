package cli

import (
	"testing"
	"fmt"
	"strings"

	"tap/src/world"

	"github.com/charmbracelet/lipgloss"
)

func TestChatIsBounded(t *testing.T) {
	var m model
	for i := 0; i < chatMax+5; i++ {
		m.addChat(world.Chat{Scope: "ROOM", From: "a", Text: fmt.Sprint(i)})
	}
	if len(m.chat) != chatMax {
		t.Fatalf("history has %d messages, want %d", len(m.chat), chatMax)
	}
	if m.chat[0].Text != "5" {
		t.Fatalf("oldest kept = %q, want 5", m.chat[0].Text)
	}
}

func TestChatViewPadsAndKeepsNewest(t *testing.T) {
	var m model
	m.addChat(world.Chat{Scope: "ROOM", From: "a", Text: "one"})
	m.addChat(world.Chat{Scope: "GLOBAL", From: "b", Text: "two"})

	got := strings.Split(m.chatView(3, 40), "\n")
	if len(got) != 3 {
		t.Fatalf("got %d rows, want 3", len(got))
	}
	if got[0] != "" || got[1] != "[room] a: one" || got[2] != "[global] b: two" {
		t.Fatalf("wrong layout: %q", got)
	}
}

func TestChatViewWrapsLongMessages(t *testing.T) {
	var m model
	m.addChat(world.Chat{Scope: "ROOM", From: "a", Text: strings.Repeat("word ", 20)})

	rows := strings.Split(m.chatView(10, 20), "\n")
	used := 0
	for _, r := range rows {
		if lipgloss.Width(r) > 20 {
			t.Fatalf("row %q is wider than 20", r)
		}
		if r != "" {
			used++
		}
	}
	if used < 2 {
		t.Fatalf("a long message should take several rows, got %d", used)
	}
}