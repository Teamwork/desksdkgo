package models

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestIncludedDataKeepsEverySideloadSection decodes one record into each
// section the get endpoints can sideload and checks it survives a round trip.
// A section IncludedData did not declare used to be dropped on decode, so a
// caller that asked for files read the empty answer as "no files".
func TestIncludedDataKeepsEverySideloadSection(t *testing.T) {
	sections := []string{
		"addresses", "companies", "contacts", "customers", "customfields", "domains", "files",
		"happinessratings", "helpdoctemplates", "inboxaliases", "inboxcnames", "inboxemailrefs",
		"inboxes", "messages", "phones", "pinnednotes", "slas", "sociallinks", "tags",
		"ticketactivities", "ticketpriorities", "ticketsources", "ticketstatuses", "tickettypes",
		"timelogs", "users",
	}
	for _, section := range sections {
		t.Run(section, func(t *testing.T) {
			var included IncludedData
			body := `{"` + section + `":[{"id":777}]}`
			if err := json.Unmarshal([]byte(body), &included); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(included)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(encoded), `"`+section+`":[{`) || !strings.Contains(string(encoded), `"id":777`) {
				t.Errorf("included.%s did not survive a round trip: %s", section, encoded)
			}
		})
	}
}

// TestTicketDecodesTheAttributesTheAPIReturns pins a representative body from
// the ticket endpoint: each attribute lands in its field.
func TestTicketDecodesTheAttributesTheAPIReturns(t *testing.T) {
	body := `{"id":123,"subject":"Printer on fire","company":{"id":777,"type":"companies"},` +
		`"customfields":[{"id":1,"type":"customfieldvalues"}],"followers":[{"id":12345,"type":"users"}],` +
		`"sla":{"id":5,"type":"slas"},"slaBreachedAt":"2026-08-03T14:30:00Z","summary":"Paper jam",` +
		`"similarity_score":0.5,"inaccessibleChildTickets":true,"deletedAt":"2026-08-04T09:00:00Z"}`

	var ticket Ticket
	if err := json.Unmarshal([]byte(body), &ticket); err != nil {
		t.Fatal(err)
	}
	switch {
	case ticket.Company == nil || ticket.Company.ID != 777:
		t.Errorf("company: %+v", ticket.Company)
	case len(ticket.CustomFields) != 1, len(ticket.Followers) != 1:
		t.Errorf("customfields %+v, followers %+v", ticket.CustomFields, ticket.Followers)
	case ticket.SLA == nil || ticket.SLABreachedAt == nil:
		t.Errorf("sla %+v, slaBreachedAt %v", ticket.SLA, ticket.SLABreachedAt)
	case ticket.Summary == nil || *ticket.Summary != "Paper jam":
		t.Errorf("summary: %v", ticket.Summary)
	case ticket.SimilarityScore == nil || ticket.InaccessibleChildTickets == nil:
		t.Errorf("similarity_score %v, inaccessibleChildTickets %v", ticket.SimilarityScore, ticket.InaccessibleChildTickets)
	case ticket.DeletedAt == nil:
		t.Error("deletedAt was dropped")
	}
}

// TestFileLeavesOutStorageCredentials pins that the file model never carries
// the signed key the API mints for downloading a file, nor its storage path.
func TestFileLeavesOutStorageCredentials(t *testing.T) {
	for _, name := range []string{"proxyKey", "s3Path"} {
		for i := range reflect.TypeOf(File{}).NumField() {
			tag := reflect.TypeOf(File{}).Field(i).Tag.Get("json")
			if strings.Split(tag, ",")[0] == name {
				t.Errorf("File declares %s", name)
			}
		}
	}
}
