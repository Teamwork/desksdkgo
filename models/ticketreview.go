package models

// TicketReview is a review requested on a ticket and its status.
type TicketReview struct {
	BaseEntity
	Status *string    `json:"status,omitempty"`
	Ticket *EntityRef `json:"ticket,omitempty"`
}
