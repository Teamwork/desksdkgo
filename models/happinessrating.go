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

// HappinessRatingOption is one of the answers a customer can rate a ticket
// with. The IDs are specific to the installation.
type HappinessRatingOption struct {
	BaseEntity
	Name       *string `json:"name,omitempty"`
	Color      *string `json:"color,omitempty"`
	Score      *int    `json:"score,omitempty"`
	Annotation *string `json:"annotation,omitempty"`
}
