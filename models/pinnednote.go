package models

// PinnedNote is a message pinned to the top of a ticket.
type PinnedNote struct {
	BaseEntity
	Thread *EntityRef `json:"thread,omitempty"`
	Ticket *EntityRef `json:"ticket,omitempty"`
}
