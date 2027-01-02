package presentation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jzes/reqman/internal/config"
	"github.com/jzes/reqman/internal/domain/document"
	"github.com/jzes/reqman/internal/domain/request"
)

func TestBodyPreviewIsReadOnly(t *testing.T) {
	body := "{\"a\":  1}\ntext # not a comment"
	scr := newScreen([]document.Document{{Request: request.Request{Body: body}}, {Request: request.Request{Body: "second request"}}})
	scr.focusedPanel = focusedPanelBody
	for _, key := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune{'x'}},
		{Type: tea.KeyBackspace},
		{Type: tea.KeyCtrlF},
		{Type: tea.KeyEsc},
	} {
		scr, _ = updateScreen(t, scr, key)
	}
	if scr.insertMode || scr.documents[0].Request.Body != body || scr.renderBody(80, 10) != body {
		t.Fatal("preview modified or formatted the body")
	}
	scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	if scr.focusedPanel != focusedPanelHeaders {
		t.Fatal("body captured normal panel navigation")
	}
	scr.selectNextRequest()
	if got := scr.renderBody(80, 10); got != "second request" {
		t.Fatalf("selected request preview = %q", got)
	}
}

func TestBodyPreviewWrapsAndLimitsHeight(t *testing.T) {
	scr := newScreen([]document.Document{{Request: request.Request{Body: "abc  defgh\n\n  ijklmnop"}}})
	if got, want := scr.renderBody(5, 3), "abc  \ndefgh\n"; got != want {
		t.Fatalf("preview = %q, want %q", got, want)
	}
	if scr.documents[0].Request.Body != "abc  defgh\n\n  ijklmnop" {
		t.Fatal("wrapping changed body")
	}
	if got := newScreen(nil).renderBody(80, 5); got != "(empty)" {
		t.Fatalf("empty list preview = %q", got)
	}
	if got := newScreen([]document.Document{{}}).renderBody(80, 5); got != "(empty)" {
		t.Fatalf("empty body preview = %q", got)
	}
}

func TestBodyExternalEditorImportsTextWithoutSaving(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	editor := filepath.Join(dir, "editor")
	bufferPath := filepath.Join(dir, "buffer-path")
	t.Setenv("BUFFER_PATH", bufferPath)
	edited := "texto editado\n# not JSON\n\n"
	t.Setenv("EDITED_BODY", edited)
	if err := os.WriteFile(editor, []byte(`#!/bin/sh
test "$1" = '--wait' || exit 2
printf '{"original":true}' | cmp - "$2" || exit 3
printf '%s' "$2" > "$BUFFER_PATH"
printf '%s' "$EDITED_BODY" > "$2"
`), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", "'"+editor+"' --wait")
	writer := &fakeWriter{}
	storedPath := filepath.Join(dir, "stored", "test.curl")
	scr := newScreenWithDeps([]document.Document{{Path: storedPath, Request: request.Request{Body: `{"original":true}`}}}, writer, nil)
	scr.config.EditorMode = config.GUI
	scr.focusedPanel = focusedPanelBody
	scr, cmd := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if cmd == nil {
		t.Fatal("no editor command")
	}
	scr, _ = updateScreen(t, scr, cmd())
	if scr.operationError != "" || scr.documents[0].Request.Body != edited || scr.renderBody(80, 10) != edited || writer.calls != 0 || scr.insertMode {
		t.Fatal("body edits were not imported as text without saving")
	}
	path, err := os.ReadFile(bufferPath)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(string(path)) != "test.json" || scr.documents[0].Path != storedPath {
		t.Fatal("editor buffer name was not derived from the stored path, or editing changed that path")
	}
	if _, err := os.Stat(filepath.Dir(string(path))); !os.IsNotExist(err) {
		t.Fatal("temporary body buffer leaked")
	}
	if !scr.writeSelectedRequest("") || writer.calls != 1 || writer.document.Request.Body != edited {
		t.Fatal("explicit save did not persist edited body")
	}
}

func TestMissingEditorDoesNotPreventRequestManagement(t *testing.T) {
	t.Setenv("EDITOR", "")
	writer := &fakeWriter{}
	doer := &fakeDoer{response: request.Response{StatusCode: 200, Body: "result"}}
	scr := newScreenWithDeps([]document.Document{{Path: "test.curl", Request: request.Request{Body: "payload"}}}, writer, doer)
	scr.hasResponse = true
	scr.response = request.Response{StatusCode: 201, Body: "previous result"}
	scr.focusedPanel = focusedPanelBody
	scr, cmd := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if cmd != nil || scr.fatalError || scr.insertMode || !strings.Contains(scr.operationError, "EDITOR is empty") {
		t.Fatal("missing editor did not produce a non-fatal error")
	}
	if !scr.hasResponse || scr.response.Body != "previous result" || scr.documents[0].Request.Body != "payload" {
		t.Fatal("missing editor lost existing content")
	}
	if !scr.writeSelectedRequest("") || writer.calls != 1 {
		t.Fatal("saving requires an editor")
	}
	cmd = scr.startRequest()
	if cmd == nil {
		t.Fatal("sending requires an editor")
	}
	scr, _ = updateScreen(t, scr, cmd())
	if doer.calls != 1 || doer.request.Body != "payload" || !scr.hasResponse || scr.response.Body != "result" {
		t.Fatal("could not send request without editor")
	}
}
