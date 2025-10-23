package http




// raw request

// POST /api/login HTTP/1.1
// Host: localhost:8080
// User-Agent: curl/8.0.1
// Accept: */*
// Content-Length: 29
// Content-Type: application/x-www-form-urlencoded

// username=ayush&password=1234



type HTTPRequest struct {
	Method   string
	Path     string
	Protocol string
	Headers  map[string]string
	Body     string
}