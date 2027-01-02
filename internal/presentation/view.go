package presentation

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/jzes/reqman/internal/domain/request"
	"github.com/jzes/reqman/internal/presentation/panels/headers"
	"github.com/jzes/reqman/internal/presentation/panels/response"
)

func (scr Screen) View() string {
	screenWidth := scr.width
	if screenWidth == 0 {
		screenWidth = defaultScreenWidth
	}
	screenHeight := scr.height
	if screenHeight == 0 {
		screenHeight = defaultScreenHeight
	}
	contentHeight := max(1, screenHeight-topBarHeight)

	requestPanelContentHeight := scr.requestPanelContentHeight()
	sidebarLines := make([]string, 0, requestPanelContentHeight)
	if len(scr.requestPaths) == 0 {
		sidebarLines = append(sidebarLines, "  (empty)")
	} else {
		start := min(scr.requestScrollOffset, len(scr.requestPaths))
		end := min(len(scr.requestPaths), start+requestPanelContentHeight)
		for i, path := range scr.requestPaths[start:end] {
			requestIndex := start + i
			displayReq := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
			if len(displayReq) > 28 {
				displayReq = displayReq[:25] + "..."
			}

			prefix := "  "
			if requestIndex == scr.selectedRequestIndex {
				prefix = focusedStyle.Render(focusMarker)
			}
			sidebarLines = append(sidebarLines, fmt.Sprintf("%s%d. %s", prefix, requestIndex+1, displayReq))
		}
	}

	sidebarPanelStyle := styleForPanel(sidebarStyle, scr.focusedPanel == focusedPanelRequests, false)
	sidebar := renderPanelWithTitle(
		sidebarPanelStyle.
			Width(sidebarContentWidth).
			Height(requestPanelContentHeight),
		"Requests",
		strings.Join(sidebarLines, "\n"),
	)

	detailsWidth := max(0, screenWidth-lipgloss.Width(sidebar))
	panelContentWidth := max(0, detailsWidth-inputStyle.GetHorizontalFrameSize())
	panelStyle := inputStyle.Width(panelContentWidth)
	methodStyle := styleForPanel(inputStyle.Width(methodContentWidth), scr.focusedPanel == focusedPanelMethod, scr.methodSelectorOpen)
	headersStyle := styleForPanel(panelStyle, scr.focusedPanel == focusedPanelHeaders, scr.insertMode)
	bodyStyle := styleForPanel(panelStyle, scr.focusedPanel == focusedPanelBody, false)

	methodPanel := renderPanelWithTitle(methodStyle, "Method", focusedStyle.Render(focusMarker)+scr.renderMethodSelector())
	doButton := scr.renderDoButton()
	urlContentWidth := max(0, detailsWidth-lipgloss.Width(methodPanel)-lipgloss.Width(doButton)-inputStyle.GetHorizontalFrameSize())
	urlStyle := scr.url.Style(inputStyle.Width(urlContentWidth), scr.focusedPanel == focusedPanelURL)
	requestURL := scr.url.View(urlContentWidth, scr.focusedPanel == focusedPanelURL)
	urlPanel := renderPanelWithTitle(urlStyle, "URL", focusedStyle.Render(focusMarker)+requestURL)
	requestLine := lipgloss.JoinHorizontal(lipgloss.Top, methodPanel, urlPanel, doButton)

	headerColumnWidth := min(25, max(10, panelContentWidth/3))
	valueColumnWidth := max(10, panelContentWidth-headerColumnWidth-3)
	headers := renderPanelWithTitle(headersStyle, "Headers", scr.headersEditor.View(headerColumnWidth, valueColumnWidth, headers.ViewOptions{
		Focused:     scr.focusedPanel == focusedPanelHeaders,
		InsertMode:  scr.insertMode,
		FocusMarker: focusMarker,
		FocusStyle:  focusedStyle,
	}))

	usedHeight := lipgloss.Height(requestLine) + lipgloss.Height(headers)
	remainingPanelHeight := max(2, contentHeight-usedHeight-inputStyle.GetVerticalFrameSize()*2)
	bodyPanelHeight := max(1, remainingPanelHeight*2/5)
	responsePanelHeight := max(1, remainingPanelHeight-bodyPanelHeight)
	body := renderPanelWithTitle(
		bodyStyle.Height(bodyPanelHeight),
		"Body",
		scr.renderBody(panelContentWidth, bodyPanelHeight),
	)
	responseStyle := styleForPanel(panelStyle, scr.focusedPanel == focusedPanelResponse, scr.insertMode)
	response := renderPanelWithTitle(responseStyle.Height(responsePanelHeight), "Response", scr.renderResponse(panelContentWidth))
	details := lipgloss.JoinVertical(lipgloss.Left, requestLine, headers, body, response)

	mainView := lipgloss.JoinVertical(
		lipgloss.Left,
		renderTopBar(screenWidth),
		lipgloss.JoinHorizontal(lipgloss.Top, sidebar, details),
	)
	mainView = scr.newRequestPanel.Render(mainView, screenWidth)
	mainView = scr.renderHelpOverlay(mainView, screenWidth, screenHeight)
	return scr.commandPanel.Render(mainView, screenWidth)
}

func (scr Screen) renderHelpOverlay(baseView string, screenWidth int, screenHeight int) string {
	if !scr.helpOpen {
		return baseView
	}

	panelWidth := min(90, max(42, screenWidth*3/4))
	panelHeight := min(max(12, screenHeight*2/3), max(12, screenHeight-4))
	contentWidth := max(0, panelWidth-helpPanelStyle.GetHorizontalFrameSize())
	contentHeight := max(1, panelHeight-helpPanelStyle.GetVerticalFrameSize())
	content := renderHelpContent(contentWidth, contentHeight)
	panel := helpPanelStyle.Width(contentWidth).Height(contentHeight).Render(content)
	block := lipgloss.JoinVertical(lipgloss.Left, renderHelpTitleBar(lipgloss.Width(panel)), panel)
	panelLines := strings.Split(block, "\n")
	baseLines := strings.Split(baseView, "\n")
	insertAt := max(1, (screenHeight-lipgloss.Height(block))/2)
	leftOffset := max(0, (screenWidth-lipgloss.Width(block))/2)

	for len(baseLines) < insertAt+len(panelLines) {
		baseLines = append(baseLines, "")
	}
	for i, line := range panelLines {
		baseLines[insertAt+i] = overlayLine(baseLines[insertAt+i], line, leftOffset)
	}
	return strings.Join(baseLines, "\n")
}

func renderHelpTitleBar(width int) string {
	const (
		leftCap  = ""
		rightCap = ""
	)

	label := " Help "
	contentWidth := width - lipgloss.Width(leftCap) - lipgloss.Width(rightCap)
	if contentWidth <= 0 {
		return ""
	}
	leftPadding := max(0, (contentWidth-lipgloss.Width(label))/2)
	rightPadding := max(0, contentWidth-leftPadding-lipgloss.Width(label))
	content := strings.Repeat(" ", leftPadding) + label + strings.Repeat(" ", rightPadding)
	return helpTitleCapStyle(helpTitleColor()).Render(leftCap) + renderHelpTitleContent(content, contentWidth) + helpTitleCapStyle(helpTitleColor()).Render(rightCap)
}

func renderHelpTitleContent(text string, width int) string {
	var builder strings.Builder
	column := 0
	for _, r := range padOrTruncate(text, width) {
		builder.WriteString(helpTitleStyle(helpTitleColor()).Render(string(r)))
		column += lipgloss.Width(string(r))
	}
	return builder.String()
}

func helpTitleColor() lipgloss.Color {
	return themeColor(appTheme.Help)
}

func helpTitleStyle(color lipgloss.Color) lipgloss.Style {
	return lipgloss.NewStyle().Background(color).Foreground(themeColor(appTheme.HelpText)).Bold(true)
}

func helpTitleCapStyle(color lipgloss.Color) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(color)
}

func renderHelpContent(width int, height int) string {
	sections := []string{
		"Panels:",
		"- Requests lists the .curl files loaded from the current directory.",
		"- Method selects the HTTP verb for the active request.",
		"- URL edits the request target.",
		"- Headers edits key/value header rows.",
		"- Body previews the request payload; i opens it in $EDITOR.",
		"- Response shows status, body, headers, raw data, and request stats.",
		"Navigation is modal. In normal mode, use h/j/k/l to move between panels, i to edit, and : to open commands. In URL, the first i opens field navigation and another i starts inserting text. Body editing requires $EDITOR; save and close the editor to import changes, then :w to save the request.",
		"In editing mode, Esc returns to field navigation or leaves the panel editing mode. Headers uses Tab and Shift+Tab to switch between key and value. Response: i enters tabs (green border); h/l or Shift+Tab/Tab switch tabs; i opens the selected tab in $EDITOR; Esc returns to panel navigation. [ and ] also switch tabs.",
		"Main commands: :a creates a new request, :w saves, :w name saves as name.curl, :r runs, :wr saves and runs, :wq saves and quits, :q quits, and :? opens this help. Press Esc to close this panel.",
	}

	lines := make([]string, 0, height)
	for i, section := range sections {
		if i == 7 {
			lines = append(lines, "")
		}
		lines = append(lines, wrapText(section, max(1, width-4))...)
	}

	for len(lines) < height {
		lines = append(lines, "")
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	for i, line := range lines {
		lines[i] = "  " + padOrTruncate(line, max(0, width-4)) + "  "
	}
	return strings.Join(lines, "\n")
}

func wrapText(text string, width int) []string {
	if width <= 0 {
		return []string{""}
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}

	lines := []string{words[0]}
	for _, word := range words[1:] {
		current := lines[len(lines)-1]
		if lipgloss.Width(current)+1+lipgloss.Width(word) <= width {
			lines[len(lines)-1] = current + " " + word
			continue
		}
		lines = append(lines, word)
	}
	return lines
}

func overlayLine(baseLine, overlay string, leftOffset int) string {
	overlayWidth := lipgloss.Width(overlay)
	left := ansi.Cut(baseLine, 0, leftOffset)
	right := ansi.Cut(baseLine, leftOffset+overlayWidth, lipgloss.Width(baseLine))

	if leftWidth := lipgloss.Width(left); leftWidth < leftOffset {
		left += strings.Repeat(" ", leftOffset-leftWidth)
	}

	return left + overlay + right
}

func renderTopBar(width int) string {
	const (
		leftCap  = ""
		rightCap = ""
	)

	left := "Req-Man"
	right := ": to open commands"
	if width <= 0 {
		return ""
	}
	if width <= lipgloss.Width(leftCap)+lipgloss.Width(rightCap) {
		return topBarStyle.Width(width).Render(padOrTruncate(left, width))
	}

	contentWidth := width - lipgloss.Width(leftCap) - lipgloss.Width(rightCap)
	available := contentWidth - lipgloss.Width(left) - lipgloss.Width(right)
	if available < 1 {
		content := renderTopBarContent(padOrTruncate(left, contentWidth), contentWidth, contentWidth)
		return topBarCapStyle(topBarColor()).Render(leftCap) + content + topBarCapStyle(topBarColor()).Render(rightCap)
	}

	rightStart := lipgloss.Width(left) + available
	content := renderTopBarContent(left+strings.Repeat(" ", available)+right, contentWidth, rightStart)
	return topBarCapStyle(topBarColor()).Render(leftCap) + content + topBarCapStyle(topBarColor()).Render(rightCap)
}

func renderTopBarContent(text string, width int, alternateFromColumn int) string {
	var builder strings.Builder
	column := 0
	for _, r := range padOrTruncate(text, width) {
		color := topBarColor()
		style := topBarStyle.Background(color)
		if column >= alternateFromColumn {
			style = style.Foreground(themeColor(appTheme.PrimaryAlt))
		}
		builder.WriteString(style.Render(string(r)))
		column += lipgloss.Width(string(r))
	}
	return builder.String()
}

func topBarColor() lipgloss.Color {
	return themeColor(appTheme.Primary)
}

func topBarCapStyle(color lipgloss.Color) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(color)
}

func themeColor(value string) lipgloss.Color {
	return lipgloss.Color(value)
}

func (scr Screen) renderBody(width, height int) string {
	if scr.selectedRequestIndex < 0 || scr.selectedRequestIndex >= len(scr.documents) {
		return "(empty)"
	}
	body := scr.documents[scr.selectedRequestIndex].Request.Body
	if body == "" {
		return "(empty)"
	}
	lines := strings.Split(ansi.Hardwrap(body, max(1, width), true), "\n")
	return strings.Join(lines[:min(len(lines), max(1, height))], "\n")
}

func (scr Screen) renderResponse(widths ...int) string {
	content := scr.renderResponseContent(widths...)
	if scr.operationError == "" || scr.fatalError {
		return content
	}
	message := "Error:\n" + scr.operationError
	if !scr.hasResponse && !scr.requestInFlight && scr.responseError == "" {
		return message
	}
	return message + "\n\n" + content
}

func (scr Screen) renderResponseContent(widths ...int) string {
	if scr.requestInFlight {
		return "Executing request..."
	}

	if scr.fatalError {
		return "Fatal error:\n" + scr.responseError + "\n\nPress any key to quit."
	}

	if scr.responseError != "" {
		return "Error:\n" + scr.responseError
	}

	if !scr.hasResponse {
		return "(empty)"
	}

	width := defaultScreenWidth
	if len(widths) > 0 {
		width = widths[0]
	}

	focusedColor := appTheme.Focused
	if scr.focusedPanel == focusedPanelResponse && scr.insertMode {
		focusedColor = appTheme.Insert
	}
	return scr.responsePanel.View(scr.response, width, response.ViewOptions{
		FocusedColor: focusedColor,
		DefaultColor: appTheme.DefaultBorder,
	})
}

func (scr Screen) renderDoButton() string {
	contentStyle := lipgloss.NewStyle().
		Width(doButtonContentWidth).
		Align(lipgloss.Left)

	panelStyle := inputStyle.Width(doButtonContentWidth + 2)
	if scr.focusedPanel == focusedPanelDoButton {
		panelStyle = panelStyle.BorderForeground(themeColor(appTheme.Focused))
	}
	if scr.requestInFlight {
		panelStyle = panelStyle.BorderForeground(themeColor(appTheme.Pending))
	}

	content := "Ready"
	if scr.requestInFlight {
		content = "Doing... " + scr.statusSpinner.View()
	}

	return renderPanelWithTitle(panelStyle, "Status", contentStyle.Render(content))
}

func (scr Screen) renderMethodSelector() string {
	if scr.methodSelectorOpen {
		methodList := scr.methodList
		methodList.SetSize(14, 7)
		return methodList.View()
	}

	method := request.MethodGet
	if scr.loadedRequests[scr.selectedRequestIndex] {
		method = scr.documents[scr.selectedRequestIndex].Request.Method
	}

	selector := fmt.Sprintf("[%s]", method)
	if scr.focusedPanel == focusedPanelURL {
		return titleStyle.Render(selector)
	}
	return selector
}

func textWithCursor(text string, showCursor bool) string {
	if !showCursor {
		return text
	}
	return text + focusedStyle.Render("█")
}

func styleForPanel(style lipgloss.Style, focused bool, insertMode bool) lipgloss.Style {
	if !focused {
		return style
	}
	if insertMode {
		return style.BorderForeground(themeColor(appTheme.Insert))
	}
	return style.BorderForeground(themeColor(appTheme.Focused))
}

func renderPanelWithTitle(style lipgloss.Style, title string, content string) string {
	rendered := style.Render(content)
	lines := strings.Split(rendered, "\n")
	if len(lines) == 0 {
		return rendered
	}

	titleText := " " + title + " "
	titleWidth := lipgloss.Width(titleText)
	prefix := ansiPrefixPattern.FindString(lines[0])
	suffix := ansiSuffixPattern.FindString(lines[0])
	visibleTopBorder := ansiSequencePattern.ReplaceAllString(lines[0], "")
	topBorder := []rune(visibleTopBorder)
	if len(topBorder) <= titleWidth+1 {
		return rendered
	}

	lines[0] = prefix + string(topBorder[:1]) + titleText + string(topBorder[1+titleWidth:]) + suffix
	return strings.Join(lines, "\n")
}

func padOrTruncate(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(text) > width {
		return truncateRunes(text, width)
	}
	return text + strings.Repeat(" ", width-lipgloss.Width(text))
}

func truncateRunes(text string, width int) string {
	if width <= 0 {
		return ""
	}
	var builder strings.Builder
	for _, r := range text {
		candidate := builder.String() + string(r)
		if lipgloss.Width(candidate) > width {
			break
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

func newMethodList() list.Model {
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false
	delegate.SetHeight(1)
	delegate.SetSpacing(0)

	methods := list.New(httpMethodItems(), delegate, 14, 7)
	methods.SetShowTitle(false)
	methods.SetShowStatusBar(false)
	methods.SetShowPagination(false)
	methods.SetShowHelp(false)
	methods.SetFilteringEnabled(false)
	methods.DisableQuitKeybindings()
	return methods
}

func httpMethodItems() []list.Item {
	return []list.Item{
		methodItem(request.MethodGet),
		methodItem(request.MethodPost),
		methodItem(request.MethodPut),
		methodItem(request.MethodPatch),
		methodItem(request.MethodDelete),
		methodItem(request.MethodHead),
		methodItem(request.MethodOptions),
	}
}

type methodItem request.Method

func (i methodItem) FilterValue() string { return string(i) }
func (i methodItem) Title() string       { return string(i) }
func (i methodItem) Description() string { return "" }
