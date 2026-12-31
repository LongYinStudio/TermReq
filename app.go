package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type App struct {
	stdin  *os.File
	stdout *os.File
}

func NewApp(stdin, stdout *os.File) *App {
	return &App{stdin: stdin, stdout: stdout}
}

func (a *App) Run() error {
	historyPath, historyPathErr := defaultHistoryPath()
	historyEntries, historyLoadErr := loadHistory(historyPath)

	model := newUIModelWithHistory(historyPath, historyEntries)
	switch {
	case historyPathErr != nil:
		model.message = fmt.Sprintf("History unavailable: %v", historyPathErr)
		model.messageLevel = "error"
	case historyLoadErr != nil:
		model.message = fmt.Sprintf("History unavailable: %v", historyLoadErr)
		model.messageLevel = "error"
	}

	program := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
		tea.WithInput(a.stdin),
		tea.WithOutput(a.stdout),
	)
	_, err := program.Run()
	return err
}

type focusTarget int

const (
	focusMethod focusTarget = iota
	focusURL
	focusTimeout
	focusHeaderKey
	focusHeaderValue
	focusBody
	focusHistory
	focusResponse
)

type responseTab int

const (
	responseTabAll responseTab = iota
	responseTabBody
	responseTabHeaders
)

type requestDoneMsg struct {
	seq     int
	result  requestResult
	request RequestSpec
}

type headerRow struct {
	keyInput   textinput.Model
	valueInput textinput.Model
}

type uiModel struct {
	width  int
	height int
	ready  bool

	focus       focusTarget
	methods     []string
	methodIndex int

	urlInput          textinput.Model
	timeoutInput      textinput.Model
	headerRows        []headerRow
	selectedHeaderRow int
	bodyInput         textarea.Model
	responseView      viewport.Model
	keys              uiKeyMap
	historyPath       string
	historyEntries    []HistoryEntry
	selectedHistory   int

	message       string
	messageLevel  string
	sending       bool
	requestSeq    int
	cancelRequest context.CancelFunc
	spinner       spinner.Model
	response      ResponseView
	responseTab   responseTab
	wrapResponse  bool

	layout uiLayout
}

func newUIModel() uiModel {
	return newUIModelWithHistory("", nil)
}

func newUIModelWithHistory(historyPath string, historyEntries []HistoryEntry) uiModel {
	urlInput := newTextInput("https://httpbin.org/get")
	timeoutInput := newTextInput("30s")
	bodyInput := newTextArea("")
	bodyInput.Placeholder = "{\n  \"hello\": \"world\"\n}"

	responseView := viewport.New(0, 0)
	responseView.MouseWheelEnabled = true

	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color(colorInfo))

	model := uiModel{
		focus:             focusURL,
		methods:           []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		methodIndex:       0,
		urlInput:          urlInput,
		timeoutInput:      timeoutInput,
		headerRows:        []headerRow{newHeaderRow("Accept", "application/json")},
		selectedHeaderRow: 0,
		bodyInput:         bodyInput,
		responseView:      responseView,
		keys:              newUIKeyMap(),
		historyPath:       historyPath,
		historyEntries:    append([]HistoryEntry(nil), historyEntries...),
		selectedHistory:   0,
		message:           "Ready. Paste a browser cURL anywhere to import, Ctrl+S sends.",
		messageLevel:      "info",
		spinner:           sp,
		response:          placeholderResponse(),
		responseTab:       responseTabAll,
		wrapResponse:      true,
	}

	model.normalizeHistorySelection()
	model.syncFocus()
	return model
}

func newTextInput(value string) textinput.Model {
	input := textinput.New()
	input.Prompt = ""
	input.SetValue(value)
	input.CursorEnd()
	input.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(colorText))
	input.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(colorText))
	input.PlaceholderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(colorMuted))
	return input
}

func newHeaderInput(value, placeholder string) textinput.Model {
	input := newTextInput(value)
	input.Placeholder = placeholder
	return input
}

func newHeaderRow(keyValue, valueValue string) headerRow {
	return headerRow{
		keyInput:   newHeaderInput(keyValue, "Header-Name"),
		valueInput: newHeaderInput(valueValue, "value"),
	}
}

func newTextArea(value string) textarea.Model {
	area := textarea.New()
	area.Prompt = ""
	area.ShowLineNumbers = false
	area.SetValue(value)
	area.FocusedStyle.Base = lipgloss.NewStyle()
	area.FocusedStyle.CursorLine = lipgloss.NewStyle()
	area.FocusedStyle.Text = lipgloss.NewStyle().Foreground(lipgloss.Color(colorText))
	area.FocusedStyle.Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color(colorMuted))
	area.BlurredStyle.Base = lipgloss.NewStyle()
	area.BlurredStyle.Text = lipgloss.NewStyle().Foreground(lipgloss.Color(colorText))
	area.BlurredStyle.Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color(colorMuted))
	area.BlurredStyle.CursorLine = lipgloss.NewStyle()
	area.EndOfBufferCharacter = ' '
	area.SetCursor(0)
	return area
}

func (m uiModel) Init() tea.Cmd {
	return textarea.Blink
}

func (m uiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		m.applyLayout()
		return m, nil

	case tea.MouseMsg:
		if msg.Action == tea.MouseActionPress {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				if m.focus == focusHistory {
					m.moveHistorySelection(-1)
				} else {
					m.responseView.ScrollUp(3)
				}
				return m, nil
			case tea.MouseButtonWheelDown:
				if m.focus == focusHistory {
					m.moveHistorySelection(1)
				} else {
					m.responseView.ScrollDown(3)
				}
				return m, nil
			}
		}
		return m, nil

	case spinner.TickMsg:
		if !m.sending {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case requestDoneMsg:
		if msg.seq != m.requestSeq {
			return m, nil
		}
		m.sending = false
		m.cancelRequest = nil
		if msg.result.canceled {
			m.message = msg.result.message
			m.messageLevel = msg.result.level
			return m, nil
		}
		m.response = msg.result.view
		m.message = msg.result.message
		m.messageLevel = msg.result.level
		if err := m.appendHistory(msg.request); err != nil {
			m.message = fmt.Sprintf("%s (history save failed: %v)", msg.result.message, err)
			m.messageLevel = "error"
		}
		m.rebuildResponseContent()
		return m, nil

	case tea.KeyMsg:
		if msg.Paste {
			if handled := m.handleCurlPaste(string(msg.Runes)); handled {
				return m, nil
			}
		}

		switch {
		case key.Matches(msg, m.keys.Quit):
			if m.cancelRequest != nil {
				m.cancelRequest()
				m.cancelRequest = nil
			}
			return m, tea.Quit
		case key.Matches(msg, m.keys.Cancel):
			if m.sending {
				return m.handleCancelRequest()
			}
		case key.Matches(msg, m.keys.NextFocus):
			m.moveFocus(1)
			return m, nil
		case key.Matches(msg, m.keys.PrevFocus):
			m.moveFocus(-1)
			return m, nil
		case key.Matches(msg, m.keys.Send):
			return m.handleSend()
		case key.Matches(msg, m.keys.ExportCurl):
			return m.handleExportCurl()
		}

		if handled := m.handleFocusedKey(msg); handled {
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.focus {
	case focusURL:
		m.urlInput, cmd = m.urlInput.Update(msg)
	case focusTimeout:
		m.timeoutInput, cmd = m.timeoutInput.Update(msg)
	case focusHeaderKey:
		row := m.currentHeaderRow()
		row.keyInput, cmd = row.keyInput.Update(msg)
		m.headerRows[m.selectedHeaderRow] = row
	case focusHeaderValue:
		row := m.currentHeaderRow()
		row.valueInput, cmd = row.valueInput.Update(msg)
		m.headerRows[m.selectedHeaderRow] = row
	case focusBody:
		m.bodyInput, cmd = m.bodyInput.Update(msg)
	case focusHistory:
	case focusResponse:
		m.responseView, cmd = m.responseView.Update(msg)
	}

	return m, cmd
}

func (m *uiModel) handleSend() (tea.Model, tea.Cmd) {
	if m.sending {
		m.message = "Request already in flight (press Esc to cancel)."
		m.messageLevel = "info"
		return *m, nil
	}

	if _, err := parseTimeoutValue(m.timeoutInput.Value()); err != nil {
		m.response = requestErrorResult(err).view
		m.message = err.Error()
		m.messageLevel = "error"
		m.rebuildResponseContent()
		return *m, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.requestSeq++
	m.cancelRequest = cancel
	m.sending = true
	m.message = fmt.Sprintf("Sending %s %s (Esc to cancel)", m.methods[m.methodIndex], strings.TrimSpace(m.urlInput.Value()))
	m.messageLevel = "info"

	request := m.currentRequestSpec()

	return *m, tea.Batch(
		m.spinner.Tick,
		requestCmd(ctx, m.requestSeq, request),
	)
}

func (m *uiModel) handleCancelRequest() (tea.Model, tea.Cmd) {
	if m.cancelRequest != nil {
		m.cancelRequest()
		m.cancelRequest = nil
	}
	m.requestSeq++
	m.sending = false
	m.message = "Request canceled."
	m.messageLevel = "info"
	return *m, nil
}

func (m *uiModel) handleExportCurl() (tea.Model, tea.Cmd) {
	request := m.currentRequestSpec()
	curlCmd := exportCurlCommand(request)

	if err := copyToClipboard(curlCmd); err != nil {
		m.message = fmt.Sprintf("Export failed: %v", err)
		m.messageLevel = "error"
		return *m, nil
	}

	m.message = fmt.Sprintf("Copied cURL command to clipboard (%s).", formatBytes(len(curlCmd)))
	m.messageLevel = "success"
	return *m, nil
}

func copyToClipboard(text string) error {
	return clipboard.WriteAll(text)
}

func (m *uiModel) currentRequestSpec() RequestSpec {
	headers := make([]headerPair, 0, len(m.headerRows))
	for _, row := range m.headerRows {
		keyValue := strings.TrimSpace(row.keyInput.Value())
		valueValue := strings.TrimSpace(row.valueInput.Value())
		if keyValue == "" && valueValue == "" {
			continue
		}
		headers = append(headers, headerPair{Key: keyValue, Value: valueValue})
	}

	return normalizeRequestSpec(RequestSpec{
		Method:  m.methods[m.methodIndex],
		URL:     m.urlInput.Value(),
		Timeout: m.timeoutInput.Value(),
		Headers: headers,
		Body:    m.bodyInput.Value(),
	})
}

func (m *uiModel) applyRequestSpec(request RequestSpec) {
	request = normalizeRequestSpec(request)

	m.setMethod(request.Method)
	m.urlInput.SetValue(request.URL)
	m.urlInput.CursorEnd()
	timeoutValue := request.Timeout
	if timeoutValue == "" {
		timeoutValue = defaultTimeout.String()
	}
	m.timeoutInput.SetValue(timeoutValue)
	m.timeoutInput.CursorEnd()
	m.bodyInput.SetValue(request.Body)

	if len(request.Headers) == 0 {
		m.headerRows = []headerRow{newHeaderRow("", "")}
	} else {
		m.headerRows = make([]headerRow, 0, len(request.Headers))
		for _, header := range request.Headers {
			m.headerRows = append(m.headerRows, newHeaderRow(header.Key, header.Value))
		}
	}
	m.selectedHeaderRow = 0
	m.applyLayout()
	m.syncFocus()
}

func (m *uiModel) appendHistory(request RequestSpec) error {
	request = normalizeRequestSpec(request)
	if isEmptyRequestSpec(request) {
		return nil
	}

	entry := HistoryEntry{
		SavedAt: time.Now(),
		Request: request,
	}

	entries := make([]HistoryEntry, 0, len(m.historyEntries)+1)
	entries = append(entries, entry)
	for _, existing := range m.historyEntries {
		if requestSpecsEqual(existing.Request, request) {
			continue
		}
		entries = append(entries, existing)
		if len(entries) >= maxHistoryEntries {
			break
		}
	}

	m.historyEntries = entries
	m.selectedHistory = 0
	m.applyLayout()
	return saveHistory(m.historyPath, m.historyEntries)
}

func (m *uiModel) applySelectedHistory() bool {
	if len(m.historyEntries) == 0 {
		m.message = "History is empty."
		m.messageLevel = "info"
		return true
	}

	m.normalizeHistorySelection()
	entry := m.historyEntries[m.selectedHistory]
	m.applyRequestSpec(entry.Request)
	m.message = fmt.Sprintf(
		"Loaded history: %s %s",
		entry.Request.Method,
		truncateText(entry.Request.URL, 72),
	)
	m.messageLevel = "success"
	return true
}

func (m *uiModel) deleteSelectedHistory() bool {
	if len(m.historyEntries) == 0 {
		m.message = "History is already empty."
		m.messageLevel = "info"
		return true
	}

	m.normalizeHistorySelection()
	removed := m.historyEntries[m.selectedHistory]
	m.historyEntries = append(m.historyEntries[:m.selectedHistory], m.historyEntries[m.selectedHistory+1:]...)
	m.normalizeHistorySelection()
	m.applyLayout()

	if err := saveHistory(m.historyPath, m.historyEntries); err != nil {
		m.message = fmt.Sprintf("History delete failed: %v", err)
		m.messageLevel = "error"
		return true
	}

	m.message = fmt.Sprintf(
		"Deleted history: %s %s",
		removed.Request.Method,
		truncateText(removed.Request.URL, 72),
	)
	m.messageLevel = "success"
	return true
}

func (m *uiModel) normalizeHistorySelection() {
	if len(m.historyEntries) == 0 {
		m.selectedHistory = 0
		return
	}
	if m.selectedHistory < 0 {
		m.selectedHistory = 0
	}
	if m.selectedHistory >= len(m.historyEntries) {
		m.selectedHistory = len(m.historyEntries) - 1
	}
}

func (m *uiModel) moveHistorySelection(delta int) {
	if len(m.historyEntries) == 0 {
		return
	}
	m.selectedHistory += delta
	m.normalizeHistorySelection()
}

func requestCmd(ctx context.Context, seq int, request RequestSpec) tea.Cmd {
	headers := make([]string, 0, len(request.Headers))
	for _, header := range request.Headers {
		headers = append(headers, fmt.Sprintf("%s: %s", header.Key, header.Value))
	}

	timeout, _ := parseTimeoutValue(request.Timeout)
	return func() tea.Msg {
		return requestDoneMsg{
			seq: seq,
			result: performRequestWithContext(
				ctx,
				request.Method,
				request.URL,
				timeout,
				headers,
				request.Body,
			),
			request: request,
		}
	}
}

func (m *uiModel) handleCurlPaste(raw string) bool {
	if !looksLikeCurlPaste(raw) {
		return false
	}

	imported, err := parseCurlCommand(raw)
	if err != nil {
		m.message = err.Error()
		m.messageLevel = "error"
		return true
	}

	m.applyCurlImport(imported)
	return true
}

func (m *uiModel) applyCurlImport(imported curlImport) {
	method := strings.ToUpper(strings.TrimSpace(imported.Method))
	if method == "" {
		method = "GET"
	}
	m.setMethod(method)

	m.urlInput.SetValue(imported.URL)
	m.urlInput.CursorEnd()
	if imported.Timeout != "" {
		m.timeoutInput.SetValue(imported.Timeout)
		m.timeoutInput.CursorEnd()
	}
	m.bodyInput.SetValue(imported.Body)

	if len(imported.Headers) == 0 {
		m.headerRows = []headerRow{newHeaderRow("", "")}
	} else {
		m.headerRows = make([]headerRow, 0, len(imported.Headers))
		for _, header := range imported.Headers {
			m.headerRows = append(m.headerRows, newHeaderRow(header.Key, header.Value))
		}
	}
	m.selectedHeaderRow = 0

	m.message = fmt.Sprintf(
		"Imported cURL: %s %s (%s, body %d bytes).",
		m.methods[m.methodIndex],
		truncateText(imported.URL, 72),
		pluralize(len(imported.Headers), "header", "headers"),
		len(imported.Body),
	)
	m.messageLevel = "success"

	m.applyLayout()
	m.syncFocus()
}

func (m *uiModel) setMethod(method string) {
	for index, candidate := range m.methods {
		if strings.EqualFold(candidate, method) {
			m.methodIndex = index
			return
		}
	}
	m.methods = append(m.methods, method)
	m.methodIndex = len(m.methods) - 1
}

func (m *uiModel) handleFocusedKey(msg tea.KeyMsg) bool {
	switch m.focus {
	case focusMethod:
		switch msg.String() {
		case "left", "h":
			m.methodIndex = (m.methodIndex - 1 + len(m.methods)) % len(m.methods)
			return true
		case "right", "l":
			m.methodIndex = (m.methodIndex + 1) % len(m.methods)
			return true
		default:
			typed := strings.ToUpper(msg.String())
			if len(typed) == 1 {
				for index, method := range m.methods {
					if strings.HasPrefix(method, typed) {
						m.methodIndex = index
						return true
					}
				}
			}
		}

	case focusHeaderKey, focusHeaderValue:
		switch {
		case key.Matches(msg, m.keys.AddHeader):
			m.addHeaderRow()
			return true
		case key.Matches(msg, m.keys.DeleteHeader):
			m.deleteHeaderRow()
			return true
		}

		switch msg.String() {
		case "up":
			m.moveHeaderRow(-1)
			return true
		case "down":
			m.moveHeaderRow(1)
			return true
		case "alt+left":
			if m.focus == focusHeaderValue {
				m.focus = focusHeaderKey
				m.syncFocus()
				return true
			}
		case "alt+right":
			if m.focus == focusHeaderKey {
				m.focus = focusHeaderValue
				m.syncFocus()
				return true
			}
		case "left":
			if m.focus == focusHeaderValue && m.currentHeaderRow().valueInput.Position() == 0 {
				m.focus = focusHeaderKey
				m.syncFocus()
				return true
			}
		case "right":
			if m.focus == focusHeaderKey {
				keyInput := m.currentHeaderRow().keyInput
				if keyInput.Position() >= len([]rune(keyInput.Value())) {
					m.focus = focusHeaderValue
					m.syncFocus()
					return true
				}
			}
		}

	case focusBody:
		if key.Matches(msg, m.keys.FormatJSON) {
			body := strings.TrimSpace(m.bodyInput.Value())
			if body == "" {
				m.message = "Body is empty."
				m.messageLevel = "info"
				return true
			}
			pretty, ok := prettyJSON([]byte(body))
			if !ok {
				m.message = "Body is not valid JSON."
				m.messageLevel = "error"
				return true
			}
			m.bodyInput.SetValue(pretty)
			m.message = "Body formatted as JSON."
			m.messageLevel = "success"
			return true
		}

	case focusHistory:
		switch {
		case key.Matches(msg, m.keys.DeleteHistory):
			return m.deleteSelectedHistory()
		case key.Matches(msg, m.keys.ApplyHistory):
			return m.applySelectedHistory()
		}

		switch msg.String() {
		case "up", "k":
			m.moveHistorySelection(-1)
			return true
		case "down", "j":
			m.moveHistorySelection(1)
			return true
		}

	case focusResponse:
		switch msg.String() {
		case "left", "h":
			m.setResponseTab((m.responseTab + 2) % 3)
			return true
		case "right", "l":
			m.setResponseTab((m.responseTab + 1) % 3)
			return true
		case "1":
			m.setResponseTab(responseTabAll)
			return true
		case "2":
			m.setResponseTab(responseTabBody)
			return true
		case "3":
			m.setResponseTab(responseTabHeaders)
			return true
		case "w":
			m.wrapResponse = !m.wrapResponse
			m.rebuildResponseContent()
			state := "off"
			if m.wrapResponse {
				state = "on"
			}
			m.message = fmt.Sprintf("Response soft wrap %s.", state)
			m.messageLevel = "info"
			return true
		case "y":
			m.copyCurrentResponse()
			return true
		}
	}

	return false
}

func (m *uiModel) setResponseTab(tab responseTab) {
	if m.responseTab == tab {
		return
	}
	m.responseTab = tab
	m.rebuildResponseContent()
}

func (m *uiModel) copyCurrentResponse() {
	var text string
	var label string
	if m.responseTab == responseTabHeaders {
		text = strings.Join(m.response.HeaderLines, "\n")
		label = "response headers"
	} else {
		text = m.response.RawBody
		if text == "" {
			text = strings.Join(m.response.BodyLines, "\n")
		}
		label = "response body"
	}

	if strings.TrimSpace(text) == "" || text == "<empty>" {
		m.message = fmt.Sprintf("No %s to copy.", label)
		m.messageLevel = "info"
		return
	}
	if err := copyToClipboard(text); err != nil {
		m.message = fmt.Sprintf("Copy failed: %v", err)
		m.messageLevel = "error"
		return
	}
	m.message = fmt.Sprintf("Copied %s to clipboard (%s).", label, formatBytes(len(text)))
	m.messageLevel = "success"
}

func (m *uiModel) moveFocus(delta int) {
	target := (int(m.focus) + delta + int(focusResponse) + 1) % (int(focusResponse) + 1)
	m.focus = focusTarget(target)
	m.syncFocus()
}

func (m *uiModel) syncFocus() {
	m.urlInput.Blur()
	m.timeoutInput.Blur()
	m.bodyInput.Blur()
	for index := range m.headerRows {
		m.headerRows[index].keyInput.Blur()
		m.headerRows[index].valueInput.Blur()
	}

	switch m.focus {
	case focusURL:
		m.urlInput.Focus()
	case focusTimeout:
		m.timeoutInput.Focus()
	case focusHeaderKey:
		row := m.currentHeaderRow()
		row.keyInput.Focus()
		m.headerRows[m.selectedHeaderRow] = row
	case focusHeaderValue:
		row := m.currentHeaderRow()
		row.valueInput.Focus()
		m.headerRows[m.selectedHeaderRow] = row
	case focusBody:
		m.bodyInput.Focus()
	case focusHistory, focusResponse:
	}
}

func (m *uiModel) currentHeaderRow() headerRow {
	if len(m.headerRows) == 0 {
		m.headerRows = []headerRow{newHeaderRow("", "")}
		m.selectedHeaderRow = 0
	}
	if m.selectedHeaderRow < 0 {
		m.selectedHeaderRow = 0
	}
	if m.selectedHeaderRow >= len(m.headerRows) {
		m.selectedHeaderRow = len(m.headerRows) - 1
	}
	return m.headerRows[m.selectedHeaderRow]
}

func (m *uiModel) moveHeaderRow(delta int) {
	if len(m.headerRows) == 0 {
		return
	}
	next := m.selectedHeaderRow + delta
	if next < 0 {
		next = 0
	}
	if next >= len(m.headerRows) {
		next = len(m.headerRows) - 1
	}
	m.selectedHeaderRow = next
	m.syncFocus()
}

func (m *uiModel) addHeaderRow() {
	insertAt := m.selectedHeaderRow + 1
	if insertAt < 0 || insertAt > len(m.headerRows) {
		insertAt = len(m.headerRows)
	}

	m.headerRows = append(m.headerRows, headerRow{})
	copy(m.headerRows[insertAt+1:], m.headerRows[insertAt:])
	m.headerRows[insertAt] = newHeaderRow("", "")
	m.selectedHeaderRow = insertAt
	m.applyLayout()
	m.syncFocus()
}

func (m *uiModel) deleteHeaderRow() {
	if len(m.headerRows) == 0 {
		m.headerRows = []headerRow{newHeaderRow("", "")}
		m.selectedHeaderRow = 0
		m.syncFocus()
		return
	}

	if len(m.headerRows) == 1 {
		m.headerRows[0] = newHeaderRow("", "")
		m.selectedHeaderRow = 0
		m.syncFocus()
		return
	}

	m.headerRows = append(m.headerRows[:m.selectedHeaderRow], m.headerRows[m.selectedHeaderRow+1:]...)
	if m.selectedHeaderRow >= len(m.headerRows) {
		m.selectedHeaderRow = len(m.headerRows) - 1
	}
	m.applyLayout()
	m.syncFocus()
}

func (m *uiModel) headerLines() []string {
	lines := make([]string, 0, len(m.headerRows))
	for _, row := range m.headerRows {
		keyValue := strings.TrimSpace(row.keyInput.Value())
		valueValue := strings.TrimSpace(row.valueInput.Value())
		if keyValue == "" && valueValue == "" {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s: %s", keyValue, valueValue))
	}
	return lines
}
