package world

type VitalsUpdated struct {
	HP, MaxHP int
	Condition string
}

type OnlineCounted struct{ N int }

func (VitalsUpdated) isEvent() {}
func (OnlineCounted) isEvent() {}
