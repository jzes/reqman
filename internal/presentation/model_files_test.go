package presentation

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/jzes/reqman/internal/adapter/requestcurl"
	"github.com/jzes/reqman/internal/adapter/requestfile"
	"github.com/jzes/reqman/internal/config"
	"github.com/jzes/reqman/internal/domain/document"
	"github.com/jzes/reqman/internal/domain/request"
)

func TestSavingRetainsEffectiveFilePath(t *testing.T) {
	for _, operation := range []string{"loaded", "created", "save-as"} {
		t.Run(operation, func(t *testing.T) {
			dir := t.TempDir()
			source := requestfile.NewFileSource(map[string]requestfile.Format{
				requestcurl.Extension: {Parse: requestcurl.Parse, Format: requestcurl.Format},
			})
			writer := requestfile.NewFileWriter(source, dir)
			originalPath := filepath.Join(dir, "original.curl")
			if operation != "created" {
				if err := source.Write(document.Document{
					Path:    originalPath,
					Request: request.Request{Method: request.MethodPost, Body: "{}"},
				}); err != nil {
					t.Fatal(err)
				}
			}
			paths, err := source.List(dir)
			if err != nil {
				t.Fatal(err)
			}
			scr := NewScreen(paths, writer, nil, source, config.Default())
			wantPath := originalPath
			switch operation {
			case "created":
				scr.createNamedRequest("created")
				wantPath = filepath.Join(dir, "created.curl")
			case "save-as":
				if !scr.writeSelectedRequest("copy") {
					t.Fatal(scr.operationError)
				}
				wantPath = filepath.Join(dir, "copy.curl")
			}
			if len(scr.documents) != 1 {
				t.Fatalf("documents = %d, want 1; error: %s", len(scr.documents), scr.operationError)
			}
			for range 2 {
				scr.documents[0].Request.Body = `{"edited":true}`
				if !scr.writeSelectedRequest("") {
					t.Fatal(scr.operationError)
				}
				if scr.documents[0].Path != wantPath || scr.requestPaths[0] != wantPath {
					t.Fatalf("saved document lost its destination: %+v, paths: %v", scr.documents[0], scr.requestPaths)
				}
			}
			// A reload must use the stored full path, not the display name.
			scr.loadedRequests[0] = false
			scr.documents[0] = document.Document{}
			if !scr.loadSelectedRequest() || scr.documents[0].Request.Body != `{"edited":true}` {
				t.Fatalf("reload failed: %s", scr.operationError)
			}
			if operation == "save-as" {
				original, err := source.Load(originalPath)
				if err != nil || original.Request.Body != "{}" {
					t.Fatalf("save-as changed original request: %+v, %v", original, err)
				}
			}
		})
	}
}

func TestFailedSaveAsPreservesDocumentMetadata(t *testing.T) {
	dir := t.TempDir()
	source := requestfile.NewFileSource(map[string]requestfile.Format{
		requestcurl.Extension: {Parse: requestcurl.Parse, Format: requestcurl.Format},
	})
	doc := document.Document{
		Path:    filepath.Join(dir, "original.curl"),
		Request: request.Request{Method: request.MethodGet},
	}
	if err := source.Write(doc); err != nil {
		t.Fatal(err)
	}
	writer := requestfile.NewFileWriter(source, filepath.Join(dir, "missing"))
	scr := NewScreen([]string{doc.Path}, writer, nil, source, config.Default())
	before := scr.documents[0]
	if scr.writeSelectedRequest("copy") {
		t.Fatal("save-as unexpectedly succeeded")
	}
	if !reflect.DeepEqual(scr.documents[0], before) || scr.requestPaths[0] != doc.Path || scr.selectedRequestIndex != 0 {
		t.Fatal("failed save-as changed document metadata, selection or path")
	}
	if scr.operationError == "" || scr.fatalError {
		t.Fatal("save failure did not produce a non-fatal error")
	}
}

func TestUnnamedRequestIsOnlyALabelUntilSaved(t *testing.T) {
	dir := t.TempDir()
	source := requestfile.NewFileSource(map[string]requestfile.Format{
		requestcurl.Extension: {Parse: requestcurl.Parse, Format: requestcurl.Format},
	})
	writer := requestfile.NewFileWriter(source, dir)
	scr := NewScreen(nil, writer, nil, source, config.Default())
	scr.createRequest()
	if scr.documents[0].Path != "" || scr.requestPaths[0] != newRequestName {
		t.Fatal("unsaved label became storage metadata")
	}
	if scr.writeSelectedRequest("") || !strings.Contains(scr.operationError, "request file path is empty") {
		t.Fatal("request without a name should remain unsaved")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("unnamed request created files: %v, %v", entries, err)
	}
	if !scr.writeSelectedRequest("named") {
		t.Fatal(scr.operationError)
	}
	if scr.documents[0].Path != filepath.Join(dir, "named.curl") {
		t.Fatal("named request did not retain writer metadata")
	}
}
