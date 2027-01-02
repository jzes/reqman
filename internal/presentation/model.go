// Package presentation contains the model for the TUI application.
package presentation

import (
	"context"
	"regexp"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jzes/reqman/internal/config"
	"github.com/jzes/reqman/internal/domain/document"
	"github.com/jzes/reqman/internal/domain/request"
	presentationcommandpanel "github.com/jzes/reqman/internal/presentation/commandpanel"
	"github.com/jzes/reqman/internal/presentation/panels/headers"
	"github.com/jzes/reqman/internal/presentation/panels/response"
	presentationrequest "github.com/jzes/reqman/internal/presentation/request"
	"github.com/jzes/reqman/internal/presentation/theme"
)

const (
	sidebarContentWidth  = 25
	methodContentWidth   = 14
	doButtonContentWidth = 10
	topBarHeight         = 1
	defaultScreenWidth   = 100
	defaultScreenHeight  = 30
	focusMarker          = "❯ "
	commandPrompt        = "❯"
)

type focusedPanel int

const (
	focusedPanelRequests focusedPanel = iota
	focusedPanelMethod
	focusedPanelURL
	focusedPanelDoButton
	focusedPanelHeaders
	focusedPanelBody
	focusedPanelResponse
)

var (
	ansiPrefixPattern   = regexp.MustCompile(`^(?:\x1b\[[0-9;]*m)+`)
	ansiSuffixPattern   = regexp.MustCompile(`(?:\x1b\[[0-9;]*m)+$`)
	ansiSequencePattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	appTheme            = theme.Terminal()
	titleStyle          = lipgloss.NewStyle().Bold(true)
	focusedStyle        = lipgloss.NewStyle().Foreground(theme.Color(appTheme.Focused))
	topBarStyle         = lipgloss.NewStyle().
				Background(theme.Color(appTheme.Primary)).
				Foreground(theme.Color(appTheme.PrimaryText))
	sidebarStyle = lipgloss.NewStyle().
			Width(25).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Color(appTheme.DefaultBorder)).
			Align(lipgloss.Left)
	inputStyle = lipgloss.NewStyle().
			Width(25).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Color(appTheme.DefaultBorder))
	helpPanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Color(appTheme.Help))
)

type Screen struct {
	config               config.Config
	editorCancel         context.CancelFunc
	url                  urlPanel
	methodList           list.Model
	methodSelectorOpen   bool
	requestPaths         []string
	documents            []document.Document
	loadedRequests       map[int]bool
	selectedRequestIndex int
	requestScrollOffset  int
	headersEditor        headers.Panel
	focusedPanel         focusedPanel
	insertMode           bool
	width                int
	height               int
	requestWriter        presentationrequest.RequestWriter
	requestDoer          presentationrequest.RequestDoer
	requestLoader        presentationrequest.RequestLoader
	statusSpinner        spinner.Model
	commandPanel         presentationcommandpanel.Panel
	newRequestPanel      presentationcommandpanel.Panel
	helpOpen             bool
	response             request.Response
	hasResponse          bool
	responseError        string
	operationError       string
	fatalError           bool
	responsePanel        response.Panel
	requestInFlight      bool
	requestCancel        context.CancelFunc
	nextRequestID        int
	inFlightRequestID    int
}

func NewScreen(requestPaths []string, rw presentationrequest.RequestWriter, rd presentationrequest.RequestDoer, rl presentationrequest.RequestLoader, cfg config.Config) Screen {
	screen := Screen{
		config:         cfg,
		requestPaths:   requestPaths,
		documents:      make([]document.Document, len(requestPaths)),
		loadedRequests: make(map[int]bool),
		headersEditor:  headers.NewPanel(),
		url:            newURLPanel(),
		methodList:     newMethodList(),
		responsePanel:  response.NewPanel(),
		statusSpinner:  spinner.New(spinner.WithSpinner(spinner.Line)),
		requestWriter:  rw,
		requestDoer:    rd,
		requestLoader:  rl,
	}

	screen.showSelectedRequestURL()
	screen.showSelectedRequestHeaders()
	screen.showSelectedRequestMethod()
	return screen
}

func (m Screen) Init() tea.Cmd {
	return nil
}

func (m Screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case bodyEditedMsg:
		return m.finishBodyEdit(msg)
	case responseEditorClosedMsg:
		return m.finishResponseEdit(msg)
	case tea.WindowSizeMsg:
		return m.updateWindowSize(msg)
	case presentationrequest.RequestResultMessage:
		if msg.RequestID != 0 && msg.RequestID != m.inFlightRequestID {
			return m, nil
		}
		msg.UpdateTarget(&m)
		m.operationError = ""
		m.requestCancel = nil
		m.inFlightRequestID = 0
		m.fatalError = msg.Fatal
		return m, nil
	case spinner.TickMsg:
		if !m.requestInFlight {
			return m, nil
		}

		var cmd tea.Cmd
		m.statusSpinner, cmd = m.statusSpinner.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		return m.processKeyMessage(msg)
	}
	return m, nil
}

func (m *Screen) SetRequestInFlight(inFlight bool) {
	m.requestInFlight = inFlight
}

func (m *Screen) SetResponseError(err string) {
	m.responseError = err
}

func (m *Screen) SetResponse(response request.Response) {
	m.response = response
}

func (m *Screen) SetHasResponse(hasResponse bool) {
	m.hasResponse = hasResponse
}
