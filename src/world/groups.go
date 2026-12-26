package world

type GroupJoined struct{ ID string }

type GroupLeft struct{}

type GroupInvited struct{ Leader string }

type MemberJoined struct{ Name string }
type MemberLeft struct{ Name string }

func (GroupJoined) isEvent()  {}
func (GroupLeft) isEvent()    {}
func (GroupInvited) isEvent() {}
func (MemberJoined) isEvent() {}
func (MemberLeft) isEvent()   {}
