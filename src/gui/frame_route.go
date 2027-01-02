package gui

import (
	"bytes"
	"image/png"
	"net/http"
	"strconv"
)

const (
	defaultCols, minCols, maxCols = 160, 16, 400
	defaultRows, minRows, maxRows = 34, 8, 200
)

func (b *Bridge) framePNG(cols, rows int) ([]byte, error) {
	b.mu.Lock()
	text := b.scene.Frame(cols, rows, b.state)
	b.mu.Unlock()

	img, err := frameImage(text)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func queryInt(r *http.Request, key string, def, lo, hi int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return def
	}
	return min(max(n, lo), hi)
}

func (b *Bridge) handleFrame(w http.ResponseWriter, r *http.Request) {
	if b.scene == nil {
		http.NotFound(w, r)
		return
	}
	cols := queryInt(r, "cols", defaultCols, minCols, maxCols)
	rows := queryInt(r, "rows", defaultRows, minRows, maxRows)
	data, err := b.framePNG(cols, rows)
	if err != nil {
		http.Error(w, "render failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}
