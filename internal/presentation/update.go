package presentation

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jzes/reqman/internal/domain/request"
	presentationcommandpanel "github.com/jzes/reqman/internal/presentation/commandpanel"
)

func (scr Screen) updateWindowSize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	scr.width = msg.Width
	scr.height = msg.Height
	scr.ensureSelectedRequestVisible()
	return scr, nil
}

func (scr Screen) processKeyMessage(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyCtrlC {
		scr.cancelBodyEdit()
		return scr, tea.Quit
	}
	if scr.fatalError {
		scr.cancelBodyEdit()
		return scr, tea.Quit
	}
	if scr.helpOpen {
		if msg.Type == tea.KeyEsc {
			scr.helpOpen = false
		}
		return scr, nil
	}
	if scr.commandPanel.Open {
		commandInput := scr.commandPanel.Input
		action := scr.commandPanel.HandleKey(msg)
		switch action {
		case presentationcommandpanel.ActionQuit:
			scr.cancelBodyEdit()
			return scr, tea.Quit
		case presentationcommandpanel.ActionWrite:
			scr.writeSelectedRequest(writeCommandName(commandInput))
		case presentationcommandpanel.ActionRun:
			if !scr.requestInFlight {
				if cmd := scr.startRequest(); cmd != nil {
					return scr, tea.Batch(cmd, scr.statusSpinner.Tick)
				}
			}
		case presentationcommandpanel.ActionWriteRun:
			if !scr.writeSelectedRequest("") {
				return scr, nil
			}
			if !scr.requestInFlight {
				if cmd := scr.startRequest(); cmd != nil {
					return scr, tea.Batch(cmd, scr.statusSpinner.Tick)
				}
			}
		case presentationcommandpanel.ActionWriteQuit:
			if !scr.writeSelectedRequest("") {
				return scr, nil
			}
			scr.cancelBodyEdit()
			return scr, tea.Quit
		case presentationcommandpanel.ActionHelp:
			scr.helpOpen = true
		case presentationcommandpanel.ActionAdd:
			scr.createRequest()
		}
		return scr, nil
	}
	if scr.newRequestPanel.Open {
		return scr.processNewRequestPanel(msg)
	}
	if msg.Type == tea.KeyEsc && scr.requestInFlight {
		scr.cancelRequest()
		return scr, nil
	}
	if msg.Type == tea.KeyEsc {
		return scr.processEscapeKey()
	}

	if scr.insertMode {
		return scr.processInsertMode(msg)
	}

	return scr.processNormalMode(msg)
}

func (scr Screen) processEscapeKey() (tea.Model, tea.Cmd) {
	if scr.focusedPanel == focusedPanelURL {
		result := scr.url.HandleEscape()
		if result == urlEscapeIgnored {
			return scr, nil
		}
		scr.syncURLToSelectedRequest()
		if result == urlEscapeToPanel {
			scr.insertMode = false
		}
		return scr, nil
	}
	if scr.focusedPanel == focusedPanelHeaders {
		scr.syncHeadersToSelectedRequest()
	}
	scr.insertMode = false
	scr.methodSelectorOpen = false
	scr.url.Blur()
	return scr, nil
}

func (scr Screen) processNormalMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == ':' {
		scr.commandPanel.Activate(commandPrompt)
		return scr, nil
	}

	if scr.methodSelectorOpen {
		return scr.processMethodSelector(msg)
	}

	if msg.Type != tea.KeyRunes || len(msg.Runes) != 1 {
		if msg.Type == tea.KeyEnter || msg.Type == tea.KeySpace {
			scr.methodSelectorOpen = scr.focusedPanel == focusedPanelMethod
			if scr.focusedPanel == focusedPanelDoButton && !scr.requestInFlight {
				if cmd := scr.startRequest(); cmd != nil {
					return scr, tea.Batch(cmd, scr.statusSpinner.Tick)
				}
			}
		}
		return scr, nil
	}

	switch msg.Runes[0] {
	case 'a':
		if scr.focusedPanel == focusedPanelRequests {
			scr.newRequestPanel.ActivateWithTitle("New Request", "")
		}
	case '[':
		if scr.focusedPanel == focusedPanelResponse {
			scr.responsePanel.SelectPreviousTab()
		}
	case ']':
		if scr.focusedPanel == focusedPanelResponse {
			scr.responsePanel.SelectNextTab()
		}
	case 'h':
		scr.focusLeftPanel()
	case 'l':
		scr.focusRightPanel()
	case 'i':
		if scr.focusedPanel == focusedPanelResponse {
			scr.insertMode = true
			return scr, nil
		}
		if scr.focusedPanel == focusedPanelURL {
			scr.insertMode = true
			cmd := scr.url.EnterNavigationMode()
			return scr, cmd
		}
		if scr.focusedPanel == focusedPanelBody {
			return scr.startBodyEdit()
		}
		if scr.focusedPanel != focusedPanelRequests && scr.focusedPanel != focusedPanelMethod && scr.focusedPanel != focusedPanelDoButton {
			scr.insertMode = true
			if scr.focusedPanel == focusedPanelHeaders {
				scr.ensureEditableHeaderRow()
			}
		}
	case 'j':
		if scr.focusedPanel == focusedPanelRequests {
			scr.selectNextRequest()
		} else {
			scr.focusLowerPanel()
		}
	case 'k':
		if scr.focusedPanel == focusedPanelRequests {
			scr.selectPreviousRequest()
		} else {
			scr.focusUpperPanel()
		}
	case 'm':
		scr.methodSelectorOpen = scr.focusedPanel == focusedPanelMethod
	}

	return scr, nil
}

func (scr Screen) processNewRequestPanel(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		scr.newRequestPanel.Close()
		scr.focusedPanel = focusedPanelRequests
	case tea.KeyEnter:
		name := scr.newRequestPanel.Input
		scr.newRequestPanel.Close()
		scr.createNamedRequest(name)
	case tea.KeyRunes:
		scr.newRequestPanel.Input += string(msg.Runes)
	case tea.KeyBackspace:
		scr.newRequestPanel.Input, _ = removeLastRune(scr.newRequestPanel.Input)
	}

	return scr, nil
}

func writeCommandName(input string) string {
	fields := strings.Fields(input)
	if len(fields) < 2 || fields[0] != commandPrompt+"w" {
		return ""
	}
	return fields[1]
}

func (scr Screen) processMethodSelector(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyEnter {
		if method, ok := scr.methodList.SelectedItem().(methodItem); ok {
			scr.setSelectedRequestMethod(request.Method(method))
		}
		scr.methodSelectorOpen = false
		return scr, nil
	}

	var cmd tea.Cmd
	scr.methodList, cmd = scr.methodList.Update(msg)
	return scr, cmd
}

func (scr Screen) processInsertMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch scr.focusedPanel {
	case focusedPanelResponse:
		switch msg.Type {
		case tea.KeyTab:
			scr.responsePanel.SelectNextTab()
		case tea.KeyShiftTab:
			scr.responsePanel.SelectPreviousTab()
		case tea.KeyRunes:
			if len(msg.Runes) == 1 {
				switch msg.Runes[0] {
				case 'h', '[':
					scr.responsePanel.SelectPreviousTab()
				case 'l', ']':
					scr.responsePanel.SelectNextTab()
				case 'i':
					return scr.startResponseEdit()
				}
			}
		}
	case focusedPanelURL:
		switch scr.url.Mode() {
		case urlPanelModeNavigate:
			cmd, _ := scr.url.UpdateNavigationMode(msg)
			return scr, cmd
		case urlPanelModeInsert:
			cmd, changed := scr.url.UpdateEditor(msg)
			if changed {
				scr.syncURLToSelectedRequest()
			}
			return scr, cmd
		}
	case focusedPanelHeaders:
		if scr.headersEditor.Update(msg) {
			scr.syncHeadersToSelectedRequest()
		}
	}

	return scr, nil
}
