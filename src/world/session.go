package world

type SessionEnded struct{}

func (SessionEnded) isEvent() {}

type WalkUnsupported struct{}

func (WalkUnsupported) isEvent() {}
