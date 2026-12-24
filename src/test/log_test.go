package server_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"tap/src/server"
)

func TestLoggerJSONFormatAndStreams(t *testing.T) {
	var outBuf, errBuf bytes.Buffer
	log := server.NewLogger(&outBuf, &errBuf)

	log.Connect("127.0.0.1:42000")
	log.Command("127.0.0.1:42000", "alice", "TAKE", `White "Chrysanthemums"`)
	log.ResponseOK("127.0.0.1:42000", "alice", "TAKE", "taken=item.chrysanthemum")
	log.ResponseErr("127.0.0.1:42000", "alice", "MOVE", server.ErrNoExit)
	log.ResponseErr("127.0.0.1:42000", "alice", "SEND", &server.ProtoError{Code: 901, Message: "SEND_FAILED"})
	log.WorldEvent("take", "alice", "loc.lobby", "item.chrysanthemum")
	log.QuestEvent("progress", "alice", "the_path_of_grief", "1/3")
	log.Abuse("command_flood", "127.0.0.1:42000", "alice", "exceeded limit")
	log.Disconnect("127.0.0.1:42000", "alice", "quit")

	checkLines := func(stream, raw string, wantLevels, wantMsgs []string) {
		t.Helper()
		lines := strings.Split(strings.TrimSpace(raw), "\n")
		if len(lines) != len(wantMsgs) {
			t.Fatalf("%s: got %d lines, want %d\n%s", stream, len(lines), len(wantMsgs), raw)
		}
		for i, line := range lines {
			var entry map[string]any
			if err := json.Unmarshal([]byte(line), &entry); err != nil {
				t.Fatalf("%s line %d invalid JSON: %v (%s)", stream, i, err, line)
			}
			if entry["time"] == "" || entry["time"] == nil {
				t.Fatalf("%s line %d missing timestamp: %s", stream, i, line)
			}
			if entry["level"] != wantLevels[i] {
				t.Fatalf("%s line %d level = %v, want %s", stream, i, entry["level"], wantLevels[i])
			}
			if entry["msg"] != wantMsgs[i] {
				t.Fatalf("%s line %d msg = %v, want %s", stream, i, entry["msg"], wantMsgs[i])
			}
		}
	}

	checkLines("stdout", outBuf.String(),
		[]string{"INFO", "INFO", "INFO", "INFO", "INFO", "INFO"},
		[]string{"client_connect", "command", "response", "world_event", "quest_event", "client_disconnect"},
	)
	checkLines("stderr", errBuf.String(),
		[]string{"WARN", "ERROR", "WARN"},
		[]string{"response", "response", "abuse_detected"},
	)
}
