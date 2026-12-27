package gui

import (
	"encoding/json"
	"sync"

	"tap/src/world"
)

type Link interface {
	Send(world.Request)
	Event() <-chan world.Event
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
