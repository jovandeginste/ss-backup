package main

type Box string

const (
	Inbox  Box = "inbox"
	Outbox Box = "outbox"
	Trash  Box = "trash"
	Draft  Box = "draft"
)

func AllBoxes() []Box {
	return []Box{
		Inbox, Outbox, Trash, Draft,
	}
}
