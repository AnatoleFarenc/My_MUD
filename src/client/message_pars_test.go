package client

import (
	"io"
	"net"
	"testing"

	"tap/src/protocol"
)

func startFakeServer(t *testing.T, script func(conn net.Conn)) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		script(conn)
	}()

	return ln.Addr().String()
}

type step struct {
	want    protocol.Message
	wantErr bool
}

func TestIntegrationClientParser(t *testing.T) {
	tests := []struct {
		name   string
		writes []string
		steps  []step
	}{
		{
			name: "normal sequence keep order",
			writes: []string{
				"OK hello proto=1\n",
				"EVT ROOM PRESENCE ENTER alice\n",
				"ERR 404 not found\n",
			},
			steps: []step{
				{want: protocol.OKMsg{Data: "hello proto=1"}},
				{want: protocol.EvtMsg{Type: protocol.EventRoom, Name: "PRESENCE", Args: "ENTER alice"}},
				{want: protocol.ErrMsg{Code: 404, Text: "not found"}},
			},
		},
		{
			name: "invalid line in the middle does not stop the stream",
			writes: []string{
				"OK a\n",
				"GARBAGE\n",
				"OK b\n",
			},
			steps: []step{
				{want: protocol.OKMsg{Data: "a"}},
				{wantErr: true},
				{want: protocol.OKMsg{Data: "b"}},
			},
		},
		{
			name:   "several lines in a single write are split",
			writes: []string{"OK a\nEVT STATS players=3\n"},
			steps: []step{
				{want: protocol.OKMsg{Data: "a"}},
				{want: protocol.EvtMsg{Type: protocol.EventStats, Args: "players=3"}},
			},
		},
		{
			name:   "one line split across two writes is reassembled",
			writes: []string{"OK he", "llo\n"},
			steps: []step{
				{want: protocol.OKMsg{Data: "hello"}},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			addr := startFakeServer(t, func(conn net.Conn) {
				for _, w := range tc.writes {
					io.WriteString(conn, w)
				}
			})

			c, err := Dial(addr)
			if err != nil {
				t.Fatalf("Dial: %v", err)
			}
			defer c.Close()

			for i, s := range tc.steps {
				line, _ := next(t, c)
				got, err := protocol.Parse(line)

				if (err != nil) != s.wantErr {
					t.Fatalf("step %d: Parse(%q) error = %v, wantErr %v", i, line, err, s.wantErr)
				}
				if got != s.want {
					t.Errorf("step %d: Parse(%q) = %#v, want %#v", i, line, got, s.want)
				}
			}
		})
	}
}
