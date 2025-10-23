package http

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

func ParseRequest(conn net.Conn) (*HTTPRequest, error) {
	reader := bufio.NewReader(conn)

	// Read request line
	requestLine, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read request line: %v", err)
	}
	requestLine = strings.TrimSpace(requestLine)
	parts := strings.Split(requestLine, " ")
	if len(parts) < 3 {
		return nil, fmt.Errorf("malformed request line: %s", requestLine)
	}

	req := &HTTPRequest{
		Method:   parts[0],
		Path:     parts[1],
		Protocol: parts[2],
		Headers:  make(map[string]string),
	}

	// Read headers
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("failed to read headers: %v", err)
		}

		line = strings.TrimSpace(line)
		if line == "" {
			break
		}

		colonIndex := strings.Index(line, ":")
		if colonIndex == -1 {
			continue
		}

		key := strings.TrimSpace(line[:colonIndex])     // Authorization
		value := strings.TrimSpace(line[colonIndex+1:]) // Bearer ey....
		req.Headers[key] = value
	}

	// Read Body
	if contentLength, ok := req.Headers["Content-Length"]; ok {
		// validate and sanitize the Content-Length sent by the client
		if lenValue, err := strconv.Atoi(contentLength); err == nil && lenValue > 0 {

			body := make([]byte, lenValue)
			// reads the entire TCP stream that is curretly pointing on the starting of the body.
			_, err := io.ReadFull(reader, body)
			if err != nil {
				return nil, fmt.Errorf("failed to read body: %v", err)
			}
			req.Body = string(body)

		}
	}

	return req, nil
}
