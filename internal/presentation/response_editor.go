package presentation

import (
	"context"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jzes/reqman/internal/adapter/bodyeditor"
	"github.com/jzes/reqman/internal/config"
)

type responseEditorClosedMsg struct {
	err error
}

func (scr Screen) startResponseEdit() (tea.Model, tea.Cmd) {
	if scr.editorCancel != nil || !scr.hasResponse {
		return scr, nil
	}
	mode := scr.config.EditorMode
	ctx, cancel := context.WithCancel(context.Background())
	content := scr.responsePanel.EditorContent(scr.response)
	session, err := bodyeditor.NewBuffer(ctx, mode, os.Getenv("EDITOR"), "response", content)
	if err != nil {
		cancel()
		scr.showOperationError(fmt.Sprintf("Failed to open response editor: %v", err))
		return scr, nil
	}
	scr.editorCancel = cancel
	finish := func(err error) tea.Msg {
		return responseEditorClosedMsg{err: err}
	}
	if mode == config.InLine {
		return scr, tea.Exec(session, finish)
	}
	return scr, func() tea.Msg { return finish(session.Run()) }
}

func (scr Screen) finishResponseEdit(msg responseEditorClosedMsg) (tea.Model, tea.Cmd) {
	scr.cancelBodyEdit()
	if msg.err != nil {
		scr.showOperationError(fmt.Sprintf("Failed to open response editor: %v", msg.err))
	} else {
		scr.operationError = ""
	}
	return scr, nil
}
