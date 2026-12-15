package smartschool

type Box string

const (
	Inbox  Box = "inbox"
	Outbox Box = "outbox"
	Draft  Box = "draft"
)

func AllBoxes() []Box {
	return []Box{
		Inbox, Outbox, Draft,
	}
}
