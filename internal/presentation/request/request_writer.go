package request

import "github.com/jzes/reqman/internal/domain/document"

type requestWriter interface {
	WriteToFile(document.Document) error
}

type RequestWriter = requestWriter
