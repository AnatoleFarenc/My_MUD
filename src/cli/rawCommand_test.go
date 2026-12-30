package cli

import (
	"reflect"
	"testing"

	"tap/src/world"
)

func TestRawRequest(t *testing.T) {
	cases := []struct {
		in   string
		want world.Request
		ok   bool
	}{
		{"/who", world.Request{Name: "WHO"}, true},
		{"/  look ", world.Request{Name: "LOOK"}, true},
		{"/chat ROOM hello  there", world.Request{Name: "CHAT", Args: []string{"ROOM hello  there"}}, true},
		{"/", world.Request{}, false},
		{"hello", world.Request{}, false},
		{"//oops", world.Request{}, false},
	}
	for _, c := range cases {
		got, ok := rawRequest(c.in)
		if ok != c.ok || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %+v,%v want %+v,%v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestChatEnterSendsRawCommand(t *testing.T) {
	link := &fakeLink{}
	m := menuModelT(link)
	m.focus = focusChat
	typeKeys(m, runes("/who"), keyEnter)

	want := []world.Request{{Name: "WHO"}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestRawQuitArmsTheDeadline(t *testing.T) {
	m := menuModelT(&fakeLink{})
	m.focus = focusChat
	got := typeKeys(m, runes("/quit"), keyEnter)
	if got.quitDeadline.IsZero() {
		t.Fatal("a raw QUIT must arm the leave deadline")
	}
}

func TestChannelLabelShowsRaw(t *testing.T) {
	m := menuModelT(&fakeLink{})
	m.chat.input = []rune("/who")
	if got := m.channelLabel(); got != "RAW" {
		t.Fatalf("label = %q", got)
	}
	m.chat.input = []rune("hello")
	if got := m.channelLabel(); got != m.chatScope() {
		t.Fatalf("label = %q", got)
	}
}
