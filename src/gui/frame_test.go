package gui

import (
	"fmt"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"tap/src/world"
)

// ansiCell builds one cell the way the engine writes it.
func ansiCell(up, down color.RGBA) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", up.R, up.G, up.B, down.R, down.G, down.B)
}

func TestFrameImageReadsTwoPixelsPerCell(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	green := color.RGBA{0, 255, 0, 255}
	blue := color.RGBA{0, 0, 255, 255}
	white := color.RGBA{255, 255, 255, 255}

	frame := ansiCell(red, green) + ansiCell(blue, white) + "\x1b[0m\n" +
		ansiCell(white, blue) + ansiCell(green, red) + "\x1b[0m\n"

	img, err := frameImage(frame)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 2 || b.Dy() != 4 {
		t.Fatalf("size %v, want 2x4", b)
	}
	want := [][]color.RGBA{
		{red, blue},    // row 0: upper pixels of text row 0
		{green, white}, // row 1: lower pixels of text row 0
		{white, green},
		{blue, red},
	}
	for y, row := range want {
		for x, c := range row {
			if got := img.RGBAAt(x, y); got != c {
				t.Errorf("pixel (%d,%d) = %v, want %v", x, y, got, c)
			}
		}
	}
}

func TestFrameImageRefusesBadFrames(t *testing.T) {
	c := color.RGBA{1, 2, 3, 255}
	cases := map[string]string{
		"empty":           "",
		"text only":       "hello\n",
		"uneven rows":     ansiCell(c, c) + ansiCell(c, c) + "\n" + ansiCell(c, c) + "\n",
		"component > 255": strings.Replace(ansiCell(c, c), "38;2;1", "38;2;300", 1),
	}
	for name, frame := range cases {
		if _, err := frameImage(frame); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// fakeScene renders a flat 2x1 frame and remembers what it was asked.
type fakeScene struct{ cols, rows int }

func (s *fakeScene) EnterRoom(string, string) []world.Event { return nil }
func (s *fakeScene) Collider() world.Collider               { return nil }
func (s *fakeScene) Start() []world.Event {
	return []world.Event{world.SelfMoved{X: 3, Y: 4}}
}
func (s *fakeScene) Frame(cols, rows int, _ *world.State) string {
	s.cols, s.rows = cols, rows
	c := color.RGBA{10, 20, 30, 255}
	return ansiCell(c, c) + ansiCell(c, c) + "\x1b[0m\n"
}

func TestFrameRouteServesAPNG(t *testing.T) {
	scene := &fakeScene{}
	h := New(&fakeLink{}).WithScene(scene).Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/frame.png?cols=100&rows=20", nil))

	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("status %d, type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if scene.cols != 100 || scene.rows != 20 {
		t.Errorf("rendered %dx%d, want 100x20", scene.cols, scene.rows)
	}
	img, err := png.Decode(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 2 || b.Dy() != 2 {
		t.Errorf("image %v, want 2x2", b)
	}
}

func TestFrameSizeIsLimited(t *testing.T) {
	scene := &fakeScene{}
	h := New(&fakeLink{}).WithScene(scene).Handler()

	for _, url := range []string{"/frame.png?cols=99999&rows=99999", "/frame.png?cols=-5&rows=abc"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", url, nil))
		if scene.cols < minCols || scene.cols > maxCols || scene.rows < minRows || scene.rows > maxRows {
			t.Errorf("%s: rendered %dx%d, outside the limits", url, scene.cols, scene.rows)
		}
	}
}

func TestFrameRouteIsOffWithoutScene(t *testing.T) {
	rec := httptest.NewRecorder()
	New(&fakeLink{}).Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/frame.png", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404", rec.Code)
	}
}

func TestSceneStartPutsUsWhereTheSceneSays(t *testing.T) {
	b := New(&fakeLink{}).WithScene(&fakeScene{})
	if b.state.Self.X != 3 || b.state.Self.Y != 4 {
		t.Fatalf("self at %v", b.state.Self)
	}
}

func TestWalkMovesUsAndAsksTheServer(t *testing.T) {
	link := &fakeLink{}
	b := New(link).WithScene(&fakeScene{})
	ch, unsubscribe := b.subscribe()
	defer unsubscribe()

	b.state.Angle = 0 // looking towards +X, whatever the start angle is
	b.act(world.Walk{Quarter: 0})

	if b.state.Self.X != 3.25 || b.state.Self.Y != 4 {
		t.Fatalf("self at %v, want (3.25, 4)", b.state.Self)
	}
	want := []world.Request{{Name: "WALK", Args: []string{"3.25", "4.00"}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %+v, want %+v", link.sent, want)
	}
	if msg := <-ch; msg.Kind != "view" {
		t.Fatalf("message %q, want view", msg.Kind)
	}
}

func TestTurnChangesTheAngleWithoutTalkingToTheServer(t *testing.T) {
	link := &fakeLink{}
	b := New(link).WithScene(&fakeScene{})

	b.act(world.Turn{Clockwise: true})

	if b.state.Angle == 0 {
		t.Error("the angle did not change")
	}
	if len(link.sent) != 0 {
		t.Errorf("a turn must not reach the server, got %+v", link.sent)
	}
}

func postAction(h http.Handler, origin, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/action", strings.NewReader(body))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestActionRouteChecksItsInput(t *testing.T) {
	cases := []struct {
		name, origin, body string
		code               int
	}{
		{"walk", "", `{"type":"walk","quarter":2}`, http.StatusNoContent},
		{"turn", "http://127.0.0.1:8080", `{"type":"turn","clockwise":true}`, http.StatusNoContent},
		{"foreign origin", "http://evil.example", `{"type":"walk"}`, http.StatusForbidden},
		{"unknown type", "", `{"type":"teleport"}`, http.StatusBadRequest},
		{"quarter too big", "", `{"type":"walk","quarter":9}`, http.StatusBadRequest},
		{"broken json", "", `{"type":`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := New(&fakeLink{}).WithScene(&fakeScene{}).Handler()
			if rec := postAction(h, tc.origin, tc.body); rec.Code != tc.code {
				t.Fatalf("status %d, want %d", rec.Code, tc.code)
			}
		})
	}
}

// nextMessage reads the next message of a subscription, with a limit of time.
func nextMessage(t *testing.T, ch <-chan message) message {
	t.Helper()
	select {
	case m := <-ch:
		return m
	case <-time.After(time.Second):
		t.Fatal("no message")
		return message{}
	}
}

func TestInteractWithNothingNearby(t *testing.T) {
	b := New(&fakeLink{}).WithScene(&fakeScene{})
	ch, unsubscribe := b.subscribe()
	defer unsubscribe()

	b.interact()

	m := nextMessage(t, ch)
	if m.Kind != "log" || string(m.Data) != `{"text":"INTERACT: nothing within reach","error":true}` {
		t.Fatalf("got %s %s", m.Kind, m.Data)
	}
}

func TestInteractAsksBeforeGoingThroughADoor(t *testing.T) {
	link := &fakeLink{}
	b := New(link).WithScene(&fakeScene{}) // we stand at (3, 4)
	b.state.Apply(world.DoorSpawned{ID: "door_south", Exit: "south", X: 3.5, Y: 4.5})
	ch, unsubscribe := b.subscribe()
	defer unsubscribe()

	b.interact()

	m := nextMessage(t, ch)
	if m.Kind != "confirm" || string(m.Data) != `{"title":"Go south?","exit":"south"}` {
		t.Fatalf("got %s %s", m.Kind, m.Data)
	}
	if len(link.sent) != 0 {
		t.Fatalf("nothing may be sent before the answer, got %+v", link.sent)
	}
}

func TestInteractTakesTheNearestItem(t *testing.T) {
	link := &fakeLink{}
	b := New(link).WithScene(&fakeScene{})
	b.state.Apply(world.ItemSpawned{ID: "item.herbs", Kind: "key", X: 3.2, Y: 4})

	b.interact()

	want := []world.Request{
		{Name: "TAKE", Args: []string{"item.herbs"}},
		{Name: "LOOK", Silent: true},
		{Name: "INVENTORY", Silent: true},
	}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %+v, want %+v", link.sent, want)
	}
}

func TestInteractRouteChecksItsOrigin(t *testing.T) {
	h := New(&fakeLink{}).WithScene(&fakeScene{}).Handler()
	for origin, code := range map[string]int{"": http.StatusNoContent, "http://evil.example": http.StatusForbidden} {
		req := httptest.NewRequest("POST", "/interact", strings.NewReader("{}"))
		req.Host = "127.0.0.1:8080"
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != code {
			t.Errorf("origin %q: status %d, want %d", origin, rec.Code, code)
		}
	}
}
