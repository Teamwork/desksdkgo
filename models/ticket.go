package models

import "time"

// Ticket related types
// Ticket is a Desk ticket as the ticket endpoints return it.
//
// Build an update body with only the fields to change. A ticket decoded from a
// response and sent back to Tickets.Update carries every attribute as it was
// read, and the update applies them: customfields replaces the ticket's custom
// field values, and followers adds each listed user who is no longer
// following. A change made by someone else between the read and the update is
// undone.
type Ticket struct {
	BaseEntity
	Activities            []EntityRef `json:"activities,omitempty"`
	Agent                 *EntityRef  `json:"agent,omitempty"`
	BCC                   []string    `json:"bcc,omitempty"`
	Body                  *string     `json:"message,omitempty"`
	CC                    []string    `json:"cc,omitempty"`
	Contact               *EntityRef  `json:"contact,omitempty"`
	Customer              *EntityRef  `json:"customer,omitempty"`
	Files                 []EntityRef `json:"files,omitempty"`
	HappinessSurveySentAt *time.Time  `json:"happinessSurveySentAt"`
	ImagesHidden          *bool       `json:"imagesHidden,omitempty"`
	Inbox                 *EntityRef  `json:"inbox,omitempty"`
	IsRead                *bool       `json:"isRead,omitempty"`
	MessageCount          *int        `json:"messageCount,omitempty"`
	Messages              []EntityRef `json:"messages,omitempty"`
	NotifyCustomer        *bool       `json:"notifyCustomer,omitempty"`
	OriginalRecipient     *string     `json:"originalRecipient,omitempty"`
	PreviewText           *string     `json:"previewText,omitempty"`
	Priority              *EntityRef  `json:"priority,omitempty"`
	Readonly              *bool       `json:"readonly,omitempty"`
	ResolutionTimeMins    *int        `json:"resolutionTimeMins,omitempty"`
	ResponseTimeMins      *int        `json:"responseTimeMins,omitempty"`
	Source                *EntityRef  `json:"source,omitempty"`
	SpamRules             any         `json:"spam_rules"`
	SpamScore             *float64    `json:"spam_score,omitempty"`
	Status                *EntityRef  `json:"status,omitempty"`
	Subject               *string     `json:"subject,omitempty"`
	Suggestions           struct{}    `json:"suggestions"`
	Tags                  []EntityRef `json:"tags,omitempty"`
	Tasks                 []Task      `json:"tasks,omitempty"`
	Timelogs              []EntityRef `json:"timelogs,omitempty"`
	Type                  *EntityRef  `json:"type,omitempty"`

	// The attributes below are returned by the ticket endpoints alongside the
	// ones above. An EntityRef names the related record by ID and type; the
	// record itself is sideloaded under included when the request names it.
	ArchivedAt               *time.Time  `json:"archivedAt,omitempty"`
	BusinessHour             *EntityRef  `json:"businesshours,omitempty"`
	Children                 []EntityRef `json:"children,omitempty"`
	Company                  *EntityRef  `json:"company,omitempty"`
	CompanyCustomers         []EntityRef `json:"companycustomers,omitempty"`
	CustomFields             []EntityRef `json:"customfields,omitempty"`
	Followers                []EntityRef `json:"followers,omitempty"`
	HappinessRating          *EntityRef  `json:"happinessRating,omitempty"`
	InaccessibleChildTickets *bool       `json:"inaccessibleChildTickets,omitempty"`
	InstallationID           *int        `json:"installationid,omitempty"`
	MergedTickets            []EntityRef `json:"mergedTickets,omitempty"`
	Parent                   *EntityRef  `json:"parent,omitempty"`
	PinnedNotes              []EntityRef `json:"pinnednotes,omitempty"`
	Project                  *EntityRef  `json:"project,omitempty"`
	Review                   *EntityRef  `json:"review,omitempty"`
	ReviewComments           []EntityRef `json:"reviewcomments,omitempty"`
	ScheduledEmail           *EntityRef  `json:"scheduledEmail,omitempty"`
	SharedWith               []EntityRef `json:"sharedWith,omitempty"`
	SimilarityScore          *float64    `json:"similarity_score,omitempty"`
	SLA                      *EntityRef  `json:"sla,omitempty"`
	SLABreachedAt            *time.Time  `json:"slaBreachedAt,omitempty"`
	SLATickets               []EntityRef `json:"slatickets,omitempty"`
	SolvedBy                 *EntityRef  `json:"solvedBy,omitempty"`
	Summary                  *string     `json:"summary,omitempty"`
	ThreadEmailRefs          []EntityRef `json:"threademailrefs,omitempty"`
	Trend                    *EntityRef  `json:"trend,omitempty"`
	TrendRationale           *string     `json:"trendRationale,omitempty"`
	Trigger                  *EntityRef  `json:"trigger,omitempty"`
}

// Response types for tickets
type TicketsResponse struct {
	Tickets    []Ticket     `json:"tickets"`
	Included   IncludedData `json:"included"`
	Pagination Pagination   `json:"pagination"`
	Meta       Meta         `json:"meta"`
}

type TicketResponse struct {
	Ticket   Ticket       `json:"ticket"`
	Included IncludedData `json:"included"`
}

type CustomFieldsSearch []CustomFieldSearch

type CustomFieldSearch struct {
	ID        int64   `qs:"id"`
	Value     string  `qs:"value"`
	Values    []int64 `qs:"values"`
	Operation string  `qs:"operation"`
}

type Task struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
	Meta struct {
		Completed bool `json:"completed"`
		Project   struct {
			ID   int    `json:"id"`
			Type string `json:"type"`
		} `json:"project"`
		StateChanged bool `json:"stateChanged"`
		Status       any  `json:"status"` // Can be a name ("completed") or a status id (3)
		Task         struct {
			Completed    bool   `json:"completed"`
			ID           int    `json:"id"`
			StateChanged bool   `json:"stateChanged"`
			Status       any    `json:"status"` // Can be a name ("completed") or a status id (3)
			Type         string `json:"type"`
		} `json:"task"`
	} `json:"meta"`
}

type SearchTicketsFilter struct {
	Agents                []int64            `qs:"agents"`
	Companies             []int64            `qs:"companies"`
	Customers             []int64            `qs:"customers"`
	CustomFields          CustomFieldsSearch `qs:"customfields"`
	EndDate               *time.Time         `qs:"endDate,omitempty"`
	Exact                 bool               `qs:"exact"`
	ExcludeInboxes        []int64            `qs:"excludeInboxes"`
	ExcludeTags           []int64            `qs:"excludeTags"`
	ExcludeWorkEmails     bool               `qs:"excludeWorkEmails"`
	Filter                string             `qs:"filter"`
	HelpdocSites          []int64            `qs:"helpdocSites"`
	Inboxes               []int64            `qs:"inboxes"`
	IncludeArchivedAgents bool               `qs:"includeArchivedAgents"`
	LastUpdated           *time.Time         `qs:"lastUpdated,omitempty"`
	OmitMerged            bool               `qs:"omitMerged"`
	OnlyUntagged          bool               `qs:"onlyUntagged"`
	OnlyWithAttachment    bool               `qs:"onlyWithAttachment"`
	Priorities            []int64            `qs:"priorities"`
	ProjectID             *int64             `qs:"project,omitempty"`
	RequireAllTags        bool               `qs:"tagRequireAll"`
	Search                string             `qs:"search"`
	Sources               []int64            `qs:"sources"`
	StartDate             *time.Time         `qs:"startDate,omitempty"`
	Statuses              []int64            `qs:"statuses"`
	SubjectKeywords       []string           `qs:"subjectKeywords"`
	Tags                  []int64            `qs:"tags"`
	TaskID                int64              `qs:"task"`
	TaskStatuses          []string           `qs:"taskStatuses"`
	Teams                 []int64            `qs:"teams"`
	TicketID              *int64             `qs:"ticket,omitempty"`
	TimeRange             string             `qs:"timeRange"`
	TWCompanyIDs          []int64            `qs:"twCompanyIds"`
	Types                 []int64            `qs:"types"`
	Unassigned            bool               `qs:"unassigned"`
}
