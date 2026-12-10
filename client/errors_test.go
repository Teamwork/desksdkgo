package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/teamwork/desksdkgo/models"
)

// errorBody is what the API answers a rejected request with: the reason is in
// the body, and nowhere else.
const errorBody = `{"errors":[{"detail":"fields: unknown column"}]}`

// TestHTTPErrorCarriesStatusAndBody drives every method that checks a status
// against a failing response. Get, List and Search used to return the status
// alone, which left a caller with "unexpected status code: 500" and nothing to
// say what the API objected to.
func TestHTTPErrorCarriesStatusAndBody(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		method string
		path   string
		call   func(*Client) error
	}{{
		name: "Get", method: http.MethodGet, path: "/tags/12345.json",
		call: func(c *Client) error { _, err := c.Tags.Get(ctx, 12345, url.Values{}); return err },
	}, {
		name: "List", method: http.MethodGet, path: "/tags.json",
		call: func(c *Client) error { _, err := c.Tags.List(ctx, url.Values{}); return err },
	}, {
		name: "Create", method: http.MethodPost, path: "/tags.json",
		call: func(c *Client) error { _, err := c.Tags.Create(ctx, &models.TagResponse{}); return err },
	}, {
		name: "Update", method: http.MethodPut, path: "/tags/12345.json",
		call: func(c *Client) error { _, err := c.Tags.Update(ctx, 12345, &models.TagResponse{}); return err },
	}, {
		name: "Tickets.Search", method: http.MethodGet, path: "/search/tickets.json",
		call: func(c *Client) error { _, err := c.Tickets.Search(ctx, &models.SearchTicketsFilter{}); return err },
	}, {
		name: "Tickets.LinkTask", method: http.MethodPost, path: "/tickets/123/tasks/456.json",
		call: func(c *Client) error { return c.Tickets.LinkTask(ctx, 123, 456) },
	}, {
		name: "Messages.CreateForTicket", method: http.MethodPost, path: "/tickets/123/messages.json",
		call: func(c *Client) error {
			_, err := c.Messages.CreateForTicket(ctx, 123, &models.MessageResponse{})
			return err
		},
	}, {
		name: "HelpDocArticles.Search", method: http.MethodGet, path: "/search/helpdocs.json",
		call: func(c *Client) error {
			_, err := c.HelpDocArticles.Search(ctx, &models.SearchHelpdocsFilter{})
			return err
		},
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := NewMockRoundTripper()
			transport.AddResponse(tt.method, tt.path, http.StatusInternalServerError, errorBody)
			c := NewClient("https://example.com", WithHTTPClient(&http.Client{Transport: transport}))

			err := tt.call(c)

			var httpErr *HTTPError
			if !errors.As(err, &httpErr) {
				t.Fatalf("expected an *HTTPError, got %T: %v", err, err)
			}
			if httpErr.StatusCode != http.StatusInternalServerError {
				t.Errorf("expected status 500, got %d", httpErr.StatusCode)
			}
			if string(httpErr.Body) != errorBody {
				t.Errorf("expected the response body, got %q", httpErr.Body)
			}
			if httpErr.Method != tt.method || !strings.Contains(httpErr.URL, tt.path) {
				t.Errorf("expected %s %s, got %s %s", tt.method, tt.path, httpErr.Method, httpErr.URL)
			}
			want := "unexpected status code: 500, body: " + errorBody
			if err.Error() != want {
				t.Errorf("expected message %q, got %q", want, err.Error())
			}
		})
	}
}

// TestHTTPErrorCarriesHeader checks that a 429 keeps its rate-limit headers,
// which are the only place the API says how long to wait.
func TestHTTPErrorCarriesHeader(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Rate-Limit-Limit", "100")
		w.Header().Set("X-Rate-Limit-Remaining", "0")
		w.Header().Set("X-Rate-Limit-Reset", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte("Too Many Requests"))
	}))
	defer server.Close()

	c := NewClient(server.URL, WithHTTPClient(server.Client()))
	_, err := c.Tags.List(context.Background(), url.Values{})

	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an *HTTPError, got %T: %v", err, err)
	}
	if httpErr.StatusCode != http.StatusTooManyRequests {
		t.Errorf("expected status 429, got %d", httpErr.StatusCode)
	}
	if got := httpErr.Header.Get("X-Rate-Limit-Reset"); got != "60" {
		t.Errorf("expected X-Rate-Limit-Reset 60, got %q", got)
	}
	if strings.Contains(err.Error(), "X-Rate-Limit") {
		t.Errorf("the message should not repeat headers, got %q", err.Error())
	}
}

// TestHTTPErrorMessage pins the message format, which callers parsed before
// the type existed, and the cap on how much of a body it repeats.
func TestHTTPErrorMessage(t *testing.T) {
	long := strings.Repeat("x", maxErrorBodyInMessage+10)
	tests := []struct {
		name string
		err  *HTTPError
		want string
	}{
		{"no body", &HTTPError{StatusCode: 404}, "unexpected status code: 404"},
		{"blank body", &HTTPError{StatusCode: 404, Body: []byte(" \n")}, "unexpected status code: 404"},
		{"body", &HTTPError{StatusCode: 400, Body: []byte(errorBody)}, "unexpected status code: 400, body: " + errorBody},
		{
			"long body", &HTTPError{StatusCode: 502, Body: []byte(long)},
			"unexpected status code: 502, body: " + long[:maxErrorBodyInMessage] + "… (truncated)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}

	// Wrapping must not hide the type.
	wrapped := fmt.Errorf("getting ticket: %w", &HTTPError{StatusCode: 403})
	var httpErr *HTTPError
	if !errors.As(wrapped, &httpErr) || httpErr.StatusCode != http.StatusForbidden {
		t.Errorf("expected errors.As to find the status through a wrap, got %v", wrapped)
	}
}
