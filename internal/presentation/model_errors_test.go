package presentation

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jzes/reqman/internal/config"
	"github.com/jzes/reqman/internal/domain/document"
	"github.com/jzes/reqman/internal/domain/request"
	"github.com/jzes/reqman/internal/presentation/panels/response"
	presentationrequest "github.com/jzes/reqman/internal/presentation/request"
)

func TestOperationalErrorsPreserveHTTPResult(t *testing.T) {
	t.Setenv("EDITOR", "")
	for _, operation := range []struct {
		name, message string
		run           func(*Screen)
	}{
		{"save", "Failed to save request: disk full", func(scr *Screen) { scr.writeSelectedRequest("") }},
		{"save-as", "Failed to save request: disk full", func(scr *Screen) { scr.writeSelectedRequest("copy") }},
		{"create", "Failed to create request: disk full", func(scr *Screen) { scr.createNamedRequest("new") }},
		{"invalid URL", "Invalid URL:", func(scr *Screen) {
			scr.url.SetValue("http://[::1")
			scr.syncURLToSelectedRequest()
		}},
		{"load", "read failed", func(scr *Screen) {
			scr.loadedRequests[0] = false
			scr.requestLoader = failingLoader{err: errors.New("read failed")}
			scr.loadSelectedRequest()
		}},
		{"open body editor", "Failed to open body editor:", func(scr *Screen) {
			model, _ := scr.startBodyEdit()
			*scr = model.(Screen)
		}},
		{"edit body", "Failed to edit body: editor failed", func(scr *Screen) {
			model, _ := scr.finishBodyEdit(bodyEditedMsg{index: 0, err: errors.New("editor failed")})
			*scr = model.(Screen)
		}},
		{"open response editor", "Failed to open response editor:", func(scr *Screen) {
			model, _ := scr.startResponseEdit()
			*scr = model.(Screen)
		}},
		{"response editor exit", "Failed to open response editor: editor failed", func(scr *Screen) {
			model, _ := scr.finishResponseEdit(responseEditorClosedMsg{err: errors.New("editor failed")})
			*scr = model.(Screen)
		}},
	} {
		t.Run(operation.name, func(t *testing.T) {
			writer := &fakeWriter{err: errors.New("disk full")}
			scr := newScreenWithDeps([]document.Document{{Path: "original.curl"}}, writer, nil)
			scr.hasResponse = true
			scr.response = request.Response{
				Status: "200 OK", StatusCode: 200, Duration: 25 * time.Millisecond,
				Headers: request.NewHeadersFrom(map[string][]string{"X-Preserved": {"one", "two"}}),
				Body:    "preserved response",
			}
			scr.responsePanel.SelectTab(response.TabBody)
			previous := scr.response
			previousDoc := scr.documents[0]
			operation.run(&scr)
			if !strings.Contains(scr.operationError, operation.message) || scr.responseError != "" {
				t.Fatal("operational error was not kept separate from HTTP errors")
			}
			if !scr.hasResponse || !reflect.DeepEqual(scr.response, previous) {
				t.Fatal("operational error destroyed the HTTP response")
			}
			if scr.fatalError || scr.responsePanel.SelectedTab() != response.TabBody || !reflect.DeepEqual(scr.documents[0], previousDoc) {
				t.Fatal("operational error changed document, selected tab or fatal state")
			}
			view := scr.renderResponse(80)
			if !strings.Contains(view, operation.message) || !strings.Contains(view, "preserved response") {
				t.Fatalf("error and previous response are not both visible: %q", view)
			}
			if strings.Index(view, operation.message) > strings.Index(view, "Stats") {
				t.Fatal("operational error was not displayed above the response tabs")
			}
		})
	}
}

func TestSuccessfulOperationClearsErrorWithoutChangingResponse(t *testing.T) {
	for _, operation := range []struct {
		name string
		run  func(*Screen)
	}{
		{"save", func(scr *Screen) { scr.writeSelectedRequest("") }},
		{"correct URL", func(scr *Screen) {
			scr.url.SetValue("https://example.com/users")
			scr.syncURLToSelectedRequest()
		}},
		{"load", func(scr *Screen) {
			scr.loadedRequests[0] = false
			scr.loadSelectedRequest()
		}},
		{"body edited", func(scr *Screen) {
			model, _ := scr.finishBodyEdit(bodyEditedMsg{index: 0, body: "edited body"})
			*scr = model.(Screen)
		}},
		{"response editor closed", func(scr *Screen) {
			model, _ := scr.finishResponseEdit(responseEditorClosedMsg{})
			*scr = model.(Screen)
		}},
	} {
		t.Run(operation.name, func(t *testing.T) {
			scr := newScreenWithDeps([]document.Document{{Path: "original.curl"}}, &fakeWriter{}, nil)
			scr.hasResponse = true
			scr.response = request.Response{Status: "200 OK", Body: "preserved response"}
			scr.responsePanel.SelectTab(response.TabBody)
			previous := scr.response
			scr.showOperationError("previous operation failed")
			operation.run(&scr)
			if scr.operationError != "" || scr.responseError != "" || !scr.hasResponse || !reflect.DeepEqual(scr.response, previous) {
				t.Fatal("successful operation did not clear only the operational error")
			}
			if view := scr.renderResponse(80); strings.Contains(view, "previous operation failed") || !strings.Contains(view, "preserved response") {
				t.Fatalf("response was not restored without the old error: %q", view)
			}
		})
	}
}

func TestEditorClearsOperationalErrorOnlyAfterCompletion(t *testing.T) {
	for _, tc := range []struct {
		name  string
		panel focusedPanel
	}{{"body", focusedPanelBody}, {"response", focusedPanelResponse}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			t.Setenv("EDITOR", "true")
			scr := newScreen([]document.Document{{Path: "original.curl", Request: request.Request{Body: "payload"}}})
			scr.config.EditorMode = config.GUI
			scr.focusedPanel = tc.panel
			scr.hasResponse = true
			scr.response = request.Response{Body: "previous response"}
			scr.showOperationError("previous operation failed")
			if tc.panel == focusedPanelResponse {
				scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			}
			scr, cmd := updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'i'}})
			if cmd == nil || scr.operationError != "previous operation failed" {
				t.Fatal("starting an editor prematurely cleared the operational error")
			}
			scr, _ = updateScreen(t, scr, cmd())
			if scr.operationError != "" || !scr.hasResponse || scr.response.Body != "previous response" || scr.documents[0].Request.Body != "payload" {
				t.Fatal("successful editor completion did not clear only the operational error")
			}
		})
	}
}

func TestOperationalErrorsDoNotOverwriteHTTPError(t *testing.T) {
	scr := newScreenWithDeps([]document.Document{{Path: "original.curl"}}, &fakeWriter{}, nil)
	scr.responseError = "network failed"
	scr.showOperationError("save failed")
	if scr.responseError != "network failed" || scr.hasResponse || scr.fatalError {
		t.Fatal("operational error changed HTTP error state")
	}
	if view := scr.renderResponse(); !strings.Contains(view, "save failed") || !strings.Contains(view, "network failed") {
		t.Fatalf("independent errors were not both visible: %q", view)
	}
	if !scr.writeSelectedRequest("") || scr.operationError != "" || scr.responseError != "network failed" {
		t.Fatal("successful save cleared the HTTP error")
	}
}

func TestNewHTTPResultClearsOperationalError(t *testing.T) {
	for _, tc := range []struct {
		name  string
		err   error
		fatal bool
	}{
		{"success", nil, false},
		{"HTTP failure", errors.New("network failed"), false},
		{"fatal failure", errors.New("fatal setup failure"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scr := newScreen([]document.Document{{Path: "original.curl"}})
			scr.hasResponse = true
			scr.response = request.Response{Status: "200 OK", Body: "previous response"}
			scr.requestInFlight = true
			scr.inFlightRequestID = 7
			scr.showOperationError("save failed")
			nextResponse := request.Response{Status: "201 Created", StatusCode: 201, Body: "new response"}
			scr, _ = updateScreen(t, scr, presentationrequest.RequestResultMessage{
				RequestID: 7, Response: nextResponse, Err: tc.err, Fatal: tc.fatal,
			})
			if scr.operationError != "" || scr.requestInFlight || scr.inFlightRequestID != 0 || scr.fatalError != tc.fatal {
				t.Fatal("new HTTP result did not complete with independent error state")
			}
			if tc.err == nil {
				if !scr.hasResponse || scr.responseError != "" || !reflect.DeepEqual(scr.response, nextResponse) {
					t.Fatal("successful HTTP result was not applied")
				}
			} else if scr.hasResponse || scr.responseError != tc.err.Error() || !reflect.DeepEqual(scr.response, request.Response{}) {
				t.Fatal("HTTP failure no longer clears the previous response as before")
			}
			if view := scr.renderResponse(); strings.Contains(view, "save failed") || (tc.fatal && !strings.Contains(view, "Press any key to quit.")) {
				t.Fatalf("HTTP result rendered stale operation error or lost fatal prompt: %q", view)
			}
		})
	}
}

func TestStaleHTTPResultDoesNotClearOperationalError(t *testing.T) {
	scr := newScreen([]document.Document{{Path: "original.curl"}})
	scr.requestInFlight = true
	scr.inFlightRequestID = 7
	scr.hasResponse = true
	scr.response = request.Response{Body: "previous response"}
	scr.showOperationError("save failed")
	previous := scr.response
	scr, _ = updateScreen(t, scr, presentationrequest.RequestResultMessage{RequestID: 6, Response: request.Response{Body: "stale"}})
	if scr.operationError != "save failed" || !reflect.DeepEqual(scr.response, previous) || !scr.requestInFlight || scr.inFlightRequestID != 7 {
		t.Fatal("stale response changed current operation or request state")
	}
}

func TestCancelRetainsExistingPolicyAndClearsOperationalError(t *testing.T) {
	scr := newScreen([]document.Document{{Path: "original.curl"}})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	scr.requestCancel = cancel
	scr.requestInFlight = true
	scr.inFlightRequestID = 7
	scr.hasResponse = true
	scr.response = request.Response{Body: "previous response"}
	scr.showOperationError("save failed")
	scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyEsc})
	if ctx.Err() == nil || scr.requestInFlight || scr.hasResponse || scr.operationError != "" || scr.responseError != "Request canceled" {
		t.Fatal("cancel policy changed or stale operational error remained")
	}
	if !reflect.DeepEqual(scr.response, request.Response{}) {
		t.Fatal("cancel no longer clears the previous response")
	}
}

func TestSwitchingRequestsClearsResponseAndOperationalError(t *testing.T) {
	scr := newScreen([]document.Document{{Path: "one.curl"}, {Path: "two.curl"}})
	scr.hasResponse = true
	scr.response = request.Response{Body: "previous response"}
	scr.showOperationError("save failed")
	scr, _ = updateScreen(t, scr, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if scr.selectedRequestIndex != 1 || scr.hasResponse || scr.operationError != "" || scr.responseError != "" {
		t.Fatal("request navigation retained another request's response/error")
	}
}

func TestOperationalErrorWithoutResponseAndWhileExecuting(t *testing.T) {
	scr := newScreen(nil)
	scr.showOperationError("operation failed")
	if got := scr.renderResponse(); got != "Error:\noperation failed" {
		t.Fatalf("error without response = %q", got)
	}
	scr.requestInFlight = true
	if got := scr.renderResponse(); !strings.Contains(got, "operation failed") || !strings.Contains(got, "Executing request...") {
		t.Fatalf("in-flight state hid operational error: %q", got)
	}
}

type failingLoader struct {
	err error
}

func (l failingLoader) Load(string) (document.Document, error) {
	return document.Document{}, l.err
}

func TestEditorErrorKeepsSelectedResponseTabVisible(t *testing.T) {
	for _, tc := range []struct {
		name, content string
		tab           response.Tab
	}{
		{"stats", "Status: 200 OK", response.TabStats},
		{"body", "preserved response", response.TabBody},
		{"headers", "X-Preserved", response.TabHeaders},
		{"raw", "Body:", response.TabRaw},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scr := newScreen([]document.Document{{Path: "original.curl"}})
			scr.hasResponse = true
			scr.response = request.Response{
				Status: "200 OK", StatusCode: 200, Body: "preserved response",
				Headers: request.NewHeadersFrom(map[string][]string{"X-Preserved": {"one"}}),
			}
			scr.responsePanel.SelectTab(tc.tab)
			scr, _ = updateScreen(t, scr, responseEditorClosedMsg{err: errors.New("editor failed")})
			view := scr.renderResponse(80)
			if !strings.Contains(view, "editor failed") || !strings.Contains(view, tc.content) {
				t.Fatalf("error hid selected response tab: %q", view)
			}
			if scr.responsePanel.SelectedTab() != tc.tab {
				t.Fatal("editor error changed selected tab")
			}
		})
	}
}
