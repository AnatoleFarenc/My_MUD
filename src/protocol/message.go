package protocol

type EventType string

const (
	EventRoom   EventType = "ROOM"
	EventGlobal EventType = "GLOBAL"
	EventGroup  EventType = "GROUP"
	EventStats  EventType = "STATS"
)

var eventName = map[EventType][]string{
	EventRoom:   {"PRESENCE", "CHAT", "POS", "ITEM", "NPC"},
	EventGlobal: {"CHAT"},
	EventGroup:  {"INVITE", "JOIN", "LEAVE", "CHAT"},
	EventStats:  {},
}

type Message interface{ isMessage() }

type OKMsg struct{ Data string }
type ErrMsg struct {
	Code int
	Text string
}
type EvtMsg struct {
	Type EventType
	Name string
	Args string
}

func (OKMsg) isMessage()  {}
func (ErrMsg) isMessage() {}
func (EvtMsg) isMessage() {}
