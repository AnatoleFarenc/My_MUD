package protocol

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		want    Message // expected message (nil when an error is expected)
		wantErr bool
	}{
		// --- OK ---
		{"ok alone", "OK", OKMsg{}, false},
		{"ok with text", "OK hello proto=1", OKMsg{Data: "hello proto=1"}, false},
		{"ok with json", `OK {"room":"hall"}`, OKMsg{Data: `{"room":"hall"}`}, false},

		// --- ERR ---
		{"err code only", "ERR 418", ErrMsg{Code: 418}, false},
		{"err with text", "ERR 404 room not found", ErrMsg{Code: 404, Text: "room not found"}, false},
		{"err leading zeros", "ERR 007 x", ErrMsg{Code: 7, Text: "x"}, false},

		// --- EVT ---
		{"evt room chat keeps spaces", "EVT ROOM CHAT alice salut tout le monde",
			EvtMsg{Type: EventRoom, Name: "CHAT", Args: "alice salut tout le monde"}, false},
		{"evt room presence", "EVT ROOM PRESENCE ENTER alice",
			EvtMsg{Type: EventRoom, Name: "PRESENCE", Args: "ENTER alice"}, false},
		{"evt global chat", "EVT GLOBAL CHAT bob hi",
			EvtMsg{Type: EventGlobal, Name: "CHAT", Args: "bob hi"}, false},
		{"evt group invite", "EVT GROUP INVITE leader",
			EvtMsg{Type: EventGroup, Name: "INVITE", Args: "leader"}, false},
		{"evt group leave", "EVT GROUP LEAVE carol",
			EvtMsg{Type: EventGroup, Name: "LEAVE", Args: "carol"}, false},
		{"evt stats has no name", "EVT STATS players=3",
			EvtMsg{Type: EventStats, Args: "players=3"}, false},

		// --- invalid header ---
		{"empty line", "", nil, true},
		{"unknown header", "HELLO world", nil, true},
		{"header glued to text", "OKAY", nil, true},
		{"lowercase header", "ok", nil, true},

		// --- invalid ERR ---
		{"err without code", "ERR", nil, true},
		{"err code not a number", "ERR abc", nil, true},
		{"err code too long", "ERR 4181", nil, true},
		{"err code with letters", "ERR 418abc", nil, true},
		{"err double space", "ERR  418", nil, true},

		// --- invalid EVT ---
		{"evt alone", "EVT", nil, true},
		{"evt trailing space", "EVT ", nil, true},
		{"evt only spaces", "EVT   ", nil, true},
		{"evt unknown type", "EVT FOO bar", nil, true},
		{"evt lowercase type", "EVT room CHAT a b", nil, true},
		{"evt type without name", "EVT ROOM", nil, true},
		{"evt unknown name", "EVT ROOM FOO x", nil, true},
		{"evt name of another type", "EVT GLOBAL INVITE x", nil, true},
		{"evt stats without data", "EVT STATS", nil, true},
		{"evt stats trailing space", "EVT STATS ", nil, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.line)

			if (err != nil) != tc.wantErr {
				t.Fatalf("Parse(%q) error = %v, wantErr %v", tc.line, err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("Parse(%q) = %#v, want %#v", tc.line, got, tc.want)
			}
		})
	}
}
