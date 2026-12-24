package cli

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"tap/src/world"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestChatIsBounded(t *testing.T) {
	var m model
	for i := 0; i < chatMax+5; i++ {
		m.addChat(world.Chat{Scope: "ROOM", From: "a", Text: fmt.Sprint(i)})
	}
	if len(m.chat.messages) != chatMax {
		t.Fatalf("history has %d messages, want %d", len(m.chat.messages), chatMax)
	}
	if m.chat.messages[0].Text != "5" {
		t.Fatalf("oldest kept = %q, want 5", m.chat.messages[0].Text)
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

func typeKeys(m model, ks ...tea.KeyMsg) model {
	for _, k := range ks {
		next, _ := m.handleKeys(k)
		m = next.(model)
	}
	return m
}

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

var (
	keyEnter = tea.KeyMsg{Type: tea.KeyEnter}
	keyEsc   = tea.KeyMsg{Type: tea.KeyEsc}
	keyBack  = tea.KeyMsg{Type: tea.KeyBackspace}
	keySpace = tea.KeyMsg{Type: tea.KeySpace}
)

func TestChatKeysAreTypedNotPlayed(t *testing.T) {
	m := typeKeys(model{}, keyEnter)
	if m.focus != focusChat || len(m.chat.input) != 0 {
		t.Fatalf("Enter must open the chat with an empty input, got focus %v input %q", m.focus, string(m.chat.input))
	}
	m = typeKeys(m, runes("q"), runes("e"), keySpace, runes("h"), runes("i"))
	if string(m.chat.input) != "qe hi" {
		t.Fatalf("input = %q, want %q", string(m.chat.input), "qe hi")
	}
	if m.world.pending != nil {
		t.Fatal("typing q/e must not queue a turn")
	}
	m = typeKeys(m, keyBack)
	if string(m.chat.input) != "qe h" {
		t.Fatalf("after backspace input = %q", string(m.chat.input))
	}
}

func TestChatEscCancels(t *testing.T) {
	m := typeKeys(model{}, keyEnter, runes("abc"), keyEsc)
	if m.focus != focusWorld || len(m.chat.input) != 0 {
		t.Fatalf("Esc must cancel: focus %v input %q", m.focus, string(m.chat.input))
	}
}

func TestChatEnterSubmitsAndStaysInChat(t *testing.T) {
	link := &fakeLink{}
	m := model{link: link}

	m = typeKeys(m, keyEnter, runes("hi"), keyEnter)
	if m.focus != focusChat {
		t.Fatalf("Enter must keep the chat focus, got %v", m.focus)
	}
	if len(m.chat.input) != 0 {
		t.Fatalf("input must be empty after sending, got %q", string(m.chat.input))
	}
	if len(link.sent) != 1 {
		t.Fatalf("sent %d requests, want 1", len(link.sent))
	}

	// A second message works without reopening the chat.
	m = typeKeys(m, runes("yo"), keyEnter)
	if len(link.sent) != 2 {
		t.Fatalf("sent %d requests, want 2", len(link.sent))
	}

	// Only Esc gives the keys back to the game.
	m = typeKeys(m, keyEsc)
	if m.focus != focusWorld {
		t.Fatalf("Esc must leave the chat, got focus %v", m.focus)
	}
}

func TestChatInputIsBounded(t *testing.T) {
	m := typeKeys(model{}, keyEnter, runes(strings.Repeat("x", chatInputMax+50)))
	if len(m.chat.input) != chatInputMax {
		t.Fatalf("input has %d runes, want %d", len(m.chat.input), chatInputMax)
	}
}

func TestChatEnterSendsCommand(t *testing.T) {
	link := &fakeLink{}
	m := model{link: link}
	m = typeKeys(m, keyEnter, runes("hello all"), keyEnter)

	want := []world.Request{{Name: "CHAT", Args: []string{"GLOBAL", "hello all"}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
	if m.focus != focusChat || len(m.chat.input) != 0 {
		t.Fatalf("after sending: focus %v, input %q", m.focus, string(m.chat.input))
	}
}

func TestChatEmptyMessageSendsNothing(t *testing.T) {
	link := &fakeLink{}
	m := model{link: link}
	typeKeys(m, keyEnter, keySpace, keyEnter)
	if len(link.sent) != 0 {
		t.Fatalf("an empty message must send nothing, sent %v", link.sent)
	}
}

func TestChatInputDropsControlChars(t *testing.T) {
	m := typeKeys(model{}, keyEnter, runes("a\nQUIT\tb"))
	if string(m.chat.input) != "aQUITb" {
		t.Fatalf("input = %q, control characters must be dropped", string(m.chat.input))
	}
}

var (
	keyTab      = tea.KeyMsg{Type: tea.KeyTab}
	keyShiftTab = tea.KeyMsg{Type: tea.KeyShiftTab}
)

func TestChatTabCyclesChannels(t *testing.T) {
	m := typeKeys(model{}, keyEnter)
	if m.chatScope() != "GLOBAL" {
		t.Fatalf("default channel = %s, want GLOBAL", m.chatScope())
	}
	want := []string{"ROOM", "GROUP", "GLOBAL"}
	for _, w := range want {
		m = typeKeys(m, keyTab)
		if m.chatScope() != w {
			t.Fatalf("after Tab channel = %s, want %s", m.chatScope(), w)
		}
	}
	m = typeKeys(m, keyShiftTab) // back from GLOBAL wraps to GROUP
	if m.chatScope() != "GROUP" {
		t.Fatalf("after Shift+Tab channel = %s, want GROUP", m.chatScope())
	}
}

func TestChatSendsToTheActiveChannel(t *testing.T) {
	link := &fakeLink{}
	m := model{link: link}
	typeKeys(m, keyEnter, keyTab, runes("hi"), keyEnter)

	want := []world.Request{{Name: "CHAT", Args: []string{"ROOM", "hi"}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestTabDoesNothingOutsideChat(t *testing.T) {
	m := typeKeys(model{}, keyTab)
	if m.chat.channel != 0 {
		t.Fatalf("Tab in the game must not change the channel, got %d", m.chat.channel)
	}
}
