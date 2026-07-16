package whatsapp

type State struct {
	Connected bool
	Phone     string
	QR        string
}

var CurrentState = State{}
