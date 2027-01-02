// Package document associates an HTTP request with its storage metadata.
package document

import "github.com/jzes/reqman/internal/domain/request"

// Document associates a request with its file path. An empty Path denotes an
// unsaved document. The file name is derived from Path, not stored separately.
type Document struct {
	Path    string
	Request request.Request
}
