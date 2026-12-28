package server_test

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"tap/src/server"
)

type testConn struct {
	net.Conn
	r *bufio.Reader
	t *testing.T
}

func startTestServer(t *testing.T) (addr string, outBuf, errBuf *bytes.Buffer, cleanup func()) {
	t.Helper()
	outBuf, errBuf = &bytes.Buffer{}, &bytes.Buffer{}
	srv := server.NewServer(server.NewTestWorld(), server.NewLogger(outBuf, errBuf))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	return ln.Addr().String(), outBuf, errBuf, func() {
		_ = srv.Close()
		if err := <-done; err != nil {
			t.Errorf("Serve returned error: %v", err)
		}
	}
}

func dialTestClient(t *testing.T, addr string) *testConn {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	tc := &testConn{Conn: conn, r: bufio.NewReader(conn), t: t}
	t.Cleanup(func() { _ = conn.Close() })
	return tc
}

func (c *testConn) readLine() string {
	c.t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	line, err := c.r.ReadString('\n')
	if err != nil {
		c.t.Fatalf("readLine: %v", err)
	}
	return line
}

func (c *testConn) send(s string) {
	c.t.Helper()
	if _, err := io.WriteString(c.Conn, s); err != nil {
		c.t.Fatalf("send %q: %v", s, err)
	}
}

func TestConnectDuplicateQuitAndPresence(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	alice := dialTestClient(t, addr)
	if got := alice.readLine(); got != "OK hello proto=1\n" {
		t.Fatalf("greeting = %q", got)
	}
	// Command before CONNECT must fail cleanly.
	alice.send("LOOK\n")
	if got := alice.readLine(); got != "ERR 400 NOT_AUTHENTICATED\n" {
		t.Fatalf("before auth = %q", got)
	}
	alice.send("CONNECT alice\n")
	if got := alice.readLine(); got != "OK connected\n" {
		t.Fatalf("connect alice = %q", got)
	}
	if got := alice.readLine(); got != "EVT STATS players=1\n" {
		t.Fatalf("stats 1 = %q", got)
	}

	// Second client tries same name -> ERR 201 NAME_IN_USE, then connects as bob.
	bob := dialTestClient(t, addr)
	_ = bob.readLine() // greeting
	bob.send("CONNECT alice\n")
	if got := bob.readLine(); got != "ERR 201 NAME_IN_USE\n" {
		t.Fatalf("duplicate name = %q", got)
	}
	bob.send("CONNECT bob\n")
	if got := bob.readLine(); got != "OK connected\n" {
		t.Fatalf("connect bob = %q", got)
	}
	if got := bob.readLine(); got != "EVT STATS players=2\n" {
		t.Fatalf("bob stats 2 = %q", got)
	}
	if got := alice.readLine(); got != "EVT ROOM PRESENCE ENTER bob\n" {
		t.Fatalf("alice enter evt = %q", got)
	}
	if got := alice.readLine(); got != "EVT STATS players=2\n" {
		t.Fatalf("alice stats 2 = %q", got)
	}

	// Graceful QUIT sends OK bye to bob and LEAVE + STATS to alice.
	bob.send("QUIT\n")
	if got := bob.readLine(); got != "OK bye\n" {
		t.Fatalf("quit reply = %q", got)
	}
	if got := alice.readLine(); got != "EVT ROOM PRESENCE LEAVE bob\n" {
		t.Fatalf("alice leave evt = %q", got)
	}
	if got := alice.readLine(); got != "EVT STATS players=1\n" {
		t.Fatalf("alice stats 1 = %q", got)
	}
}

func TestFragmentedCoalescedAndOversizedLines(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	c := dialTestClient(t, addr)
	_ = c.readLine() // greeting

	// Fragmented CONNECT split across two TCP writes.
	c.send("CON")
	time.Sleep(15 * time.Millisecond)
	c.send("NECT Élodie\n")
	if got := c.readLine(); got != "OK connected\n" {
		t.Fatalf("fragmented connect = %q", got)
	}
	if got := c.readLine(); got != "EVT STATS players=1\n" {
		t.Fatalf("stats = %q", got)
	}

	// Oversized line (> MaxLineBytes) returns ERR 400 LINE_TOO_LONG without disconnecting.
	c.send("CHAT GLOBAL " + strings.Repeat("x", server.MaxLineBytes+50) + "\n")
	if got := c.readLine(); got != "ERR 400 LINE_TOO_LONG\n" {
		t.Fatalf("oversized reply = %q", got)
	}

	// Two commands coalesced in a single TCP write.
	c.send("CONNECT again\nQUIT\n")
	if got := c.readLine(); got != "ERR 400 ALREADY_AUTHENTICATED\n" {
		t.Fatalf("coalesced 1 = %q", got)
	}
	if got := c.readLine(); got != "OK bye\n" {
		t.Fatalf("coalesced 2 = %q", got)
	}
}

func TestAbruptDisconnectBroadcastAndReuseUsername(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	alice := dialTestClient(t, addr)
	_ = alice.readLine()
	alice.send("CONNECT alice\n")
	_ = alice.readLine() // OK connected
	_ = alice.readLine() // EVT STATS

	bob := dialTestClient(t, addr)
	_ = bob.readLine()
	bob.send("CONNECT bob\n")
	_ = bob.readLine()   // OK connected
	_ = bob.readLine()   // EVT STATS
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	// Abruptly kill bob's TCP connection without QUIT.
	_ = bob.Close()

	if got := alice.readLine(); got != "EVT ROOM PRESENCE LEAVE bob\n" {
		t.Fatalf("alice abrupt leave = %q", got)
	}
	if got := alice.readLine(); got != "EVT STATS players=1\n" {
		t.Fatalf("alice stats after abrupt leave = %q", got)
	}

	// Username "bob" must now be freed and reusable immediately.
	bob2 := dialTestClient(t, addr)
	_ = bob2.readLine()
	bob2.send("CONNECT bob\n")
	if got := bob2.readLine(); got != "OK connected\n" {
		t.Fatalf("reconnect bob = %q", got)
	}
}
