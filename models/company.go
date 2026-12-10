package models

// Phone represents a phone number associated with a company
type Phone struct {
	BaseEntity
	Number      *string `json:"number,omitempty"`
	Type        *string `json:"type,omitempty"`
	CountryCode *string `json:"countryCode,omitempty"`
	Extension   *string `json:"extension,omitempty"`
}

// Domain represents a domain associated with a company
// Address is a company's postal address.
type Address struct {
	BaseEntity
	FirstLine  *string `json:"firstLine,omitempty"`
	SecondLine *string `json:"secondLine,omitempty"`
	City       *string `json:"city,omitempty"`
	State      *string `json:"state,omitempty"`
	PostalCode *string `json:"postalCode,omitempty"`
	Country    *string `json:"country,omitempty"`
}

// SocialLink is a company's handle on a social network.
type SocialLink struct {
	BaseEntity
	Source *string `json:"source,omitempty"`
	Handle *string `json:"handle,omitempty"`
}

type Domain struct {
	BaseEntity
	Name            *string `json:"name,omitempty"`
	Project         any     `json:"project"`
	Company         any     `json:"company"`
	ProjectsCompany any     `json:"projects_company"`
}

// Company represents a company in Desk.com
type Company struct {
	BaseEntity
	Name               *string     `json:"name,omitempty"`
	Description        *string     `json:"description,omitempty"`
	Details            *string     `json:"details,omitempty"`
	Industry           *string     `json:"industry,omitempty"`
	Website            *string     `json:"website,omitempty"`
	Permission         *string     `json:"permission,omitempty"`
	Kind               *string     `json:"kind,omitempty"`
	Domains            []EntityRef `json:"domains,omitempty"`
	Note               *string     `json:"note,omitempty"`
	Email              *string     `json:"email,omitempty"`
	AvatarPath         *string     `json:"avatarPath,omitempty"`
	CustomersCount     *int        `json:"customersCount,omitempty"`
	TicketsCount       *int        `json:"ticketsCount,omitempty"`
	UnreadTicketsCount *int        `json:"unreadTicketsCount,omitempty"`
	Address            *EntityRef  `json:"address,omitempty"`
	Phones             []EntityRef `json:"phones,omitempty"`
	SocialLinks        []EntityRef `json:"sociallinks,omitempty"`
	Customers          []EntityRef `json:"customers,omitempty"`
	PMCompany          *EntityRef  `json:"pmcompany,omitempty"`
}

// CompaniesResponse represents the response for a list of companies
type CompaniesResponse struct {
	Companies  []Company    `json:"companies"`
	Included   IncludedData `json:"included"`
	Pagination Pagination   `json:"pagination"`
	Meta       Meta         `json:"meta"`
}

// CompanyResponse represents the response for a single company
type CompanyResponse struct {
	Company  Company      `json:"company"`
	Included IncludedData `json:"included"`
}
