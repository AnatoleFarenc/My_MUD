package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxLineBytes     = 1024
	MaxUsernameRunes = 42
	Greeting         = "OK hello proto=1\n"
)

// ProtoError represents an RFC 42TAP error response ("ERR <code> <message>").
type ProtoError struct {
	Code    int
	Message string
}

func (e *ProtoError) Error() string {
	return fmt.Sprintf("ERR %03d %s", e.Code, e.Message)
}

func (e *ProtoError) Line() string {
	return e.Error() + "\n"
}

// Standard RFC 42TAP error codes (section 8.2) and input validation errors.
var (
	ErrNameInUse          = &ProtoError{201, "NAME_IN_USE"}
	ErrNoExit             = &ProtoError{301, "NO_EXIT"}
	ErrBadRequest         = &ProtoError{400, "BAD_REQUEST"}
	ErrInvalidCommand     = &ProtoError{400, "INVALID_COMMAND"}
	ErrInvalidUTF8        = &ProtoError{400, "INVALID_UTF8"}
	ErrControlChar        = &ProtoError{400, "CONTROL_CHAR_NOT_ALLOWED"}
	ErrLineTooLong        = &ProtoError{400, "LINE_TOO_LONG"}
	ErrInvalidUsername    = &ProtoError{400, "INVALID_USERNAME"}
	ErrNotAuthenticated   = &ProtoError{400, "NOT_AUTHENTICATED"}
	ErrAlreadyAuth        = &ProtoError{400, "ALREADY_AUTHENTICATED"}
	ErrNotInGroup         = &ProtoError{401, "NOT_IN_GROUP"}
	ErrAlreadyInGroup     = &ProtoError{402, "ALREADY_IN_GROUP"}
	ErrNotInvited         = &ProtoError{403, "NOT_INVITED"}
	ErrPlayerNotFound     = &ProtoError{404, "PLAYER_NOT_FOUND"}
	ErrGroupNotFound      = &ProtoError{404, "GROUP_NOT_FOUND"}
	ErrItemNotFound       = &ProtoError{404, "ITEM_NOT_FOUND"}
	ErrItemNotInInventory = &ProtoError{404, "ITEM_NOT_IN_INVENTORY"}
	ErrNPCNotFound        = &ProtoError{404, "NPC_NOT_FOUND"}
	ErrNPCNotHostile      = &ProtoError{405, "NPC_NOT_HOSTILE"}
	ErrNoQuestAvailable   = &ProtoError{406, "NO_QUEST_AVAILABLE"}
	ErrTooFar             = &ProtoError{407, "TOO_FAR"}
	ErrItemNotUsable      = &ProtoError{408, "ITEM_NOT_USABLE"}
	ErrRateLimited        = &ProtoError{429, "RATE_LIMITED"}
)

// Command is a parsed client request line.
type Command struct {
	Name string
	Args string
}

// RoomInfo matches the "room" object in RFC 5.1.2 (LOOK).
type RoomInfo struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
}

// LookData matches the full JSON payload in RFC 5.1.2 (LOOK).
type LookData struct {
	Room    RoomInfo `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

// CombatResult matches RFC 5.4.5 (ATTACK).
// RespawnRoom is omitted unless the player died and respawned; DefeatedNPCID is internal for EVT ROOM NPC GONE.
type CombatResult struct {
	AttackerHP    int    `json:"attacker_hp"`
	TargetHP      int    `json:"target_hp"`
	Damage        int    `json:"damage"`
	Status        string `json:"status"`
	RespawnRoom   string `json:"respawn_room,omitempty"`
	DefeatedNPCID string `json:"-"`
}

// StatusData matches RFC 5.4.6 (STATUS).
type StatusData struct {
	HP     int    `json:"hp"`
	MaxHP  int    `json:"max_hp"`
	Status string `json:"status"`
}

// QuestData matches RFC 5.4.7 (QUEST).
type QuestData struct {
	QuestID     string `json:"quest_id"`
	Description string `json:"description"`
	Reward      string `json:"reward"`
	Status      string `json:"status"`
}

// QuestSummary matches one entry of RFC 5.4.8 (QUESTS).
type QuestSummary struct {
	QuestID  string `json:"quest_id"`
	Status   string `json:"status"`
	Progress string `json:"progress,omitempty"`
}

// ParseLine validates and parses one raw RFC 42TAP command line.
func ParseLine(raw string) (Command, *ProtoError) {
	line := strings.TrimSuffix(raw, "\n")
	line = strings.TrimSuffix(line, "\r")

	if len(line) > MaxLineBytes {
		return Command{}, ErrLineTooLong
	}
	if !utf8.ValidString(line) {
		return Command{}, ErrInvalidUTF8
	}
	for _, r := range line {
		if unicode.IsControl(r) {
			return Command{}, ErrControlChar
		}
	}
	if line == "" {
		return Command{}, ErrInvalidCommand
	}

	name, args, _ := strings.Cut(line, " ")
	if !isASCIIAlpha(name) {
		return Command{}, ErrInvalidCommand
	}
	return Command{
		Name: strings.ToUpper(name),
		Args: strings.TrimSpace(args),
	}, nil
}

// ValidateUsername checks that a username is non-empty, valid UTF-8, single-token, bounded, and not reserved.
func ValidateUsername(name string) bool {
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > MaxUsernameRunes {
		return false
	}
	if strings.EqualFold(name, "SERVER") {
		return false
	}
	for _, r := range name {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func isASCIIAlpha(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return true
}

func FormatOK(data string) string {
	if data == "" {
		return "OK\n"
	}
	return "OK " + data + "\n"
}

func FormatOKJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return "OK " + string(b) + "\n", nil
}

func FormatEvt(parts ...string) string {
	return "EVT " + strings.Join(parts, " ") + "\n"
}

// Normalize ensures JSON marshals empty collections as []/{} instead of null.
func (d *LookData) Normalize() {
	if d.Room.Exits == nil {
		d.Room.Exits = map[string]string{}
	}
	if d.Players == nil {
		d.Players = []string{}
	}
	if d.Items == nil {
		d.Items = []string{}
	}
	if d.NPCs == nil {
		d.NPCs = []string{}
	}
}
