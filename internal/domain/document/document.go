// Package document associates an HTTP request with its storage metadata.
package document

import "github.com/jzes/reqman/internal/domain/request"

// Document is a stored or unsaved request. Its metadata is not sent over HTTP.
type Document struct {
	Name    string
	Path    string
	Request request.Request
}
