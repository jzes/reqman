package requestfile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jzes/reqman/internal/adapter/requestcurl"
	"github.com/jzes/reqman/internal/domain/document"
)

func TestWriterSetsPathFromDirectoryWhenRequestHasNoPath(t *testing.T) {
	dir := t.TempDir()
	writer := NewFileWriter(NewFileSource(map[string]Format{
		requestcurl.Extension: {Format: requestcurl.Format},
	}), dir)

	if err := writer.WriteToFile(document.Document{Name: "req.curl"}); err != nil {
		t.Fatalf("WriteToFile() error = %v", err)
	}

	wantPath := filepath.Join(dir, "req.curl")
	if _, err := os.Stat(wantPath); err != nil {
		t.Fatalf("os.Stat(%q) error = %v", wantPath, err)
	}
}
