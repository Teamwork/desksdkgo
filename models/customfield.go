package models

// CustomField is a ticket custom field definition. A ticket names the values
// set on it under customfields.
type CustomField struct {
	BaseEntity
	AgentLabel    *string `json:"agentLabel,omitempty"`
	CustomerLabel *string `json:"customerLabel,omitempty"`
	Description   *string `json:"description,omitempty"`
	DisplayOrder  *int    `json:"displayOrder,omitempty"`
	// Kind is text, textarea, number, date, dropdown or checkboxes.
	Kind             *string     `json:"kind,omitempty"`
	CustomerRequired *bool       `json:"customerRequired,omitempty"`
	AgentRequired    *bool       `json:"agentRequired,omitempty"`
	AddToNewInboxes  *bool       `json:"addToNewInboxes,omitempty"`
	Enabled          *bool       `json:"enabled,omitempty"`
	Options          []EntityRef `json:"options,omitempty"`
	Apps             []EntityRef `json:"apps,omitempty"`
}
