package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	appChromeRows      = 3
	wideLayoutMinWidth = 118
	panelGap           = 1
	requestFixedRows   = 8
	responseFixedRows  = 3
	bodyMinRows        = 4
	bodyMaxRows        = 8
)

type uiLayout struct {
	stacked                bool
	requestWidth           int
	requestHeight          int
	responseWidth          int
	responseHeight         int
	requestContentWidth    int
	requestContentHeight   int
	responseContentWidth   int
	responseContentHeight  int
	headerRowsVisible      int
	bodyHeight             int
	responseViewportHeight int
	headerKeyWidth         int
	headerValueWidth       int
}

func (m *uiModel) applyLayout() {
	if m.width == 0 || m.height == 0 {
		return
	}

	m.layout = calculateLayout(m.width, m.height, len(m.headerRows))

	m.urlInput.Width = max(18, m.layout.requestContentWidth-12)
	m.timeoutInput.Width = max(10, m.layout.requestContentWidth-12)
	m.bodyInput.SetWidth(max(18, m.layout.requestContentWidth-styles.textareaWrap.GetHorizontalFrameSize()))
	m.bodyInput.SetHeight(m.layout.bodyHeight)

	for index := range m.headerRows {
		m.headerRows[index].keyInput.Width = m.layout.headerKeyWidth - 2
		m.headerRows[index].valueInput.Width = m.layout.headerValueWidth - 2
	}

	m.responseView.Width = m.layout.responseContentWidth
	m.responseView.Height = m.layout.responseViewportHeight

	m.rebuildResponseContent()
}

func calculateLayout(width, height, headerCount int) uiLayout {
	panelFrameWidth := styles.panel.GetHorizontalFrameSize()
	panelFrameHeight := styles.panel.GetVerticalFrameSize()
	contentHeight := max(8, height-appChromeRows)

	layout := uiLayout{stacked: width < wideLayoutMinWidth}
	if layout.stacked {
		layout.requestWidth = width
		layout.responseWidth = width
		minRequestHeight := panelFrameHeight + requestFixedRows + 3
		minResponseHeight := panelFrameHeight + responseFixedRows + 4
		layout.requestHeight = contentHeight * 62 / 100
		if layout.requestHeight < minRequestHeight {
			layout.requestHeight = minRequestHeight
		}
		if contentHeight-layout.requestHeight < minResponseHeight {
			layout.requestHeight = max(1, contentHeight-minResponseHeight)
		}
		layout.responseHeight = max(1, contentHeight-layout.requestHeight)
	} else {
		layout.requestWidth = max(50, width*44/100)
		layout.responseWidth = max(50, width-layout.requestWidth-panelGap)
		layout.requestHeight = contentHeight
		layout.responseHeight = contentHeight
	}

	layout.requestContentWidth = max(24, layout.requestWidth-panelFrameWidth)
	layout.requestContentHeight = max(1, layout.requestHeight-panelFrameHeight)
	layout.responseContentWidth = max(24, layout.responseWidth-panelFrameWidth)
	layout.responseContentHeight = max(1, layout.responseHeight-panelFrameHeight)

	available := max(1, layout.requestContentHeight-requestFixedRows)
	bodyFloor := min(bodyMinRows, max(1, available-1))
	preferredHeaderRows := min(max(1, headerCount), 6)
	maxHeaderRows := max(1, available-bodyFloor)
	layout.headerRowsVisible = min(preferredHeaderRows, maxHeaderRows)
	layout.bodyHeight = min(max(1, available-layout.headerRowsVisible), bodyMaxRows)
	layout.responseViewportHeight = max(1, layout.responseContentHeight-responseFixedRows)

	rowIndexWidth := 3
	headerContentWidth := max(20, layout.requestContentWidth-rowIndexWidth-2)
	layout.headerKeyWidth = max(12, headerContentWidth*34/100)
	layout.headerValueWidth = max(12, headerContentWidth-layout.headerKeyWidth)

	return layout
}

func headerViewportStart(cursor, visible, total int) int {
	if total <= visible {
		return 0
	}
	start := cursor - visible/2
	if start < 0 {
		return 0
	}
	if start > total-visible {
		return total - visible
	}
	return start
}

func fallbackHistoryValue(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func headerEditorSummary(start, end, total int) string {
	if total == 0 {
		return "0 rows"
	}
	if start == 0 && end >= total {
		return pluralize(total, "row", "rows")
	}
	return fmt.Sprintf("%d-%d/%d rows", start+1, end, total)
}

func historySummary(start, end, total int) string {
	if total == 0 {
		return "empty"
	}
	if start == 0 && end >= total {
		return pluralize(total, "entry", "entries")
	}
	return fmt.Sprintf("%d-%d/%d entries", start+1, end, total)
}

func bodySummary(body string) string {
	if strings.TrimSpace(body) == "" {
		return "empty"
	}
	return fmt.Sprintf("%s, %d bytes", pluralize(lineCount(body), "line", "lines"), len(body))
}

func lineCount(value string) int {
	value = strings.TrimRight(value, "\n")
	if value == "" {
		return 0
	}
	return strings.Count(value, "\n") + 1
}

func pluralize(count int, singular, plural string) string {
	if count == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %s", count, plural)
}

func truncateText(value string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(value) <= maxWidth {
		return value
	}
	if maxWidth <= 3 {
		return strings.Repeat(".", maxWidth)
	}

	suffix := "..."
	var builder strings.Builder
	for _, r := range value {
		next := builder.String() + string(r) + suffix
		if lipgloss.Width(next) > maxWidth {
			break
		}
		builder.WriteRune(r)
	}
	return builder.String() + suffix
}
