package requestfile

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/jzes/reqman/internal/adapter/requestcurl"
	"github.com/jzes/reqman/internal/domain/document"
	"github.com/jzes/reqman/internal/domain/request"
)

func TestWriterCreatesPathFromRequestedName(t *testing.T) {
	dir := t.TempDir()
	writer := NewFileWriter(NewFileSource(map[string]Format{
		requestcurl.Extension: {Format: requestcurl.Format},
	}), dir)

	saved, err := writer.WriteToNewFile(document.Document{}, "req.curl")
	if err != nil {
		t.Fatalf("WriteToFile() error = %v", err)
	}

	wantPath := filepath.Join(dir, "req.curl")
	if saved.Path != wantPath {
		t.Fatalf("saved path = %q, want %q", saved.Path, wantPath)
	}
	if _, err := os.Stat(wantPath); err != nil {
		t.Fatalf("os.Stat(%q) error = %v", wantPath, err)
	}
}

func TestWriterNormalizesNewNames(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
	}{
		{"missing extension", "books", "books.curl"},
		{"existing extension", "books.curl", "books.curl"},
		{"whitespace", "  books \t", "books.curl"},
		{"directory components", "../other/books", "books.curl"},
		{"other extension", "books.http", "books.http.curl"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writer := NewFileWriter(NewFileSource(map[string]Format{requestcurl.Extension: curlFormat}), dir)
			doc := document.Document{Request: request.Request{Method: request.MethodGet}}
			original := doc
			saved, err := writer.WriteToNewFile(doc, tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if saved.Path != filepath.Join(dir, tc.want) {
				t.Fatalf("saved path = %q, want %q", saved.Path, filepath.Join(dir, tc.want))
			}
			if !reflect.DeepEqual(doc, original) || !reflect.DeepEqual(saved.Request, doc.Request) {
				t.Fatal("writer changed the input document or request content")
			}
			if _, err := os.Stat(saved.Path); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestWriterPreservesExistingPathAndPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.curl")
	if err := os.WriteFile(path, []byte("old content"), 0600); err != nil {
		t.Fatal(err)
	}
	writer := NewFileWriter(NewFileSource(map[string]Format{requestcurl.Extension: curlFormat}), t.TempDir())
	doc := document.Document{Path: path, Request: request.Request{Method: request.MethodGet}}
	for range 2 {
		saved, err := writer.WriteToFile(doc)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Path != path {
			t.Fatalf("existing destination changed: %+v", saved)
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("existing file permissions = %v, %v", info, err)
		}
		doc = saved
	}
}

func TestWriterSaveAsUsesConfiguredDirectoryAndPreservesOriginal(t *testing.T) {
	originalPath := filepath.Join(t.TempDir(), "original.curl")
	originalContent := []byte("original content")
	if err := os.WriteFile(originalPath, originalContent, 0600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writer := NewFileWriter(NewFileSource(map[string]Format{requestcurl.Extension: curlFormat}), dir)
	doc := document.Document{Path: originalPath, Request: request.Request{Method: request.MethodPost}}
	saved, err := writer.WriteToNewFile(doc, " copy ")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Path != filepath.Join(dir, "copy.curl") {
		t.Fatalf("save-as destination = %+v", saved)
	}
	if doc.Path != originalPath {
		t.Fatal("save-as mutated the input metadata")
	}
	data, err := os.ReadFile(originalPath)
	if err != nil || string(data) != string(originalContent) {
		t.Fatalf("save-as changed original file: %q, %v", data, err)
	}
	saved, err = writer.WriteToFile(saved)
	if err != nil || saved.Path != filepath.Join(dir, "copy.curl") {
		t.Fatalf("subsequent save lost destination: %+v, %v", saved, err)
	}
}

func TestWriterDefaultDirectoryAndRelativePath(t *testing.T) {
	t.Chdir(t.TempDir())
	source := NewFileSource(map[string]Format{requestcurl.Extension: curlFormat})
	writer := NewFileWriter(source, "")
	saved, err := writer.WriteToNewFile(document.Document{}, "books")
	if err != nil || saved.Path != "books.curl" {
		t.Fatalf("default destination = %+v, %v", saved, err)
	}
	if err := os.Mkdir("requests", 0700); err != nil {
		t.Fatal(err)
	}
	writer = NewFileWriter(source, "requests")
	saved, err = writer.WriteToNewFile(document.Document{}, "books")
	if err != nil || saved.Path != filepath.Join("requests", "books.curl") {
		t.Fatalf("relative destination = %+v, %v", saved, err)
	}
	saved, err = writer.WriteToFile(saved)
	if err != nil || saved.Path != filepath.Join("requests", "books.curl") {
		t.Fatalf("relative path was prefixed twice: %+v, %v", saved, err)
	}
}

func TestWriterDoesNotReturnSavedMetadataOnFailure(t *testing.T) {
	formatErr := errors.New("format failed")
	source := NewFileSource(map[string]Format{
		requestcurl.Extension: {Format: func(request.Request) ([]byte, error) { return nil, formatErr }},
	})
	dir := t.TempDir()
	writer := NewFileWriter(source, dir)
	doc := document.Document{Path: filepath.Join(dir, "original.curl")}
	if err := os.WriteFile(doc.Path, []byte("original content"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "copy"} {
		var saved document.Document
		var err error
		if name == "" {
			saved, err = writer.WriteToFile(doc)
		} else {
			saved, err = writer.WriteToNewFile(doc, name)
		}
		if !errors.Is(err, formatErr) || !reflect.DeepEqual(saved, document.Document{}) {
			t.Fatalf("failed write returned metadata: %+v, %v", saved, err)
		}
	}
	data, err := os.ReadFile(doc.Path)
	if err != nil || string(data) != "original content" {
		t.Fatalf("failed write changed original content: %q, %v", data, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("failed write left extra files: %v, %v", entries, err)
	}

	writer = NewFileWriter(NewFileSource(map[string]Format{requestcurl.Extension: curlFormat}), filepath.Join(dir, "missing"))
	saved, err := writer.WriteToNewFile(document.Document{}, "books")
	if !errors.Is(err, os.ErrNotExist) || !reflect.DeepEqual(saved, document.Document{}) {
		t.Fatalf("IO failure returned metadata: %+v, %v", saved, err)
	}
}

func TestWriteToFileRequiresExistingPath(t *testing.T) {
	dir := t.TempDir()
	writer := NewFileWriter(NewFileSource(map[string]Format{requestcurl.Extension: curlFormat}), dir)
	doc := document.Document{Request: request.Request{Method: request.MethodGet}}
	saved, err := writer.WriteToFile(doc)
	if err == nil || err.Error() != "request file path is empty" || !reflect.DeepEqual(saved, document.Document{}) {
		t.Fatalf("write without path = %+v, %v", saved, err)
	}
	if doc.Path != "" || doc.Request.Method != request.MethodGet {
		t.Fatal("failed write changed the input document")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("unnamed write created a file: %v, %v", entries, err)
	}
}

func TestWriteToNewFileRejectsEmptyNameWithoutUsingExistingDestination(t *testing.T) {
	dir := t.TempDir()
	doc := document.Document{Path: filepath.Join(dir, "original.curl")}
	if err := os.WriteFile(doc.Path, []byte("original content"), 0600); err != nil {
		t.Fatal(err)
	}
	writer := NewFileWriter(NewFileSource(map[string]Format{requestcurl.Extension: curlFormat}), dir)
	for _, name := range []string{"", " \t"} {
		saved, err := writer.WriteToNewFile(doc, name)
		if err == nil || err.Error() != "request file name is empty" || !reflect.DeepEqual(saved, document.Document{}) {
			t.Fatalf("empty new name = %+v, %v", saved, err)
		}
	}
	data, err := os.ReadFile(doc.Path)
	if err != nil || string(data) != "original content" {
		t.Fatalf("invalid new name overwrote the original: %q, %v", data, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("invalid new name created files: %v, %v", entries, err)
	}
}
