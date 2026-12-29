package gui

import (
	"encoding/json"
	"sync"
	"time"

	"tap/src/world"
)

const (
	statusEvery     = 2 * time.Second
	combatCondition = "combat"
)

const subscriberQueue = 256

var folllowUps = map[string][]string{
	"TAKE": {"LOOK", "INVENTORY"},
	"DROP": {"LOOK", "INVENTORY"},
}

type Link interface {
	Send(world.Request)
	Events() <-chan world.Event
	Close() error
}

type message struct {
	Kind string
	Data []byte
}

type Scene interface {
	Collider() world.Collider
	Start() []world.Event
	Frame(cols, rows int, state *world.State) string
	EnterRoom(roomID, entry string) []world.Event
}

type Bridge struct {
	link  Link
	mu    sync.Mutex
	state *world.State
	subs  map[chan message]struct{}
	self  string
	scene Scene
	over  *message
}

func New(link Link) *Bridge {
	return &Bridge{
		link:  link,
		state: world.NewState(nil),
		subs:  map[chan message]struct{}{},
	}
}

func (b *Bridge) subscribe() (<-chan message, func()) {
	ch := make(chan message, subscriberQueue)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	if b.over != nil {
		ch <- *b.over
	}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
		b.mu.Unlock()
	}
}

func (b *Bridge) publish(kind string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	msg := message{Kind: kind, Data: data}
	b.mu.Lock()
	defer b.mu.Unlock()
	if kind == "ended" && b.over == nil {
		b.over = &msg
	}
	for ch := range b.subs {
		select {
		case ch <- msg:
		default:
			delete(b.subs, ch)
			close(ch)
		}
	}
}

func (b *Bridge) handle(ev world.Event) {
	switch e := ev.(type) {
	case world.Notice:
		b.publish("log", logLine{Text: e.Text, Error: e.Error})
		return
	case world.Chat:
		b.publish("chat", chatLine{Scope: e.Scope, From: e.From, Text: e.Text})
		return
	case world.SessionEnded:
		b.publish("ended", "bye")
		return
	case world.Dialogue:
		b.publish("dialogue", e)
		return
	}

	b.mu.Lock()
	b.state.Apply(ev)
	var arrived *world.Request
	if id, ok := world.RoomOf(ev); ok && b.scene != nil {
		evs := b.scene.EnterRoom(id, b.state.Entry)
		for _, e := range evs {
			b.state.Apply(e)
		}
		if len(evs) > 0 {
			here := b.state.WalkHere()
			arrived = &here
		}
	}
	b.mu.Unlock()
	b.publish("state", b.snapshot())

	switch ev.(type) {
	case world.RoomChanged:
		b.link.Send(world.Request{Name: "LOOK"})
	case world.ItemUsed:
		b.link.Send(world.Request{Name: "INVENTORY", Silent: true})
		b.link.Send(world.Request{Name: "STATUS", Silent: true})
	}
	if arrived != nil {
		b.link.Send(*arrived)
	}
}

func (b *Bridge) Run() {
	if b.scene != nil {
		b.mu.Lock()
		first := b.state.WalkHere()
		b.mu.Unlock()
		b.link.Send(first)
	}
	for _, name := range []string{"LOOK", "INVENTORY", "STATUS", "WHO"} {
		b.link.Send(world.Request{Name: name})
	}
	tick := time.NewTicker(statusEvery)
	defer tick.Stop()
	for {
		select {
		case ev, ok := <-b.link.Events():
			if !ok {
				b.publish("ended", "connection closed")
				return
			}
			b.handle(ev)
		case <-tick.C:
			if b.inCombat() {
				b.link.Send(world.Request{Name: "STATUS", Silent: true})
			}
		}
	}
}

func (b *Bridge) inCombat() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state.Condition == combatCondition
}

func (b *Bridge) send(r world.Request) {
	b.link.Send(r)
	for _, name := range folllowUps[r.Name] {
		b.link.Send(world.Request{Name: name, Silent: true})
	}
}

func (b *Bridge) WithSelf(name string) *Bridge {
	b.self = name
	return b
}

func (b *Bridge) WithScene(s Scene) *Bridge {
	b.scene = s
	b.state = world.NewState(s.Collider())
	for _, ev := range s.Start() {
		b.state.Apply(ev)
	}
	return b
}
