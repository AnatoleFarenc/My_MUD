package gui

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"image/png"
	"net/http"
	"net/http/httptest"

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

func (s *fakeScene) Collider() world.Collider { return nil }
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