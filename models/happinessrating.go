package models

// HappinessRating is a customer's satisfaction rating of a ticket. The option
// names the rating chosen.
type HappinessRating struct {
	BaseEntity
	Comment               *string    `json:"comment,omitempty"`
	DeletedReason         *string    `json:"deletedReason,omitempty"`
	Ticket                *EntityRef `json:"ticket,omitempty"`
	HappinessRatingOption *EntityRef `json:"happinessratingoption,omitempty"`
}
