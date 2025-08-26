package events

type Consumer interface {
	Start() error
	BatchStart() error
}

type ReadEvent struct {
	AID int64 // article id
	UID int64 // user id
}
