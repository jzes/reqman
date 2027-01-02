package request

import "github.com/jzes/reqman/internal/domain/document"

type requestWriter interface {
	WriteToFile(doc document.Document) (document.Document, error)
	WriteToNewFile(doc document.Document, newFileName string) (document.Document, error)
}

type RequestWriter = requestWriter
