package requestcurl

import (
	"errors"
	"net/url"
	"testing"
)

func TestParseErrorMessages(t *testing.T) {
	for _, tc := range []struct {
		name, content, want string
	}{
		{"missing command", "", "parse curl command: missing curl command"},
		{"wrong command", "wget https://example.com", "parse curl command: expected curl command"},
		{"missing flag value", "curl -X", "parse curl command: missing value for -X"},
		{"unsupported method", "curl -X BREW https://example.com", `parse curl command: unsupported HTTP method "BREW"`},
		{"non-JSON body", "curl -d text https://example.com", "parse curl command: request body must be valid JSON"},
		{"multiple bodies", `curl -d '{}' -d '[]' https://example.com`, "parse curl command: multiple request bodies are not supported"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.content))
			if err == nil || err.Error() != tc.want {
				t.Fatalf("Parse() error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestParsePreservesWrappedURLError(t *testing.T) {
	_, err := Parse([]byte("curl 'http://%'"))
	var urlError *url.Error
	if !errors.As(err, &urlError) {
		t.Fatalf("Parse() error = %v, want wrapped *url.Error", err)
	}
}
