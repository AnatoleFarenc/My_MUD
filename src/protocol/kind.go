package protocol

type Kind int

const (
	KindOK Kind = iota + 1
	KindErr
	KindEvt
)

func (k Kind) String() string {
	switch k {
	case KindOK:
		return "OK"
	case KindErr:
		return "ERR"
	case KindEvt:
		return "EVT"
	}
	return "UNKNOWN"
}
