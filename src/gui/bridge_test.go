package gui

import (
	"bufio"
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"tap/src/world"
)

type fakeLink struct {
	mu     sync.Mutex
	sent   []world.Request
	events chan world.Event
}

func (f *fakeLink) Events() <-chan world.Event { return f.events }

func (f *fakeLink) Send(r world.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, r)
}
func (f *fakeLink) Close() error { return nil }

func TestSlowBrowserIsDropped(t *testing.T) {
	b := New(nil)
	ch, unsubscribe := b.subscribe()
	defer unsubscribe()

	for range subscriberQueue + 1 {
		b.publish("log", "x")
	}
	n := 0
	for range ch { // publish closed the channel when it was full
		n++
	}
	if n != subscriberQueue {
		t.Fatalf("got %d queued messages, want %d", n, subscriberQueue)
	}
}

func TestSnapshotCopiesTheState(t *testing.T) {
	b := New(nil)
	b.state.Apply(world.RoomLooked{Room: world.Room{
		ID: "loc.bakery", Name: "Bakery",
		Exits: map[string]string{"south": "loc.square"},
		NPCs:  []string{"npc.baker"},
	}})

	v := b.snapshot()
	if v.Room.Name != "Bakery" || v.Room.Exits["south"] != "loc.square" {
		t.Errorf("room: %+v", v.Room)
	}
	if !reflect.DeepEqual(v.Room.NPCs, []string{"npc.baker"}) {
		t.Errorf("npcs: %v", v.Room.NPCs)
	}
	if v.Room.Players == nil || v.Inventory == nil || v.Members == nil {
		t.Error("empty lists must be [] and not nil")
	}
}

func TestEventsTriggerTheFollowUpRequests(t *testing.T) {
	link := &fakeLink{}
	b := New(link)

	b.handle(world.RoomChanged{ID: "loc.square"})
	b.handle(world.ItemUsed{ID: "item.health_potion"})

	want := []world.Request{
		{Name: "LOOK"},
		{Name: "INVENTORY", Silent: true},
		{Name: "STATUS", Silent: true},
	}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %+v, want %+v", link.sent, want)
	}
}

func TestNoticeGoesToTheLogNotToTheState(t *testing.T) {
	b := New(&fakeLink{})
	ch, unsubscribe := b.subscribe()
	defer unsubscribe()

	b.handle(world.Notice{Text: "hello", Error: true})

	msg := <-ch
	if msg.Kind != "log" || string(msg.Data) != `{"text":"hello","error":true}` {
		t.Fatalf("got %s %s", msg.Kind, msg.Data)
	}
}

func TestRunAsksForTheInitialStateAndStopsWhenTheLinkCloses(t *testing.T) {
	link := &fakeLink{events: make(chan world.Event)}
	b := New(link)
	ch, unsubscribe := b.subscribe()
	defer unsubscribe()

	done := make(chan struct{})
	go func() {
		b.Run()
		close(done)
	}()

	link.events <- world.Notice{Text: "hi"}
	close(link.events)
	<-done

	want := []world.Request{{Name: "LOOK"}, {Name: "INVENTORY"}, {Name: "STATUS"}, {Name: "WHO"}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %+v, want %+v", link.sent, want)
	}
	if msg := <-ch; msg.Kind != "log" {
		t.Fatalf("first message %q, want log", msg.Kind)
	}
	if msg := <-ch; msg.Kind != "ended" {
		t.Fatalf("second message %q, want ended", msg.Kind)
	}
}

func TestStreamStartsWithASnapshotThenFollows(t *testing.T) {
	b := New(&fakeLink{})
	srv := httptest.NewServer(b.Handler())
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/events", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}

	sc := bufio.NewScanner(resp.Body)
	next := func() string {
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "event:") || strings.HasPrefix(line, "data:") {
				return line
			}
		}
		t.Fatal("stream ended")
		return ""
	}
	if got := next(); got != "event: state" {
		t.Fatalf("first event %q", got)
	}
	next() // the data of the snapshot

	b.handle(world.Notice{Text: "hello", Error: true})
	if got := next(); got != "event: log" {
		t.Fatalf("second event %q", got)
	}
	if got := next(); got != `data: {"text":"hello","error":true}` {
		t.Fatalf("log data %q", got)
	}
}

func post(h http.Handler, contentType, origin, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/command", strings.NewReader(body))
	req.Host = "127.0.0.1:8080"
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCommandIsSentToTheLink(t *testing.T) {
	link := &fakeLink{}
	h := New(link).Handler()

	rec := post(h, "application/json", "http://127.0.0.1:8080", `{"name":"who","args":[]}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	want := []world.Request{{Name: "WHO", Args: []string{}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %+v, want %+v", link.sent, want)
	}
}

func TestTakeAndDropRefreshTheRoomAndTheInventory(t *testing.T) {
	for _, cmd := range []string{"TAKE", "DROP"} {
		link := &fakeLink{}
		b := New(link)

		b.send(world.Request{Name: cmd, Args: []string{"item.herbs"}})

		want := []world.Request{
			{Name: cmd, Args: []string{"item.herbs"}},
			{Name: "LOOK", Silent: true},
			{Name: "INVENTORY", Silent: true},
		}
		if !reflect.DeepEqual(link.sent, want) {
			t.Fatalf("%s: sent %+v, want %+v", cmd, link.sent, want)
		}
	}
}

func TestCommandIsChecked(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		origin      string
		body        string
		code        int
	}{
		{"not json", "text/plain", "", `{"name":"LOOK"}`, http.StatusUnsupportedMediaType},
		{"foreign origin", "application/json", "http://evil.example", `{"name":"LOOK"}`, http.StatusForbidden},
		{"broken json", "application/json", "", `{"name":`, http.StatusBadRequest},
		{"bad name", "application/json", "", `{"name":"LOOK\nQUIT"}`, http.StatusBadRequest},
		{"empty name", "application/json", "", `{"name":""}`, http.StatusBadRequest},
		{"too many args", "application/json", "", `{"name":"CHAT","args":["1","2","3","4","5","6","7","8","9"]}`, http.StatusBadRequest},
		{"huge argument", "application/json", "", `{"name":"CHAT","args":["` + strings.Repeat("a", 300) + `"]}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			link := &fakeLink{}
			rec := post(New(link).Handler(), tc.contentType, tc.origin, tc.body)
			if rec.Code != tc.code {
				t.Fatalf("status %d, want %d", rec.Code, tc.code)
			}
			if len(link.sent) != 0 {
				t.Fatalf("nothing must reach the server, got %+v", link.sent)
			}
		})
	}
}

func TestWhatIsEmbedded(t *testing.T) {
	fs.WalkDir(webFiles, ".", func(path string, d fs.DirEntry, err error) error {
		t.Logf("embedded: %q dir=%v", path, d.IsDir())
		return nil
	})
}

func TestThePageIsServed(t *testing.T) {
	h := New(&fakeLink{}).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<title>TAP</title>") {
		t.Fatalf("not the page: %.80s", rec.Body)
	}
}

func TestSnapshotKnowsWhoWeAre(t *testing.T) {
	b := New(nil).WithSelf("anate")
	if got := b.snapshot().Self; got != "anate" {
		t.Fatalf("self %q, want anate", got)
	}
}

type roomScene struct {
	fakeScene
	room, entry string
}

func (s *roomScene) EnterRoom(room, entry string) []world.Event {
	s.room, s.entry = room, entry
	return []world.Event{world.SelfMoved{X: 7, Y: 8}}
}

func TestChangingRoomEntersTheNewMap(t *testing.T) {
	link := &fakeLink{}
	scene := &roomScene{}
	b := New(link).WithScene(scene)
	b.handle(world.RoomLooked{Room: world.Room{ID: "loc.a", Exits: map[string]string{"north": "loc.b"}}})
	link.sent = nil

	b.handle(world.RoomChanged{ID: "loc.b"})

	if scene.room != "loc.b" || scene.entry != "south" {
		t.Errorf("EnterRoom(%q, %q), want (loc.b, south)", scene.room, scene.entry)
	}
	if b.state.Self != (world.Position{X: 7, Y: 8}) {
		t.Errorf("the events of the scene must reach the state, we stand at %v", b.state.Self)
	}
	want := []world.Request{{Name: "LOOK"}, {Name: "WALK", Args: []string{"7.00", "8.00"}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Errorf("sent %+v, want %+v", link.sent, want)
	}
}
