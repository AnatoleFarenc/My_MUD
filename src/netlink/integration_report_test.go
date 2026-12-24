//go:build integration

// Documented integration run: the real netlink against the real TAP server.
// It measures, prints a Markdown report and writes it to docs/.
//
// In-process server (default, also captures the server logs):
//
//	go test -race -tags integration -run TestIntegrationReport -v ./src/netlink
//
// External server (for example `go run ./cmd/server` in another terminal):
//
//	TAP_ADDR=localhost:4242 go test -tags integration -run TestIntegrationReport -v ./src/netlink
//
// TAP_REPORT overrides the output path (default: docs/integration-report.md).
package netlink

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tap/src/server"
	"tap/src/world"
)

// ---------- helpers ----------

type logSink struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *logSink) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *logSink) lines() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Split(strings.TrimSpace(s.buf.String()), "\n")
}

func (s *logSink) count(sub string) int {
	n := 0
	for _, l := range s.lines() {
		if strings.Contains(l, sub) {
			n++
		}
	}
	return n
}

type row struct{ name, verdict, figure string }

type report struct {
	t    *testing.T
	rows []row
	body strings.Builder
}

func (r *report) section(title string)     { fmt.Fprintf(&r.body, "\n## %s\n\n", title) }
func (r *report) p(f string, a ...any)     { fmt.Fprintf(&r.body, f+"\n", a...) }
func (r *report) info(name, figure string) { r.rows = append(r.rows, row{name, "INFO", figure}) }
func (r *report) result(name string, ok bool, figure string) {
	v := "PASS"
	if !ok {
		v = "FAIL"
		r.t.Errorf("%s: %s", name, figure)
	}
	r.rows = append(r.rows, row{name, v, figure})
}

func summarize(d []time.Duration) string {
	if len(d) == 0 {
		return "n=0"
	}
	s := append([]time.Duration(nil), d...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	q := func(p float64) time.Duration { return s[int(float64(len(s)-1)*p)].Round(time.Microsecond) }
	var sum time.Duration
	for _, x := range s {
		sum += x
	}
	return fmt.Sprintf("n=%d min=%v p50=%v p95=%v max=%v mean=%v",
		len(s), q(0), q(.5), q(.95), q(1), (sum / time.Duration(len(s))).Round(time.Microsecond))
}

func maxOf(d []time.Duration) time.Duration {
	var m time.Duration
	for _, x := range d {
		if x > m {
			m = x
		}
	}
	return m
}

func rwait(l *NetLink, d time.Duration, pred func(world.Event) bool) (world.Event, bool) {
	deadline := time.After(d)
	for {
		select {
		case ev, ok := <-l.Events():
			if !ok {
				return nil, false
			}
			if pred(ev) {
				return ev, true
			}
		case <-deadline:
			return nil, false
		}
	}
}

func rnext(l *NetLink, d time.Duration) world.Event {
	select {
	case ev := <-l.Events():
		return ev
	case <-time.After(d):
		return nil
	}
}

func drainFor(l *NetLink, d time.Duration) []world.Event {
	var out []world.Event
	end := time.After(d)
	for {
		select {
		case ev, ok := <-l.Events():
			if !ok {
				return out
			}
			out = append(out, ev)
		case <-end:
			return out
		}
	}
}

func isNotice(prefix string) func(world.Event) bool {
	return func(ev world.Event) bool {
		n, ok := ev.(world.Notice)
		return ok && strings.HasPrefix(n.Text, prefix)
	}
}

func rawDial(t *testing.T, addr string) (net.Conn, *bufio.Reader) {
	t.Helper()
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	rd := bufio.NewReader(c)
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := rd.ReadString('\n'); err != nil {
		t.Fatalf("no greeting: %v", err)
	}
	return c, rd
}

func rawAsk(c net.Conn, rd *bufio.Reader, line string) string {
	c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := fmt.Fprintf(c, "%s\n", line); err != nil {
		return "(write failed)"
	}
	c.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
	for {
		s, err := rd.ReadString('\n')
		if err == nil {
			s = strings.TrimRight(s, "\r\n")
			if strings.HasPrefix(s, "EVT ") {
				continue // asynchronous event (STATS, PRESENCE...), not the reply
			}
			return s
		}
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			return "(no reply)"
		}
		return "(connection closed)"
	}
}

func rawConnect(t *testing.T, addr, name string) (net.Conn, *bufio.Reader) {
	t.Helper()
	c, rd := rawDial(t, addr)
	if got := rawAsk(c, rd, "CONNECT "+name); !strings.HasPrefix(got, "OK") {
		t.Fatalf("CONNECT %s: %s", name, got)
	}
	return c, rd
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n] + fmt.Sprintf("...(%d bytes)", len(s))
	}
	return s
}

// ---------- the run ----------

func TestIntegrationReport(t *testing.T) {
	var (
		addr string
		logs *logSink
		mode = "external server (TAP_ADDR)"
	)
	if a := os.Getenv("TAP_ADDR"); a != "" {
		addr = a
	} else {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		logs = &logSink{}
		srv := server.NewServer(server.NewTestWorld(), server.NewLogger(logs, logs))
		go srv.Serve(ln)
		t.Cleanup(func() { srv.Close() })
		addr, mode = ln.Addr().String(), "in-process server (server.NewTestWorld)"
	}

	run := fmt.Sprintf("%03d", time.Now().UnixNano()/1e6%1000)
	seq := 0
	nm := func(tag string) string { seq++; return fmt.Sprintf("t%s%s%d", run, tag, seq) }
	dial := func(tag string) (*NetLink, string) {
		name := nm(tag)
		l, err := Connect(addr, name)
		if err != nil {
			t.Fatalf("connect %s: %v", name, err)
		}
		t.Cleanup(func() { l.Close() })
		return l, name
	}
	pair := func() (a, b *NetLink, an, bn string) {
		a, an = dial("a")
		b, bn = dial("b")
		drainFor(a, 150*time.Millisecond)
		drainFor(b, 50*time.Millisecond)
		return
	}

	r := &report{t: t}
	started := time.Now()
	defer func() {
		commit, _ := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
		var out strings.Builder
		fmt.Fprintf(&out, "# Integration report: netlink vs TAP server\n\n")
		fmt.Fprintf(&out, "- Date: %s\n- Commit: %s\n- Target: %s (%s)\n- Go: %s, %d CPU, %s/%s\n- Duration: %v\n\n",
			started.Format("2006-01-02 15:04:05"), strings.TrimSpace(string(commit)), mode, addr,
			runtime.Version(), runtime.NumCPU(), runtime.GOOS, runtime.GOARCH, time.Since(started).Round(time.Millisecond))
		fmt.Fprintf(&out, "## Summary\n\n| Scenario | Verdict | Key figure |\n|---|---|---|\n")
		for _, x := range r.rows {
			fmt.Fprintf(&out, "| %s | %s | %s |\n", x.name, x.verdict, x.figure)
		}
		out.WriteString(r.body.String())
		if logs != nil {
			all := logs.lines()
			fmt.Fprintf(&out, "\n## Server logs\n\n- %d lines, %d WARN, %d ERROR\n", len(all), logs.count(`"WARN"`), logs.count(`"ERROR"`))
			var warns []string
			for _, l := range all {
				if strings.Contains(l, `"WARN"`) || strings.Contains(l, `"ERROR"`) {
					warns = append(warns, l)
				}
			}
			if len(warns) > 12 {
				warns = warns[:12]
			}
			if len(warns) > 0 {
				out.WriteString("\nFirst warnings:\n\n```json\n" + strings.Join(warns, "\n") + "\n```\n")
			}
		}
		path := os.Getenv("TAP_REPORT")
		if path == "" {
			path = filepath.Join("..", "..", "docs", "integration-report.md")
		}
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(out.String()), 0o644); err != nil {
			t.Errorf("cannot write report: %v", err)
		}
		t.Logf("report written to %s", path)
		t.Log("\n" + out.String())
	}()

	// S1: connection handshake time
	{
		r.section("S1. Handshake time (connect + CONNECT reply)")
		var ds []time.Duration
		for i := 0; i < 30; i++ {
			t0 := time.Now()
			l, err := Connect(addr, nm("h"))
			if err != nil {
				t.Fatal(err)
			}
			ds = append(ds, time.Since(t0))
			l.Close()
		}
		r.p("30 sequential connections: %s", summarize(ds))
		r.result("S1 handshake", maxOf(ds) < time.Second, fmt.Sprintf("p50 %v, max %v", sortedQ(ds, .5), maxOf(ds).Round(time.Microsecond)))
	}

	// S2: request/response round trip
	{
		r.section("S2. Round trip of LOOK (send to reply)")
		a, _ := dial("r")
		var ds []time.Duration
		timeouts := 0
		for i := 0; i < 300; i++ {
			t0 := time.Now()
			a.Send(world.Request{Name: "LOOK"})
			if _, ok := rwait(a, 2*time.Second, isNotice("LOOK: ")); !ok {
				timeouts++
				continue
			}
			ds = append(ds, time.Since(t0))
		}
		r.p("300 sequential LOOK: %s, timeouts=%d", summarize(ds), timeouts)
		r.result("S2 LOOK round trip", timeouts == 0, fmt.Sprintf("p50 %v, max %v, %d timeouts",
			sortedQ(ds, .5), maxOf(ds).Round(time.Microsecond), timeouts))
	}

	// S3: replies stay matched with their commands under WALK traffic
	{
		r.section("S3. Reply matching with WALK traffic in between")
		a, _ := dial("o")
		mismatch, total := 0, 0
		for batch := 0; batch < 25; batch++ {
			for i := 0; i < 8; i++ {
				for k := 0; k < 2; k++ {
					a.Send(world.Request{Name: "WALK", Args: []string{fmt.Sprintf("%.2f", 1+float64(i+k)/10), "1.50"}})
				}
				cmd := "LOOK"
				if i%2 == 1 {
					cmd = "INVENTORY"
				}
				a.Send(world.Request{Name: cmd})
			}
			for i := 0; i < 8; i++ {
				want := "LOOK: "
				if i%2 == 1 {
					want = "INVENTORY: "
				}
				total++
				if n, ok := rnext(a, 2*time.Second).(world.Notice); !ok || !strings.HasPrefix(n.Text, want) {
					mismatch++
				}
			}
		}
		r.p("200 LOOK/INVENTORY alternating, 400 WALK in between: %d replies checked, %d mismatches", total, mismatch)
		r.result("S3 reply matching", mismatch == 0, fmt.Sprintf("%d/%d replies matched", total-mismatch, total))
	}

	// S4: client-side WALK cap and final position
	{
		r.section("S4. WALK cap (client at 10 WALK/s for 3 s, observed by a second player)")
		a, an := dial("w")
		b, _ := dial("v")
		drainFor(a, 150*time.Millisecond)
		drainFor(b, 50*time.Millisecond)
		const sends = 30
		t0 := time.Now()
		for i := 0; i < sends; i++ {
			a.Send(world.Request{Name: "WALK", Args: []string{fmt.Sprintf("%.2f", 1+float64(i)*0.1), "1.50"}})
			time.Sleep(100 * time.Millisecond)
		}
		elapsed := time.Since(t0)
		var seen []world.EntityMoved
		for _, ev := range drainFor(b, 600*time.Millisecond) {
			if m, ok := ev.(world.EntityMoved); ok && m.ID == an {
				seen = append(seen, m)
			}
		}
		maxExpected := int(elapsed/(200*time.Millisecond)) + 2
		last := world.EntityMoved{}
		if len(seen) > 0 {
			last = seen[len(seen)-1]
		}
		wantX := 1 + float64(sends-1)*0.1
		r.p("sent %d WALK in %v (%.1f/s); the observer received %d POS (%.1f/s), allowed at most %d",
			sends, elapsed.Round(time.Millisecond), float64(sends)/elapsed.Seconds(), len(seen), float64(len(seen))/elapsed.Seconds(), maxExpected)
		r.p("last position seen: x=%.2f (expected %.2f)", last.X, wantX)
		ok := len(seen) > 0 && len(seen) <= maxExpected && last.X > wantX-0.001 && last.X < wantX+0.001
		r.result("S4 WALK cap", ok, fmt.Sprintf("sent %d, delivered %d (cap %d), last x %.2f/%.2f", sends, len(seen), maxExpected, last.X, wantX))
	}

	// S5: end-to-end movement latency
	{
		r.section("S5. Movement latency (WALK sent to POS seen by the other player)")
		a, an := dial("l")
		b, _ := dial("m")
		drainFor(a, 150*time.Millisecond)
		drainFor(b, 50*time.Millisecond)
		var ds []time.Duration
		lost := 0
		for i := 0; i < 20; i++ {
			x := 1 + float64(i)*0.1
			t0 := time.Now()
			a.Send(world.Request{Name: "WALK", Args: []string{fmt.Sprintf("%.2f", x), "2.50"}})
			_, ok := rwait(b, time.Second, func(ev world.Event) bool {
				m, is := ev.(world.EntityMoved)
				return is && m.ID == an && m.X > x-0.001 && m.X < x+0.001
			})
			if !ok {
				lost++
				continue
			}
			ds = append(ds, time.Since(t0))
			time.Sleep(250 * time.Millisecond)
		}
		r.p("20 isolated steps: %s, lost=%d", summarize(ds), lost)
		r.p("The cap sends at most one WALK per 200 ms, so up to 200 ms of this delay is by design.")
		r.result("S5 movement latency", lost == 0 && maxOf(ds) < 500*time.Millisecond,
			fmt.Sprintf("p50 %v, max %v, %d lost", sortedQ(ds, .5), maxOf(ds).Round(time.Millisecond), lost))
	}

	// S6: raw flood, bypassing the client cap
	{
		r.section("S6. Server under a raw WALK flood (client cap bypassed)")
		_, b, _, _ := pair()
		fname := nm("f")
		c, rd := rawConnect(t, addr, fname)
		defer c.Close()
		drainFor(b, 50*time.Millisecond)

		// The observer keeps reading, like the CLI does.
		var pos atomic.Int64
		var lost atomic.Bool
		stop, done := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(done)
			for {
				select {
				case ev, ok := <-b.Events():
					if !ok {
						lost.Store(true)
						return
					}
					switch e := ev.(type) {
					case world.EntityMoved:
						if e.ID == fname {
							pos.Add(1)
						}
					case world.Notice:
						if e.Text == "connection lost" {
							lost.Store(true)
						}
					}
				case <-stop:
					return
				}
			}
		}()

		w := bufio.NewWriterSize(c, 64*1024)
		c.SetWriteDeadline(time.Now().Add(15 * time.Second))
		t0 := time.Now()
		for i := 0; i < 5000; i++ {
			fmt.Fprintf(w, "WALK %.2f 2.00\n", 1+float64(i%2))
		}
		werr := w.Flush()
		sendDur := time.Since(t0)

		errLines := 0
		c.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		for {
			s, err := rd.ReadString('\n')
			if err != nil {
				break
			}
			if strings.HasPrefix(s, "ERR") {
				errLines++
			}
		}
		time.Sleep(500 * time.Millisecond)
		close(stop)
		<-done

		// A fresh client checks that the server itself still works.
		p, _ := dial("q")
		t1 := time.Now()
		p.Send(world.Request{Name: "LOOK"})
		_, alive := rwait(p, 2*time.Second, isNotice("LOOK: "))
		probe := time.Since(t1)
		r.p("5000 valid WALK lines written in %v (%.0f lines/s), write error: %v", sendDur.Round(time.Millisecond), 5000/sendDur.Seconds(), werr)
		r.p("ERR lines received by the flooder: %d (0 means no rate limit, issue #36)", errLines)
		r.p("POS events received by an observer that keeps reading: %d of 5000; observer disconnected: %v", pos.Load(), lost.Load())
		r.p("LOOK from a new client after the flood: %v in %v", alive, probe.Round(time.Microsecond))
		if lost.Load() {
			r.p("\nFinding: the observer was disconnected by the server although it kept reading. " +
				"The server closes a client as soon as its 64-line send queue is full at the moment of a " +
				"broadcast (sendQueueSize in src/server/client.go), so one abusive client can disconnect " +
				"the other players. A server-side limit (issue #36) would prevent it.")
		}
		verdict := "PASS (no limit yet)"
		switch {
		case !alive || werr != nil:
			verdict = "FAIL"
			t.Errorf("S6: server unresponsive after the flood (alive=%v, write error=%v)", alive, werr)
		case errLines > 0:
			verdict = "PASS (limit active)"
		}
		r.rows = append(r.rows, row{"S6 server survives a flood", verdict,
			fmt.Sprintf("alive=%v, ERR=%d, POS delivered %d/5000, observer dropped=%v", alive, errLines, pos.Load(), lost.Load())})
	}

	// S7: malformed input
	{
		r.section("S7. Malformed and unsupported input (one fresh connection per line)")
		r.p("| Line sent | First reply |\n|---|---|")
		cases := []string{"", "FOO", "WALK", "WALK a b", "WALK 1.00", "WALK nan 1", "MOVE", "MOVE a b", "LOOK extra",
			"INVENTORY", "TAKE", "CHAT ROOM hi", "WHO", "GROUP CREATE", "STATUS", "QUIT", strings.Repeat("A", 70000)}
		for _, line := range cases {
			c, rd := rawConnect(t, addr, nm("g"))
			reply := rawAsk(c, rd, line)
			c.Close()
			r.p("| `%s` | `%s` |", clip(line, 30), clip(reply, 90))
		}
		a, _ := dial("p")
		a.Send(world.Request{Name: "LOOK"})
		_, alive := rwait(a, 2*time.Second, isNotice("LOOK: "))
		r.p("\nServer still answers after all of them: %v", alive)
		r.result("S7 malformed input", alive, fmt.Sprintf("%d lines tried, server alive=%v", len(cases), alive))
	}

	// S8: connection rules
	{
		r.section("S8. Connection rules")
		a, an := dial("d")
		_, err := Connect(addr, an)
		r.p("- second client with the same name: `%v`", err)
		r.p("\n| Sequence | Reply |\n|---|---|")
		c, rd := rawDial(t, addr)
		r.p("| `LOOK` before CONNECT | `%s` |", rawAsk(c, rd, "LOOK"))
		r.p("| `CONNECT bad name` | `%s` |", clip(rawAsk(c, rd, "CONNECT bad name"), 90))
		r.p("| `CONNECT` + 300 characters | `%s` |", clip(rawAsk(c, rd, "CONNECT "+strings.Repeat("x", 300)), 90))
		nn := nm("c")
		r.p("| `CONNECT %s` | `%s` |", nn, rawAsk(c, rd, "CONNECT "+nn))
		r.p("| second `CONNECT` on the same connection | `%s` |", clip(rawAsk(c, rd, "CONNECT other"), 90))
		c.Close()
		_ = a
		r.result("S8 name rules", err != nil, fmt.Sprintf("duplicate name rejected: %v", err != nil))
	}

	// S9: disconnection detection
	{
		r.section("S9. Disconnection seen by the other players")
		a, b, an, _ := pair()
		t0 := time.Now()
		a.Close()
		_, ok := rwait(b, 3*time.Second, func(ev world.Event) bool {
			l, is := ev.(world.EntityLeft)
			return is && l.ID == an
		})
		d := time.Since(t0)
		r.p("abrupt close (no QUIT) seen by the observer: %v after %v", ok, d.Round(time.Microsecond))
		r.result("S9 disconnect", ok && d < time.Second, fmt.Sprintf("seen=%v in %v", ok, d.Round(time.Microsecond)))
	}

	// S10: fan-out to many players
	{
		r.section("S10. One WALK broadcast to 20 players in the same room")
		const n = 20
		var ls []*NetLink
		var names []string
		for i := 0; i < n; i++ {
			l, name := dial("n")
			ls, names = append(ls, l), append(names, name)
		}
		for _, l := range ls {
			drainFor(l, 80*time.Millisecond)
		}
		var wg sync.WaitGroup
		got := make([]time.Duration, n)
		t0 := time.Now()
		for i := 1; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				if _, ok := rwait(ls[i], 3*time.Second, func(ev world.Event) bool {
					m, is := ev.(world.EntityMoved)
					return is && m.ID == names[0] && m.X > 7.769 && m.X < 7.771
				}); ok {
					got[i] = time.Since(t0)
				}
			}(i)
		}
		ls[0].Send(world.Request{Name: "WALK", Args: []string{"7.77", "7.77"}})
		wg.Wait()
		var ds []time.Duration
		for _, g := range got[1:] {
			if g > 0 {
				ds = append(ds, g)
			}
		}
		r.p("%d of %d listeners received the POS: %s", len(ds), n-1, summarize(ds))
		r.result("S10 fan-out", len(ds) == n-1, fmt.Sprintf("%d/%d received, slowest %v", len(ds), n-1, maxOf(ds).Round(time.Millisecond)))
	}
	// S11: realistic load, everybody walks at the maximum rate the client allows
	{
		r.section("S11. Realistic load: 20 players walking at the client's maximum rate for 4 s")
		const n = 20
		type stat struct {
			pos  int
			lost bool
		}
		stats := make([]stat, n)
		ls := make([]*NetLink, n)
		for i := range ls {
			ls[i], _ = dial("z")
		}
		for _, l := range ls {
			drainFor(l, 60*time.Millisecond)
		}
		stopAt := time.Now().Add(4 * time.Second)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(2)
			go func(i int) { // sender: tries 10 WALK/s, the client cap lets 5/s through
				defer wg.Done()
				for k := 0; time.Now().Before(stopAt); k++ {
					ls[i].Send(world.Request{Name: "WALK", Args: []string{fmt.Sprintf("%.2f", 1+float64(k%50)*0.1), "3.00"}})
					time.Sleep(100 * time.Millisecond)
				}
			}(i)
			go func(i int) { // reader: counts what the player receives
				defer wg.Done()
				end := stopAt.Add(700 * time.Millisecond)
				for time.Now().Before(end) {
					select {
					case ev, ok := <-ls[i].Events():
						if !ok {
							stats[i].lost = true
							return
						}
						switch e := ev.(type) {
						case world.EntityMoved:
							stats[i].pos++
						case world.Notice:
							if e.Text == "connection lost" {
								stats[i].lost = true
							}
						}
					case <-time.After(50 * time.Millisecond):
					}
				}
			}(i)
		}
		wg.Wait()
		dropped, minPos, total := 0, 1<<30, 0
		for _, st := range stats {
			if st.lost {
				dropped++
			}
			total += st.pos
			if st.pos < minPos {
				minPos = st.pos
			}
		}
		expected := (n - 1) * int(4*time.Second/(200*time.Millisecond))
		r.p("%d players, each capped at 5 WALK/s for 4 s; expected about %d POS per player", n, expected)
		r.p("players disconnected: %d; POS received per player: min %d, mean %d", dropped, minPos, total/n)
		r.result("S11 realistic load", dropped == 0 && minPos >= expected*7/10,
			fmt.Sprintf("%d/%d players kept, POS per player min %d / mean %d (expected ~%d)", n-dropped, n, minPos, total/n, expected))
	}

}

func sortedQ(d []time.Duration, p float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	s := append([]time.Duration(nil), d...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return s[int(float64(len(s)-1)*p)].Round(time.Microsecond)
}
