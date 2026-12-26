package c09

type Rope struct {
	Guard   string
	Blocked bool
}

func MayStart(up, down Rope) bool {
	return !up.Blocked && !down.Blocked
}
