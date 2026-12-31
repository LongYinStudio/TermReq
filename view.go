package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *uiModel) rebuildResponseContent() {
	if m.responseView.Width <= 0 {
		return
	}

	width := max(20, m.responseView.Width)
	headerMeta := pluralize(len(m.response.HeaderLines), "header", "headers")
	bodyMeta := pluralize(len(m.response.BodyLines), "line", "lines")

	lines := make([]string, 0, len(m.response.HeaderLines)+len(m.response.BodyLines)+6)

	appendHeaders := func() {
		lines = append(lines, sectionLineMeta("Headers", headerMeta, width))
		if len(m.response.HeaderLines) == 0 {
			lines = append(lines, styles.muted.Render("  <empty>"))
			return
		}
		lines = append(lines, renderResponseLines(m.response.HeaderLines, width, m.wrapResponse, false)...)
	}

	appendBody := func() {
		lines = append(lines, sectionLineMeta(m.response.BodyLabel, bodyMeta, width))
		lines = append(lines, renderResponseLines(m.response.BodyLines, width, m.wrapResponse, m.response.BodyIsJSON)...)
	}

	switch m.responseTab {
	case responseTabBody:
		appendBody()
	case responseTabHeaders:
		appendHeaders()
	default:
		appendHeaders()
		lines = append(lines, "")
		appendBody()
	}

	m.responseView.SetContent(strings.Join(lines, "\n"))
	m.responseView.GotoTop()
}

func (m uiModel) View() string {
	if !m.ready {
		return styles.app.Render("Loading...")
	}
	if m.width < 80 || m.height < 24 {
		return styles.app.Render("Terminal too small. Minimum size: 80x24.")
	}

	header := m.renderHeader()
	message := m.renderMessage()
	requestPane := m.renderRequestPane()
	responsePane := m.renderResponsePane()

	var body string
	if m.layout.stacked {
		body = lipgloss.JoinVertical(lipgloss.Left, requestPane, responsePane)
	} else {
		body = lipgloss.JoinHorizontal(lipgloss.Top, requestPane, strings.Repeat(" ", panelGap), responsePane)
	}

	footer := m.renderShortcutStrip()
	return styles.app.Width(m.width).Render(
		lipgloss.JoinVertical(lipgloss.Left, header, message, body, footer),
	)
}

func (m uiModel) renderHeader() string {
	state := "IDLE"
	stateView := styles.headerValue.Render(state)
	if m.sending {
		stateView = styles.messageInfo.Render(m.spinner.View() + " SENDING")
	}
	parts := []string{
		styles.headerBadge.Render("TermReq"),
	}

	if m.width >= 96 {
		parts = append(parts, styles.headerSubtle.Render("terminal HTTP client"))
	}

	parts = append(parts,
		styles.headerLabel.Render("METHOD"),
		methodLipgloss(m.methods[m.methodIndex]).Render(m.methods[m.methodIndex]),
	)

	if m.width >= 110 {
		parts = append(parts,
			styles.headerLabel.Render("URL"),
			styles.headerValue.Render(truncateText(strings.TrimSpace(m.urlInput.Value()), max(16, m.width/4))),
		)
	}

	parts = append(parts,
		styles.headerLabel.Render("FOCUS"),
		styles.headerValue.Render(strings.ToUpper(m.focusLabel())),
		styles.headerLabel.Render("STATE"),
		stateView,
	)
	return styles.headerBar.Width(max(0, m.width-styles.headerBar.GetHorizontalFrameSize())).Render(strings.Join(parts, "  "))
}

func (m uiModel) renderMessage() string {
	indicator := messageLipgloss(m.messageLevel).Render("●")
	if m.sending {
		indicator = m.spinner.View()
	}
	text := messageLipgloss(m.messageLevel).Render(m.message)
	return styles.messageBar.
		Width(max(0, m.width-styles.messageBar.GetHorizontalFrameSize())).
		Render(indicator + " " + text)
}

func (m uiModel) renderShortcutStrip() string {
	items := []string{
		styles.headerLabel.Render("KEYS"),
		renderShortcut("tab", "focus"),
		renderShortcut("shift+tab", "back"),
		renderShortcut("ctrl+s", "send"),
		renderShortcut("paste cURL", "import"),
		renderShortcut("ctrl+c", "quit"),
	}

	if m.sending {
		items = append(items, renderShortcut("esc", "cancel"))
	} else if m.width >= 100 {
		items = append(items, renderShortcut("ctrl+e", "export"))
	}

	if m.width >= 112 {
		items = append(items, m.renderFocusShortcutHints()...)
	}

	line := strings.Join(items, "  ")
	maxLineWidth := max(0, m.width-styles.helpBar.GetHorizontalFrameSize())
	return styles.helpBar.
		Width(maxLineWidth).
		MaxWidth(maxLineWidth).
		Render(line)
}

func (m uiModel) renderFocusShortcutHints() []string {
	switch m.focus {
	case focusMethod:
		return []string{renderShortcut("left/right", "method")}
	case focusHeaderKey, focusHeaderValue:
		return []string{
			renderShortcut("up/down", "row"),
			renderShortcut("alt+←/→", "key/value"),
			renderShortcut("ctrl+n", "add"),
			renderShortcut("ctrl+d", "delete"),
		}
	case focusBody:
		return []string{renderShortcut("ctrl+p", "format JSON")}
	case focusHistory:
		return []string{
			renderShortcut("up/down", "history"),
			renderShortcut("enter", "load"),
			renderShortcut("ctrl+d", "delete"),
		}
	case focusResponse:
		return []string{
			renderShortcut("←/→", "tab"),
			renderShortcut("w", "wrap"),
			renderShortcut("y", "copy"),
		}
	default:
		return nil
	}
}

func renderShortcut(keyText, desc string) string {
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		styles.headerValue.Render(keyText),
		" ",
		styles.hint.Render(desc),
	)
}

func (m uiModel) renderRequestPane() string {
	panelStyle := styles.panel
	active := m.focus != focusResponse && m.focus != focusHistory
	if active {
		panelStyle = styles.panelActive
	}
	detail := "Tab to edit request"
	if active {
		detail = "editing " + m.focusLabel()
	}

	rows := []string{
		m.renderPaneTitle("REQUEST", active, detail, m.layout.requestContentWidth),
		m.renderMethodRow(m.layout.requestContentWidth),
		m.renderInputRow("URL", m.urlInput.View(), m.focus == focusURL, m.layout.requestContentWidth),
		m.renderInputRow("TIMEOUT", m.timeoutInput.View(), m.focus == focusTimeout, m.layout.requestContentWidth),
		m.renderHeaderEditor(),
		sectionLineMeta("Body", bodySummary(m.bodyInput.Value()), m.layout.requestContentWidth),
		m.renderArea(m.bodyInput.View(), m.focus == focusBody, m.layout.requestContentWidth),
	}

	content := lipgloss.NewStyle().
		Width(m.layout.requestContentWidth).
		MaxWidth(m.layout.requestContentWidth).
		Height(m.layout.requestContentHeight).
		MaxHeight(m.layout.requestContentHeight).
		Render(lipgloss.JoinVertical(lipgloss.Left, rows...))

	return panelStyle.Render(content)
}

func (m uiModel) renderResponsePane() string {
	panelStyle := styles.panel
	active := m.focus == focusResponse || m.focus == focusHistory
	if active {
		panelStyle = styles.panelActive
	}
	detail := "Tab to response"
	if m.focus == focusHistory {
		detail = "browse saved requests"
	} else if active {
		detail = "scroll response"
	}

	title := "RESPONSE"
	var body string
	if m.focus == focusHistory {
		title = "HISTORY"
		body = lipgloss.JoinVertical(
			lipgloss.Left,
			m.renderPaneTitle(title, active, detail, m.layout.responseContentWidth),
			m.renderHistorySummary(m.layout.responseContentWidth),
			m.renderHistoryBrowser(),
		)
	} else {
		body = lipgloss.JoinVertical(
			lipgloss.Left,
			m.renderPaneTitle(title, active, detail, m.layout.responseContentWidth),
			m.renderResponseSummary(m.layout.responseContentWidth),
			m.renderResponseTabs(m.layout.responseContentWidth),
			m.responseView.View(),
		)
	}

	content := lipgloss.NewStyle().
		Width(m.layout.responseContentWidth).
		MaxWidth(m.layout.responseContentWidth).
		Height(m.layout.responseContentHeight).
		MaxHeight(m.layout.responseContentHeight).
		Render(body)

	return panelStyle.Render(content)
}

func (m uiModel) renderResponseSummary(width int) string {
	status := truncateText(m.response.Status, max(8, width/3))
	metrics := []string{
		renderMetric("STATUS", status, statusLipgloss(m.response.Status)),
		renderMetric("TIME", m.response.Duration, styles.metricValue),
		renderMetric("SIZE", m.response.Size, styles.metricValue),
		renderMetric("PROTO", m.response.Proto, styles.metricValue),
	}
	if width < 56 {
		metrics = metrics[:3]
	}
	if width < 42 {
		metrics = metrics[:2]
	}
	if width < 30 {
		metrics = metrics[:1]
	}

	line := strings.Join(metrics, "  ")
	return styles.field.
		Width(max(10, width-styles.field.GetHorizontalFrameSize())).
		MaxWidth(max(10, width-styles.field.GetHorizontalFrameSize())).
		Render(line)
}

func (m uiModel) renderResponseTabs(width int) string {
	tabs := []struct {
		id    responseTab
		label string
	}{
		{id: responseTabAll, label: "1:All"},
		{id: responseTabBody, label: "2:Body"},
		{id: responseTabHeaders, label: fmt.Sprintf("3:Headers(%d)", len(m.response.HeaderLines))},
	}

	parts := make([]string, 0, len(tabs)+1)
	for _, tab := range tabs {
		style := styles.tabInactive
		if m.responseTab == tab.id {
			style = styles.tabActive
		}
		parts = append(parts, style.Render(tab.label))
	}

	wrapLabel := "WRAP:OFF"
	if m.wrapResponse {
		wrapLabel = "WRAP:ON"
	}
	left := strings.Join(parts, " ")
	right := styles.sectionMeta.Render(wrapLabel)

	line := left
	if lipgloss.Width(left)+lipgloss.Width(right)+2 <= width {
		gap := width - lipgloss.Width(left) - lipgloss.Width(right)
		line = left + strings.Repeat(" ", gap) + right
	}

	return lipgloss.NewStyle().Width(width).MaxWidth(width).Render(line)
}

func renderMetric(label, value string, valueStyle lipgloss.Style) string {
	if strings.TrimSpace(value) == "" {
		value = "-"
	}
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		styles.metricLabel.Render(label),
		" ",
		valueStyle.Render(value),
	)
}

func (m uiModel) renderPaneTitle(title string, active bool, detail string, width int) string {
	titleStyle := styles.panelTitle
	if active {
		titleStyle = styles.panelTitleActive
	}

	titleView := titleStyle.Render(title)
	detailWidth := max(0, width-lipgloss.Width(titleView)-1)
	detailView := styles.hint.Render(truncateText(detail, detailWidth))
	return lipgloss.NewStyle().
		Width(width).
		MaxWidth(width).
		Render(lipgloss.JoinHorizontal(lipgloss.Top, titleView, " ", detailView))
}

func (m uiModel) renderMethodRow(width int) string {
	active := m.focus == focusMethod
	rowStyle := styles.field
	if active {
		rowStyle = styles.fieldActive
	}

	label := styles.label.Render("METHOD")
	if active {
		label = styles.labelActive.Render("METHOD")
	}

	chips := make([]string, 0, len(m.methods))
	for index, method := range m.methods {
		chipStyle := styles.methodChip
		if index == m.methodIndex {
			chipStyle = methodLipgloss(method)
		}
		chips = append(chips, chipStyle.Render(method))
	}
	selector := lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(chips, " "))
	contentWidth := max(10, width-rowStyle.GetHorizontalFrameSize())

	line := lipgloss.JoinHorizontal(lipgloss.Top, label, " ", selector)
	if lipgloss.Width(line) > contentWidth {
		value := methodLipgloss(m.methods[m.methodIndex]).Render(m.methods[m.methodIndex])
		hint := styles.hint.Render("  left/right cycle")
		line = lipgloss.JoinHorizontal(lipgloss.Top, label, " ", value, hint)
	}

	return rowStyle.
		Width(contentWidth).
		MaxWidth(contentWidth).
		Render(line)
}

func (m uiModel) renderInputRow(label, content string, active bool, width int) string {
	rowStyle := styles.field
	if active {
		rowStyle = styles.fieldActive
	}
	labelView := styles.label.Render(label)
	if active {
		labelView = styles.labelActive.Render(label)
	}
	contentWidth := max(10, width-rowStyle.GetHorizontalFrameSize())
	valueWidth := max(10, contentWidth-lipgloss.Width(labelView)-1)
	value := lipgloss.NewStyle().Width(valueWidth).Render(content)
	return rowStyle.
		Width(contentWidth).
		MaxWidth(contentWidth).
		Render(lipgloss.JoinHorizontal(lipgloss.Top, labelView, " ", value))
}

func (m uiModel) renderHeaderEditor() string {
	offset := headerViewportStart(m.selectedHeaderRow, m.layout.headerRowsVisible, len(m.headerRows))
	end := min(len(m.headerRows), offset+m.layout.headerRowsVisible)
	lines := []string{
		sectionLineMeta("Headers", headerEditorSummary(offset, end, len(m.headerRows)), m.layout.requestContentWidth),
		m.renderHeaderColumns(),
	}

	for i := 0; i < m.layout.headerRowsVisible; i++ {
		rowIndex := offset + i
		if rowIndex >= len(m.headerRows) {
			showHint := rowIndex == len(m.headerRows) && m.headerFocusActive()
			lines = append(lines, m.renderEmptyHeaderRow(showHint))
			continue
		}
		lines = append(lines, m.renderHeaderRow(rowIndex))
	}

	lines = append(lines, styles.hint.Render("Ctrl+N add row  Ctrl+D delete row"))
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (m uiModel) renderHeaderColumns() string {
	index := styles.rowIndex.Render(" # ")
	keyLabel := styles.tableHeader.Width(m.layout.headerKeyWidth).Render("KEY")
	valueLabel := styles.tableHeader.Width(m.layout.headerValueWidth).Render("VALUE")
	return lipgloss.JoinHorizontal(lipgloss.Top, index, " ", keyLabel, " ", valueLabel)
}

func (m uiModel) renderHeaderRow(index int) string {
	row := m.headerRows[index]
	selected := index == m.selectedHeaderRow && m.headerFocusActive()
	keyActive := selected && m.focus == focusHeaderKey
	valueActive := selected && m.focus == focusHeaderValue

	indexStyle := styles.rowIndex
	if selected {
		indexStyle = styles.rowIndexActive
	}

	keyStyle := styles.field
	valueStyle := styles.field
	if selected {
		keyStyle = styles.fieldSelected
		valueStyle = styles.fieldSelected
	}
	if keyActive {
		keyStyle = styles.fieldActive
	}
	if valueActive {
		valueStyle = styles.fieldActive
	}

	keyCell := keyStyle.Width(m.layout.headerKeyWidth).MaxWidth(m.layout.headerKeyWidth).Render(row.keyInput.View())
	valueCell := valueStyle.Width(m.layout.headerValueWidth).MaxWidth(m.layout.headerValueWidth).Render(row.valueInput.View())

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		indexStyle.Render(fmt.Sprintf("%2d ", index+1)),
		" ",
		keyCell,
		" ",
		valueCell,
	)
}

func (m uiModel) renderEmptyHeaderRow(showHint bool) string {
	index := styles.rowIndex.Render("   ")
	keyText := ""
	valueText := ""
	if showHint {
		keyText = styles.muted.Render("new header name")
		valueText = styles.muted.Render("value")
	}

	keyCell := styles.field.Width(m.layout.headerKeyWidth).MaxWidth(m.layout.headerKeyWidth).Render(keyText)
	valueCell := styles.field.Width(m.layout.headerValueWidth).MaxWidth(m.layout.headerValueWidth).Render(valueText)
	return lipgloss.JoinHorizontal(lipgloss.Top, index, " ", keyCell, " ", valueCell)
}

func (m uiModel) headerFocusActive() bool {
	return m.focus == focusHeaderKey || m.focus == focusHeaderValue
}

func (m uiModel) renderArea(content string, active bool, width int) string {
	wrap := styles.textareaWrap
	if active {
		wrap = styles.textareaActive
	}
	contentWidth := max(10, width-wrap.GetHorizontalFrameSize())
	return wrap.Width(contentWidth).MaxWidth(width).Render(content)
}

func (m uiModel) renderHistorySummary(width int) string {
	summary := "No saved requests"
	if len(m.historyEntries) > 0 {
		selected := m.selectedHistory
		if selected < 0 {
			selected = 0
		}
		if selected >= len(m.historyEntries) {
			selected = len(m.historyEntries) - 1
		}
		entry := m.historyEntries[selected]
		summary = fmt.Sprintf(
			"%s  timeout %s  %s",
			entry.Request.Method,
			fallbackHistoryValue(entry.Request.Timeout, defaultTimeout.String()),
			entry.SavedAt.Local().Format("2006-01-02 15:04"),
		)
	}
	return styles.field.
		Width(max(10, width-styles.field.GetHorizontalFrameSize())).
		MaxWidth(max(10, width-styles.field.GetHorizontalFrameSize())).
		Render(truncateText(summary, max(10, width-styles.field.GetHorizontalFrameSize())))
}

func (m uiModel) renderHistoryBrowser() string {
	visibleRows := max(1, m.layout.responseContentHeight-4)
	offset := headerViewportStart(m.selectedHistory, visibleRows, len(m.historyEntries))
	end := min(len(m.historyEntries), offset+visibleRows)
	lines := []string{
		sectionLineMeta("Saved Requests", historySummary(offset, end, len(m.historyEntries)), m.layout.responseContentWidth),
	}

	if len(m.historyEntries) == 0 {
		lines = append(lines, styles.muted.Render("  No saved requests yet. Send a request to capture it here."))
	} else {
		for index := offset; index < end; index++ {
			lines = append(lines, m.renderHistoryRow(index, m.layout.responseContentWidth))
		}
	}

	lines = append(lines, styles.hint.Render("Enter load  Ctrl+D delete  Up/Down navigate"))
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (m uiModel) renderHistoryRow(index, width int) string {
	entry := m.historyEntries[index]
	selected := index == m.selectedHistory
	active := selected && m.focus == focusHistory

	rowStyle := styles.field
	if selected {
		rowStyle = styles.fieldSelected
	}
	if active {
		rowStyle = styles.fieldActive
	}

	contentWidth := max(10, width-rowStyle.GetHorizontalFrameSize())
	marker := " "
	if selected {
		marker = ">"
	}
	markerPart := styles.headerValue.Render(marker)
	datePart := styles.hint.Render(entry.SavedAt.Local().Format("01-02 15:04"))
	methodPart := methodLipgloss(entry.Request.Method).Render(entry.Request.Method)
	urlWidth := max(6, contentWidth-lipgloss.Width(markerPart)-lipgloss.Width(datePart)-lipgloss.Width(methodPart)-3)
	urlPart := styles.text.Render(truncateText(entry.Request.URL, urlWidth))

	line := lipgloss.JoinHorizontal(lipgloss.Top, markerPart, " ", datePart, " ", methodPart, " ", urlPart)
	return rowStyle.Width(contentWidth).MaxWidth(contentWidth).Render(line)
}

func (m uiModel) focusLabel() string {
	switch m.focus {
	case focusMethod:
		return "method"
	case focusURL:
		return "url"
	case focusTimeout:
		return "timeout"
	case focusHeaderKey:
		return "header key"
	case focusHeaderValue:
		return "header value"
	case focusBody:
		return "body"
	case focusHistory:
		return "history"
	case focusResponse:
		return "response"
	default:
		return "unknown"
	}
}
