package request

import "github.com/jzes/reqman/internal/domain/document"

type requestLoader interface {
	Load(path string) (document.Document, error)
}

type RequestLoader = requestLoader
