package client

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// maxErrorBodyInMessage caps how much of a response body Error() repeats. The
// whole body stays on HTTPError.Body; the cap only keeps an unexpectedly large
// one (an HTML error page from a proxy, say) out of every log line and message
// that formats the error.
const maxErrorBodyInMessage = 2048

// HTTPError is returned for any response whose status the called method does
// not accept. It carries the status and the body the API answered with, which
// is where the API says what it rejected and why.
//
// Callers that need the status should use errors.As rather than parsing the
// message:
//
//	var httpErr *client.HTTPError
//	if errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusNotFound {
//		// …
//	}
type HTTPError struct {
	// StatusCode is the HTTP status the API answered with.
	StatusCode int
	// Method and URL identify the request that failed.
	Method string
	URL    string
	// Body is the response body as received, unmodified.
	Body []byte
	// Header is the response header. A 429 carries the rate limit here, as
	// X-Rate-Limit-Limit, X-Rate-Limit-Remaining and X-Rate-Limit-Reset (the
	// window in seconds). Error() does not repeat it.
	Header http.Header
}

// Error reports the status and, when there is one, the response body. The
// message starts "unexpected status code: <status>", which is what this
// package returned before the type existed, so code that matched that text
// keeps working.
func (e *HTTPError) Error() string {
	body := strings.TrimSpace(string(e.Body))
	if body == "" {
		return fmt.Sprintf("unexpected status code: %d", e.StatusCode)
	}
	if len(body) > maxErrorBodyInMessage {
		body = body[:maxErrorBodyInMessage] + "… (truncated)"
	}
	return fmt.Sprintf("unexpected status code: %d, body: %s", e.StatusCode, body)
}

// newHTTPError builds an HTTPError from a response, reading what is left of
// its body. A body that cannot be read leaves Body holding whatever arrived.
func newHTTPError(req *http.Request, resp *http.Response) *HTTPError {
	body, _ := io.ReadAll(resp.Body)
	return httpErrorWithBody(req, resp, body)
}

// httpErrorWithBody builds an HTTPError from a response whose body the caller
// has already read.
func httpErrorWithBody(req *http.Request, resp *http.Response, body []byte) *HTTPError {
	err := &HTTPError{StatusCode: resp.StatusCode, Body: body, Header: resp.Header}
	if req != nil {
		err.Method = req.Method
		if req.URL != nil {
			err.URL = req.URL.String()
		}
	}
	return err
}
