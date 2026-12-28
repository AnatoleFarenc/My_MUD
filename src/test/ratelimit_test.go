package server_test

import (
	"bytes"
	"net"
	"strings"
	"testing"
	"time"

	"tap/src/server"
)

func startLimitedServer(t *testing.T, lim server.RateLimits) (addr string, outBuf, errBuf *bytes.Buffer, cleanup func()) {
	t.Helper()
	outBuf, errBuf = &bytes.Buffer{}, &bytes.Buffer{}
	srv := server.NewServer(server.NewTestWorld(), server.NewLogger(outBuf, errBuf))
	srv.SetRateLimits(lim)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	return ln.Addr().String(), outBuf, errBuf, func() {
		_ = srv.Close()
		<-done
	}
}

func TestCommandFloodReturns429LogsAbuseAndAllowsQuit(t *testing.T) {
	addr, _, errBuf, cleanup := startLimitedServer(t, server.RateLimits{
		ConnPerSec: 50, ConnBurst: 50,
		CmdPerSec: 1, CmdBurst: 5,
		WalkPerSec: 10, WalkBurst: 10,
	})

	alice := connectClient(t, addr, "alice") // uses 1 token (CONNECT)
	got429 := false
	for i := 0; i < 10; i++ {
		alice.send("WHO\n")
		if got := alice.readLine(); got == "ERR 429 RATE_LIMITED\n" {
			got429 = true
		}
	}
	if !got429 {
		t.Fatalf("expected ERR 429 RATE_LIMITED during command flood")
	}

	// QUIT must still succeed immediately even while rate-limited.
	alice.send("QUIT\n")
	if got := alice.readLine(); got != "OK bye\n" {
		t.Fatalf("QUIT while rate-limited = %q, want OK bye", got)
	}

	cleanup()
	if !strings.Contains(errBuf.String(), `"kind":"command_flood"`) {
		t.Fatalf("expected command_flood WARN log in stderr, got:\n%s", errBuf.String())
	}
}

// TestWalkFloodDropsSilentlyAndProtectsObserver reproduces Anatole's S6 scenario:
// a flooder spamming 500 raw WALK lines gets 0 ERR replies and never disconnects an observer.
func TestWalkFloodDropsSilentlyAndProtectsObserver(t *testing.T) {
	addr, _, errBuf, cleanup := startLimitedServer(t, server.DefaultRateLimits())

	flooder := connectClient(t, addr, "flooder")
	observer := connectClient(t, addr, "observer")
	_ = flooder.readLine() // ENTER observer
	_ = flooder.readLine() // STATS 2

	// Flood 500 WALK lines in one burst.
	var batch strings.Builder
	for i := 0; i < 500; i++ {
		batch.WriteString("WALK 2.50 2.50\n")
	}
	flooder.send(batch.String())

	// Flooder sends WHO right after: must receive OK players=2 directly (proving 0 ERR 429 on WALK).
	flooder.send("WHO\n")
	if got := flooder.readLine(); got != "OK players=2\n" {
		t.Fatalf("flooder reply after WALK flood = %q, want OK players=2 (no ERR on WALK)", got)
	}

	// Observer must stay connected and receive far fewer than 64 POS lines (capped by WalkBurst=12).
	observer.send("WHO\n")
	posCount := 0
	gotWho := false
	for i := 0; i < 30; i++ {
		line := observer.readLine()
		if strings.HasPrefix(line, "EVT ROOM POS flooder ") {
			posCount++
			continue
		}
		if line == "OK players=2\n" {
			gotWho = true
			break
		}
	}
	if !gotWho {
		t.Fatalf("observer failed to answer WHO (posCount=%d)", posCount)
	}
	if posCount == 0 || posCount > 20 {
		t.Fatalf("expected observer to receive capped POS count (1..20), got %d", posCount)
	}

	_ = flooder.Close()
	cleanup()
	if !strings.Contains(errBuf.String(), `"kind":"walk_flood"`) {
		t.Fatalf("expected walk_flood WARN log in stderr, got:\n%s", errBuf.String())
	}
}

func TestRapidConnectionsPerIPRejectedAndLogged(t *testing.T) {
	addr, _, errBuf, cleanup := startLimitedServer(t, server.RateLimits{
		ConnPerSec: 1, ConnBurst: 3,
		CmdPerSec: 20, CmdBurst: 20,
		WalkPerSec: 10, WalkBurst: 10,
	})

	rejected := false
	for i := 0; i < 6; i++ {
		c := dialTestClient(t, addr)
		_ = c.SetReadDeadline(time.Now().Add(time.Second))
		line, err := c.r.ReadString('\n')
		if err == nil && line == "ERR 429 RATE_LIMITED\n" {
			rejected = true
		}
		_ = c.Close()
	}
	if !rejected {
		t.Fatalf("expected rapid connections from same IP to receive ERR 429 RATE_LIMITED")
	}

	cleanup()
	if !strings.Contains(errBuf.String(), `"kind":"rapid_connections"`) {
		t.Fatalf("expected rapid_connections WARN log in stderr, got:\n%s", errBuf.String())
	}
}
