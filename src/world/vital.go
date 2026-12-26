package world

type VitalsUpdated struct {
	HP, MaxHP int
	Condition string
}

type HPChanged struct {
	HP        int
	Condition string
}

type OnlineCounted struct{ N int }

func (VitalsUpdated) isEvent() {}
func (HPChanged) isEvent()     {}
func (OnlineCounted) isEvent() {}
