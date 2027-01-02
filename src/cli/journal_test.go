package cli

import (
	"fmt"
	"strings"
	"testing"
)

func TestJournalIsBounded(t *testing.T) {
	var m model
	for i := 0; i < journalMax+10; i++ {
		m.addLog(fmt.Sprintf("line %d", i), false)
	}
	if len(m.journal) != journalMax {
		t.Fatalf("journal has %d lines, want %d", len(m.journal), journalMax)
	}
	if m.journal[0].text != "line 10" || m.journal[journalMax-1].text != "line 59" {
		t.Fatalf("wrong lines kept: first %q, last %q",
			m.journal[0].text, m.journal[journalMax-1].text)
	}
}

func TestJournalKeepsErrorFlag(t *testing.T) {
	var m model
	m.addLog("fine", false)
	m.addLog("boom", true)
	if m.journal[0].isErr || !m.journal[1].isErr {
		t.Fatalf("error flags lost: %+v", m.journal)
	}
}

func TestJournalViewPadsAndKeepsNewest(t *testing.T) {
	m := model{width: 80}
	m.addLog("a", false)
	m.addLog("b", true)

	got := strings.Split(m.journalView(4, 80), "\n")
	if len(got) != 4 {
		t.Fatalf("got %d rows, want 4", len(got))
	}
	// Without a terminal lipgloss adds no colour, so the text stays plain.
	if got[0] != "" || got[2] != "a" || got[3] != "b" {
		t.Fatalf("wrong layout: %q", got)
	}
}
