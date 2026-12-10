package models

// Common pagination structure used across responses
type Pagination struct {
	Records      int  `json:"records"`
	PageSize     int  `json:"pageSize"`
	Pages        int  `json:"pages"`
	Page         int  `json:"page"`
	HasMorePages bool `json:"hasMorePages"`
}

// Common page metadata structure
type PageMeta struct {
	Count      int  `json:"count"`
	PageSize   int  `json:"pageSize"`
	PageOffset int  `json:"pageOffset"`
	Pages      int  `json:"pages"`
	HasMore    bool `json:"hasMore"`
}

// Common included data structure
type IncludedData struct {
	Companies              []Company               `json:"companies"`
	Contacts               []Contact               `json:"contacts"`
	Customers              []Customer              `json:"customers"`
	Domains                []Domain                `json:"domains"`
	Inboxes                []Inbox                 `json:"inboxes"`
	Messages               []Message               `json:"messages"`
	SLACustomers           []SLACustomer           `json:"slacustomers"`
	SLACompanies           []SLACompany            `json:"slacompanies"`
	SLAInboxes             []SLAInbox              `json:"slainboxes"`
	SLANotifications       []SLANotification       `json:"slanotifications"`
	SLAPriorities          []SLATicketPriority     `json:"slaticketpriorities"`
	SLATags                []SLATag                `json:"slatags"`
	Tags                   []Tag                   `json:"tags"`
	Ticketactivities       []TicketActivity        `json:"ticketactivities"`
	Ticketsources          []TicketSource          `json:"ticketsources"`
	Ticketstatuses         []TicketStatus          `json:"ticketstatuses"`
	Tickettypes            []TicketType            `json:"tickettypes"`
	Timelogs               []TimeLog               `json:"timelogs"`
	Users                  []User                  `json:"users"`
	Addresses              []Address               `json:"addresses"`
	CustomFields           []CustomField           `json:"customfields"`
	Files                  []File                  `json:"files"`
	HappinessRatings       []HappinessRating       `json:"happinessratings"`
	HelpDocTemplates       []HelpDocTemplate       `json:"helpdoctemplates"`
	InboxAliases           []InboxAlias            `json:"inboxaliases"`
	InboxCnames            []InboxCnameRecord      `json:"inboxcnames"`
	InboxEmailRefs         []InboxEmailRef         `json:"inboxemailrefs"`
	Phones                 []Phone                 `json:"phones"`
	PinnedNotes            []PinnedNote            `json:"pinnednotes"`
	SLAs                   []SLA                   `json:"slas"`
	SocialLinks            []SocialLink            `json:"sociallinks"`
	TicketPriorities       []TicketPriority        `json:"ticketpriorities"`
	BusinessHours          []BusinessHour          `json:"businesshours"`
	HappinessRatingOptions []HappinessRatingOption `json:"happinessratingoptions"`
	SLATickets             []SLATicket             `json:"slatickets"`
	TicketReviews          []TicketReview          `json:"ticketreviews"`
	Tickets                []Ticket                `json:"tickets"`
}

// Common meta structure
type Meta struct {
	Page PageMeta `json:"page"`
}
