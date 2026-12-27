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

type Link interface {
	Send(world.Request)
	Events() <-chan world.Event
	Close() error
}

const subscriberQueue = 256

type message struct {
	Kind string
	Data []byte
}

type Bridge struct {
	link Link

	mu    sync.Mutex
	state world.State
	subs  map[chan message]struct{}
}

func New(link Link) *Bridge {
	return &Bridge{
		link:  link,
		state: *world.NewState(nil),
		subs:  map[chan message]struct{}{},
	}
}

func (b *Bridge) subscribe() (<-chan message, func()) {
	ch := make(chan message, subscriberQueue)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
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
	}

	b.mu.Lock()
	b.state.Apply(ev)
	b.mu.Unlock()
	b.publish("state", b.snapshot())

	switch ev.(type) {
	case world.RoomChanged:
		b.link.Send(world.Request{Name: "LOOK"})
	case world.ItemUsed:
		b.link.Send(world.Request{Name: "INVENTORY", Silent: true})
		b.link.Send(world.Request{Name: "STATUS", Silent: true})
	}
}

func (b *Bridge) Run() {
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
