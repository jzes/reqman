package requestfile

import (
	"path/filepath"

	"github.com/jzes/reqman/internal/domain/document"
)

const defaultDir = "."

type FileWriter struct {
	fileSource FileSource
	dir        string
}

func NewFileWriter(fileSource FileSource, dir string) FileWriter {
	if dir == "" {
		return FileWriter{fileSource: fileSource, dir: defaultDir}
	}
	return FileWriter{fileSource: fileSource, dir: dir}
}

func (w FileWriter) WriteToFile(doc document.Document) error {
	if doc.Path == "" && doc.Name != "" {
		doc.Path = filepath.Join(w.dir, doc.Name)
	}
	return w.fileSource.Write(doc)
}
