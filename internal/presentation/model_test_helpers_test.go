package presentation

import (
	"context"
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jzes/reqman/internal/config"
	"github.com/jzes/reqman/internal/domain/document"
	"github.com/jzes/reqman/internal/domain/request"
)

type fakeWriter struct {
	document     document.Document
	name         string
	result       *document.Document
	calls        int
	writeCalls   int
	newFileCalls int
	err          error
}

func (w *fakeWriter) WriteToFile(doc document.Document) (document.Document, error) {
	w.name = ""
	w.writeCalls++
	return w.write(doc)
}

func (w *fakeWriter) WriteToNewFile(doc document.Document, newFileName string) (document.Document, error) {
	w.name = newFileName
	w.newFileCalls++
	return w.write(doc)
}

func (w *fakeWriter) write(doc document.Document) (document.Document, error) {
	w.document = doc
	w.calls++
	if w.err != nil {
		return document.Document{}, w.err
	}
	if w.result != nil {
		return *w.result, nil
	}
	return doc, nil
}

type fakeDoer struct {
	request  request.Request
	calls    int
	response request.Response
	err      error
	ctx      context.Context
}

func (d *fakeDoer) Do(ctx context.Context, req request.Request) (request.Response, error) {
	d.ctx = ctx
	d.request = req
	d.calls++
	return d.response, d.err
}

func enterHeaderInsertMode(t *testing.T, screen Screen) Screen {
	t.Helper()
	screen, _ = updateScreen(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	return screen
}

func enterURLTextInsertMode(t *testing.T, screen Screen) Screen {
	t.Helper()
	screen, _ = updateScreen(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	screen, _ = updateScreen(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
	return screen
}

func newScreen(documents []document.Document) Screen {
	return newScreenWithDeps(documents, nil, nil)
}

func newScreenWithDeps(documents []document.Document, writer *fakeWriter, doer *fakeDoer) Screen {
	paths := make([]string, len(documents))
	documentsByPath := make(map[string]document.Document, len(documents))
	for i, doc := range documents {
		path := doc.Path
		if path == "" {
			path = fmt.Sprintf("req-%d.curl", i)
		}
		paths[i] = path
		documentsByPath[path] = doc
	}
	return NewScreen(paths, writer, doer, fakeLoader{documents: documentsByPath}, config.Default())
}

type fakeLoader struct {
	documents map[string]document.Document
}

func (l fakeLoader) Load(path string) (document.Document, error) {
	return l.documents[path], nil
}

type countingLoader struct {
	documents map[string]document.Document
	calls     map[string]int
}

func (l *countingLoader) Load(path string) (document.Document, error) {
	if l.calls == nil {
		l.calls = make(map[string]int)
	}
	l.calls[path]++
	return l.documents[path], nil
}

func updateScreen(t *testing.T, screen Screen, msg tea.Msg) (Screen, tea.Cmd) {
	t.Helper()
	model, cmd := screen.Update(msg)
	updated, ok := model.(Screen)
	if !ok {
		t.Fatalf("updated model has type %T, want Screen", model)
	}
	return updated, cmd
}

func firstCommandMessage(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		return msg
	}
	if len(batch) == 0 {
		t.Fatal("batch command is empty")
	}
	return batch[0]()
}
