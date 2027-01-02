package presentation

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jzes/reqman/internal/config"
	"github.com/jzes/reqman/internal/domain/document"
	"github.com/jzes/reqman/internal/domain/request"
	"github.com/jzes/reqman/internal/presentation/panels/response"
)

func TestSavingUsesDocumentAndSendingUsesOnlyRequest(t *testing.T) {
	url, err := request.NewURL("https://example.com/users")
	if err != nil {
		t.Fatal(err)
	}
	doc := document.Document{
		Name: "users.curl",
		Path: filepath.Join(t.TempDir(), "users.curl"),
		Request: request.Request{
			Method: request.MethodPost,
			URL:    url,
			Headers: request.NewHeadersFrom(map[string][]string{
				"Accept": {"application/json", "text/plain"},
			}),
			Body: `{"name":"Maria"}`,
		},
	}
	writer := &fakeWriter{}
	doer := &fakeDoer{response: request.Response{StatusCode: 200}}
	scr := newScreenWithDeps([]document.Document{doc}, writer, doer)
	if !scr.writeSelectedRequest("") {
		t.Fatal("could not save document")
	}
	if !reflect.DeepEqual(writer.document, doc) {
		t.Fatalf("writer received %+v, want %+v", writer.document, doc)
	}
	cmd := scr.startRequest()
	if cmd == nil {
		t.Fatal("could not start request")
	}
	scr, _ = updateScreen(t, scr, cmd())
	if !reflect.DeepEqual(doer.request, doc.Request) {
		t.Fatalf("sender received %+v, want %+v", doer.request, doc.Request)
	}
	if !reflect.DeepEqual(scr.documents[0], doc) {
		t.Fatal("sending modified document content or storage metadata")
	}
}

func TestBodyEditPreservesDocumentMetadata(t *testing.T) {
	doc := document.Document{
		Name:    "one.curl",
		Path:    filepath.Join(t.TempDir(), "one.curl"),
		Request: request.Request{Body: "old body"},
	}
	scr := newScreen([]document.Document{doc})
	scr, _ = updateScreen(t, scr, bodyEditedMsg{index: 0, body: "new body"})
	doc.Request.Body = "new body"
	if !reflect.DeepEqual(scr.documents[0], doc) {
		t.Fatal("body edit changed document metadata")
	}
}

func TestBodyExternalEditorKeyAndCompletion(t *testing.T) {
	for _, mode := range []config.EditorMode{config.InLine, config.GUI, config.SidePanelTmux, config.SidePanelHerdr} {
		t.Run(string(mode), func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			t.Setenv("EDITOR", "true")
			scr := newScreen([]document.Document{{Name: "one.curl", Request: request.Request{Body: `{}`}}, {Name: "two.curl", Request: request.Request{Body: `[]`}}})
			scr.config.EditorMode = mode
			scr.focusedPanel = focusedPanelBody
			scr, cmd := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			if cmd == nil || scr.editorCancel == nil || scr.insertMode {
				t.Fatal("external edit did not start in normal mode")
			}
			// Starting another edit must not replace the active session.
			scr, second := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			if second != nil {
				t.Fatal("duplicate editor started")
			}
			// Adapter tests exercise the other modes without opening real panes.
			if mode == config.GUI {
				scr, _ = updateScreen(t, scr, cmd())
			} else {
				scr.cancelBodyEdit()
			}
			scr.selectNextRequest()
			scr, _ = updateScreen(t, scr, bodyEditedMsg{index: 0, body: `{"saved":true}`})
			if scr.documents[0].Request.Body != `{"saved":true}` || scr.renderBody(80, 10) != `[]` || scr.editorCancel != nil {
				t.Fatal("edited wrong request")
			}
		})
	}
}

func TestBodyExternalEditorErrorPreservesBody(t *testing.T) {
	scr := newScreen([]document.Document{{Request: request.Request{Body: `{}`}}})
	scr, _ = updateScreen(t, scr, bodyEditedMsg{index: 0, err: errors.New("editor failed")})
	if scr.documents[0].Request.Body != `{}` || scr.renderBody(80, 10) != `{}` || scr.responseError == "" {
		t.Fatal("editor failure not handled")
	}
	scr, _ = updateScreen(t, scr, bodyEditedMsg{index: 0, body: `{"saved":true}`})
	if scr.renderBody(80, 10) != `{"saved":true}` {
		t.Fatal("body panel not refreshed")
	}
}

func TestBodyExternalEditorMissingEditorAndEmptyList(t *testing.T) {
	t.Setenv("EDITOR", "")
	scr := newScreen([]document.Document{{Request: request.Request{Body: `{}`}}})
	scr.config.EditorMode = config.GUI
	scr.focusedPanel = focusedPanelBody
	scr, cmd := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if cmd != nil || scr.responseError == "" || scr.insertMode {
		t.Fatal("missing EDITOR not handled")
	}
	scr = newScreen(nil)
	scr.config.EditorMode = config.GUI
	scr.focusedPanel = focusedPanelBody
	_, cmd = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if cmd != nil {
		t.Fatal("started editor without request")
	}
}

func TestQuitCancelsBodyEditor(t *testing.T) {
	for _, quit := range []string{"ctrl+c", ":q", ":wq"} {
		t.Run(quit, func(t *testing.T) {
			scr := newScreenWithDeps([]document.Document{{Name: "test.curl"}}, &fakeWriter{}, nil)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			scr.editorCancel = cancel
			if quit == "ctrl+c" {
				scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyCtrlC})
			} else {
				for _, key := range quit {
					scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{key}})
				}
				scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyEnter})
			}
			if ctx.Err() == nil || scr.editorCancel != nil {
				t.Fatal("editor not canceled on quit")
			}
		})
	}
}

func TestResponseExternalEditorKeyAndCompletion(t *testing.T) {
	for _, mode := range []config.EditorMode{config.InLine, config.GUI, config.SidePanelTmux, config.SidePanelHerdr} {
		t.Run(string(mode), func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			t.Setenv("EDITOR", "true")
			scr := newScreen([]document.Document{{Request: request.Request{Body: "request body"}}})
			scr.config.EditorMode = mode
			scr.focusedPanel = focusedPanelResponse
			scr.hasResponse = true
			scr.response = request.Response{Body: "plain text response"}
			scr, enter := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			if enter != nil || !scr.insertMode || scr.editorCancel != nil {
				t.Fatal("first i must enter tab navigation without opening editor")
			}
			scr, cmd := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			if cmd == nil || scr.editorCancel == nil || !scr.insertMode {
				t.Fatal("response editor did not start from tab navigation")
			}
			scr, second := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			if second != nil {
				t.Fatal("duplicate editor started")
			}
			if mode == config.GUI {
				scr, _ = updateScreen(t, scr, cmd())
			} else {
				scr, _ = updateScreen(t, scr, responseEditorClosedMsg{})
			}
			if scr.editorCancel != nil || scr.responseError != "" || !scr.insertMode || scr.focusedPanel != focusedPanelResponse {
				t.Fatal("response editor did not return to tab navigation")
			}
			if !scr.hasResponse || scr.response.Body != "plain text response" || scr.documents[0].Request.Body != "request body" {
				t.Fatal("editor changed response or request")
			}
		})
	}
}

func TestResponseExternalEditorDiscardsChanges(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	editor := filepath.Join(dir, "editor")
	log := filepath.Join(dir, "buffer-path")
	t.Setenv("BUFFER_PATH", log)
	if err := os.WriteFile(editor, []byte(`#!/bin/sh
test "$1" = '--wait' || exit 2
printf 'response text\n' | cmp - "$2" || exit 3
printf '%s' "$2" > "$BUFFER_PATH"
printf 'discard me' > "$2"
`), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", "'"+editor+"' --wait")
	scr := newScreen([]document.Document{{Request: request.Request{Body: "request text"}}})
	scr.config.EditorMode = config.GUI
	scr.focusedPanel = focusedPanelResponse
	scr.hasResponse = true
	scr.response = request.Response{Body: "response text\n", StatusCode: 200}
	scr.responsePanel.SelectTab(response.TabBody)
	scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	scr, cmd := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	if cmd == nil {
		t.Fatal("no editor command")
	}
	scr, _ = updateScreen(t, scr, cmd())
	if scr.responseError != "" || scr.editorCancel != nil || scr.response.Body != "response text\n" || scr.response.StatusCode != 200 || scr.documents[0].Request.Body != "request text" {
		t.Fatal("response buffer was not discarded cleanly")
	}
	path, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(string(path))); !os.IsNotExist(err) {
		t.Fatal("temporary response buffer leaked")
	}
}

func TestResponseEditorUsesSelectedTab(t *testing.T) {
	for _, tc := range []struct {
		name string
		tab  response.Tab
		keys []tea.KeyMsg
		want string
	}{
		{"stats", response.TabStats, nil, "Status: 200 OK\nStatus Code: 200\nDuration: 0s"},
		{"body", response.TabBody, []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune{'l'}}}, "response body\n"},
		{"headers via l", response.TabHeaders, []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune{'l'}}, {Type: tea.KeyRunes, Runes: []rune{'l'}}}, "X-Test: one, two\n"},
		{"headers via tab", response.TabHeaders, []tea.KeyMsg{{Type: tea.KeyTab}, {Type: tea.KeyTab}}, "X-Test: one, two\n"},
		{"headers via h", response.TabHeaders, []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune{'h'}}, {Type: tea.KeyRunes, Runes: []rune{'h'}}}, "X-Test: one, two\n"},
		{"raw", response.TabRaw, []tea.KeyMsg{{Type: tea.KeyShiftTab}}, "URL: \nStatus: 200 OK\nStatus Code: 200\nDuration: 0s\nHeaders:\n  X-Test: one, two\nBody:\nresponse body\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("TMPDIR", dir)
			editor := filepath.Join(dir, "editor")
			output := filepath.Join(dir, "buffer-copy")
			t.Setenv("BUFFER_COPY", output)
			if err := os.WriteFile(editor, []byte("#!/bin/sh\ncat \"$1\" > \"$BUFFER_COPY\"\nprintf 'discard me' > \"$1\"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("EDITOR", "'"+editor+"'")
			scr := newScreen([]document.Document{{Request: request.Request{Body: "request body"}}})
			scr.config.EditorMode = config.GUI
			scr.focusedPanel = focusedPanelResponse
			scr.hasResponse = true
			scr.response = request.Response{
				Body: "response body\n", Status: "200 OK", StatusCode: 200,
				Headers: request.NewHeadersFrom(map[string][]string{"X-Test": {"one", "two"}}),
			}
			scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			for _, key := range tc.keys {
				scr, _ = updateScreen(t, scr, key)
			}
			if scr.responsePanel.SelectedTab() != tc.tab {
				t.Fatalf("selected tab = %v, want %v", scr.responsePanel.SelectedTab(), tc.tab)
			}
			if tc.tab == response.TabHeaders && !strings.Contains(scr.renderResponse(80), "X-Test") {
				t.Fatal("headers are not displayed before opening editor")
			}
			scr, cmd := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			if cmd == nil {
				t.Fatal("no editor command")
			}
			scr, _ = updateScreen(t, scr, cmd())
			got, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("editor buffer = %q, want %q", got, tc.want)
			}
			if scr.responseError != "" || scr.editorCancel != nil || !scr.insertMode || scr.responsePanel.SelectedTab() != tc.tab {
				t.Fatal("editor did not return to selected tab")
			}
			if !scr.hasResponse || scr.response.Body != "response body\n" || scr.response.Headers.Values("X-Test")[0] != "one" || scr.documents[0].Request.Body != "request body" {
				t.Fatal("editing changed request or response")
			}
		})
	}
}

func TestResponseEditorErrorIsNonFatalAndPreservesResponse(t *testing.T) {
	for _, editor := range []string{"", "  ", filepath.Join(t.TempDir(), "missing-editor")} {
		t.Run(editor, func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			t.Setenv("EDITOR", editor)
			scr := newScreen([]document.Document{{Request: request.Request{Body: "request"}}})
			scr.config.EditorMode = config.GUI
			scr.focusedPanel = focusedPanelResponse
			scr.hasResponse = true
			scr.response = request.Response{Body: "response"}
			scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			scr, cmd := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			if cmd != nil {
				scr, _ = updateScreen(t, scr, cmd())
			}
			if scr.responseError == "" || scr.fatalError || scr.editorCancel != nil || !scr.insertMode {
				t.Fatal("editor error not handled")
			}
			if strings.TrimSpace(editor) == "" && !strings.Contains(scr.responseError, "EDITOR is empty") {
				t.Fatalf("missing EDITOR diagnostic: %s", scr.responseError)
			}
			if !scr.hasResponse || scr.response.Body != "response" || scr.documents[0].Request.Body != "request" {
				t.Fatal("editor failure lost existing content")
			}
			if !strings.Contains(scr.renderResponse(80), "editor") {
				t.Fatal("editor error is not visible")
			}
			scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyEsc})
			scr, cmd = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
			if cmd != nil || scr.focusedPanel != focusedPanelBody {
				t.Fatal("application stopped responding after editor error")
			}
		})
	}
}
