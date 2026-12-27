package gui

import "testing"

func TestSlowBrowserIsDropped(t *testing.T) {
	b := New(nil)
	ch, unsubscribe := b.subscribe()
	defer unsubscribe()

	for range subscriberQueue + 1 {
		b.publish("log", "x")
	}
	n := 0
	for range ch { // publish closed the channel when it was full
		n++
	}
	if n != subscriberQueue {
		t.Fatalf("got %d queued messages, want %d", n, subscriberQueue)
	}
}
