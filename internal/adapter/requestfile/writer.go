package requestfile

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/jzes/reqman/internal/domain/document"
)

const (
	defaultDir              = "."
	defaultExtension        = ".curl"
	missingNameErrorMessage = "request file name is empty"
	missingPathErrorMessage = "request file path is empty"
)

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

// WriteToFile saves to the document's existing path. Documents without a path
// must be saved using WriteToNewFile. Metadata is returned only on success.
func (w FileWriter) WriteToFile(doc document.Document) (document.Document, error) {
	if doc.Path == "" {
		return document.Document{}, errors.New(missingPathErrorMessage)
	}
	if err := w.fileSource.Write(doc); err != nil {
		return document.Document{}, err
	}
	return doc, nil
}

// WriteToNewFile writes the document using the requested name in the configured
// directory, without changing the input document's metadata.
func (w FileWriter) WriteToNewFile(doc document.Document, newFileName string) (document.Document, error) {
	newFileName = normalizeName(newFileName)
	if newFileName == "" {
		return document.Document{}, errors.New(missingNameErrorMessage)
	}
	doc.Path = filepath.Join(w.dir, newFileName)
	return w.WriteToFile(doc)
}

func normalizeName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if filepath.Ext(name) != defaultExtension {
		name += defaultExtension
	}
	return filepath.Base(name)
}
