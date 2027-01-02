package gui

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"regexp"
	"strings"

	"tap/src/world"
)

var commandName = regexp.MustCompile(`^[A-Z]{1,16}$`)

//go:embed web
var webFiles embed.FS

const (
	maxBody   = 4096
	maxArgLen = 200
	maxArgs   = 8
)

type commandBody struct {
	Name string   `json:"name"`
	Args []string `json:"args"`
}

func (b *Bridge) Handler() http.Handler {
	site, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /events", b.handleEvents)
	mux.HandleFunc("POST /command", b.handleCommand)
	mux.Handle("GET /", http.FileServerFS(site))
	mux.HandleFunc("GET /frame.png", b.handleFrame)
	mux.HandleFunc("POST /action", b.handleAction)
	mux.HandleFunc("POST /interact", b.handleInteract)

	return mux
}

func (b *Bridge) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsuported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")

	ch, unsubscibe := b.subscribe()
	defer unsubscibe()

	first, _ := json.Marshal(b.snapshot())
	writeEvent(w, message{Kind: "state", Data: first})
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			writeEvent(w, msg)
			flusher.Flush()
		}
	}
}

func writeEvent(w http.ResponseWriter, m message) {
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", m.Kind, m.Data)
}

func (b *Bridge) handleCommand(w http.ResponseWriter, r *http.Request) {
	if !checkPost(w, r) {
		return
	}
	var body commandBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := dec.Decode(&body); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	name := strings.ToUpper(strings.TrimSpace(body.Name))
	if !commandName.MatchString(name) || len(body.Args) > maxArgs {
		http.Error(w, "bad command", http.StatusBadRequest)
		return
	}
	for _, a := range body.Args {
		if len(a) > maxArgLen {
			http.Error(w, "argument too long", http.StatusBadRequest)
			return
		}
	}
	b.send(world.Request{Name: name, Args: body.Args})
	w.WriteHeader(http.StatusNoContent)
}

func checkPost(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "json only", http.StatusUnsupportedMediaType)
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
		http.Error(w, "foreign origin", http.StatusForbidden)
		return false
	}
	return true
}
