package request

import "time"

// Request describes an HTTP call, independently of its storage or presentation.
type Request struct {
	URL     URL
	Method  Method
	Headers Headers
	Body    string
}

type Response struct {
	URL        URL
	Status     string
	StatusCode int
	Headers    Headers
	Body       string
	Duration   time.Duration
}
