package http

import (
	"fmt"
	"time"
)

func HandleResponse(content string) (*HTTPResponse) {
	var statusCode int
	var statusText string
	var body string
	var contentType string

	// type of response
	if content == "" {
		statusCode = 500
		statusText = "Internal Server Error"
		body = statusText
		contentType = "text/plain; charset=utf-8"
	} else {
		statusCode = 200
		statusText = "OK"
		body = content

		// basic JSON check
		if len(content) > 0 && (content[0] == '{' || content[0] == '[') {
			contentType = "application/json"
		} else {
			contentType = "text/plain; charset=utf-8"
		}
	}

	headers := map[string]string{
		"Date":           time.Now().UTC().Format(time.RFC1123),
		"Content-Type":   contentType,
		"Content-Length": fmt.Sprintf("%d", len(body)),
		"Connection":     "close",
	}

	return &HTTPResponse{
		StatusCode: statusCode,
		StatusText: statusText,
		Headers:    headers,
		Body:       body,
	}
}




// helper for converting response object
func (r *HTTPResponse) String() string {
	statusLine := fmt.Sprintf("HTTP/1.1 %d %s\r\n", r.StatusCode, r.StatusText)
	headers := ""
	for k, v := range r.Headers {
		headers += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	return statusLine + headers + "\r\n" + r.Body
}
