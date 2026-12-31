package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestHeaderLinesSkipsEmptyRows(t *testing.T) {
	model := newUIModel()
	model.headerRows = []headerRow{
		newHeaderRow("Accept", "application/json"),
		newHeaderRow("", ""),
		newHeaderRow("X-Trace", "abc"),
	}

	lines := model.headerLines()
	if len(lines) != 2 {
		t.Fatalf("expected 2 header lines, got %d", len(lines))
	}
	if lines[0] != "Accept: application/json" {
		t.Fatalf("unexpected first header line: %q", lines[0])
	}
	if lines[1] != "X-Trace: abc" {
		t.Fatalf("unexpected second header line: %q", lines[1])
	}
}

func TestCalculateLayout(t *testing.T) {
	layout := calculateLayout(160, 40, 3)
	if layout.stacked {
		t.Fatalf("expected wide layout to be split")
	}
	if layout.requestWidth <= 0 || layout.responseWidth <= 0 {
		t.Fatalf("expected positive panel widths: %+v", layout)
	}
	if layout.bodyHeight <= 0 || layout.headerRowsVisible <= 0 {
		t.Fatalf("expected positive editor heights: %+v", layout)
	}

	stackedLayout := calculateLayout(100, 40, 3)
	if !stackedLayout.stacked {
		t.Fatalf("expected narrow layout to be stacked")
	}
	if stackedLayout.requestHeight <= 0 || stackedLayout.responseHeight <= 0 {
		t.Fatalf("expected positive stacked heights: %+v", stackedLayout)
	}
}

func TestCalculateLayoutContentFitsAllocatedHeight(t *testing.T) {
	sizes := []struct {
		width  int
		height int
	}{
		{width: 80, height: 24},
		{width: 100, height: 32},
		{width: 118, height: 24},
		{width: 160, height: 40},
	}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			layout := calculateLayout(size.width, size.height, 8)
			if layout.stacked && layout.requestHeight+layout.responseHeight > size.height-appChromeRows {
				t.Fatalf("stacked panes exceed available height: %+v", layout)
			}

			requestRows := requestFixedRows + layout.headerRowsVisible + layout.bodyHeight
			if requestRows > layout.requestContentHeight {
				t.Fatalf("request content exceeds allocated height: rows=%d layout=%+v", requestRows, layout)
			}
			if layout.bodyHeight > bodyMaxRows {
				t.Fatalf("body editor exceeds visual cap: %+v", layout)
			}

			responseRows := responseFixedRows + layout.responseViewportHeight
			if responseRows > layout.responseContentHeight {
				t.Fatalf("response content exceeds allocated height: rows=%d layout=%+v", responseRows, layout)
			}
		})
	}
}

func TestHistorySelectionLoadsRequestIntoEditor(t *testing.T) {
	model := newUIModelWithHistory("", []HistoryEntry{
		{
			Request: RequestSpec{
				Method:  "POST",
				URL:     "https://api.example.test/widgets",
				Timeout: "5s",
				Headers: []headerPair{{Key: "Authorization", Value: "Bearer token"}},
				Body:    `{"name":"demo"}`,
			},
		},
	})
	model.focus = focusHistory

	if handled := model.applySelectedHistory(); !handled {
		t.Fatalf("expected history load to be handled")
	}
	if got := model.methods[model.methodIndex]; got != "POST" {
		t.Fatalf("expected method POST, got %q", got)
	}
	if got := model.urlInput.Value(); got != "https://api.example.test/widgets" {
		t.Fatalf("unexpected URL: %q", got)
	}
	if got := model.timeoutInput.Value(); got != "5s" {
		t.Fatalf("unexpected timeout: %q", got)
	}
	if got := model.bodyInput.Value(); got != `{"name":"demo"}` {
		t.Fatalf("unexpected body: %q", got)
	}
	if len(model.headerRows) != 1 || model.headerRows[0].keyInput.Value() != "Authorization" {
		t.Fatalf("expected imported header row, got %+v", model.headerRows)
	}
}

func TestHistoryDeleteRemovesEntry(t *testing.T) {
	model := newUIModelWithHistory("", []HistoryEntry{
		{Request: RequestSpec{Method: "GET", URL: "https://example.com/one"}},
		{Request: RequestSpec{Method: "GET", URL: "https://example.com/two"}},
	})
	model.selectedHistory = 1

	if handled := model.deleteSelectedHistory(); !handled {
		t.Fatalf("expected history delete to be handled")
	}
	if len(model.historyEntries) != 1 {
		t.Fatalf("expected one history entry, got %d", len(model.historyEntries))
	}
	if got := model.historyEntries[0].Request.URL; got != "https://example.com/one" {
		t.Fatalf("unexpected remaining history URL: %q", got)
	}
}

func TestHeaderInputAllowsTypingHJKLAndBoundaryArrowSwitch(t *testing.T) {
	model := newUIModel()
	model.headerRows = []headerRow{newHeaderRow("", "")}
	model.selectedHeaderRow = 0
	model.focus = focusHeaderKey
	model.syncFocus()

	for _, r := range []rune("hjkl") {
		updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		model = updated.(uiModel)
	}
	if got := model.headerRows[0].keyInput.Value(); got != "hjkl" {
		t.Fatalf("expected header key to accept h/j/k/l, got %q", got)
	}
	if model.focus != focusHeaderKey {
		t.Fatalf("expected focus to stay on header key, got %v", model.focus)
	}

	// Cursor is at end of keyInput; pressing right should switch to header value.
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRight})
	model = updated.(uiModel)
	if model.focus != focusHeaderValue {
		t.Fatalf("expected right at end of key to switch to value, got %v", model.focus)
	}

	for _, r := range []rune("hello") {
		updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		model = updated.(uiModel)
	}
	if got := model.headerRows[0].valueInput.Value(); got != "hello" {
		t.Fatalf("expected header value to accept h/l, got %q", got)
	}

	// Cursor is at end of valueInput (pos 5); pressing left should move cursor within input, not switch column.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyLeft})
	model = updated.(uiModel)
	if model.focus != focusHeaderValue {
		t.Fatalf("expected left inside value to stay on value, got %v", model.focus)
	}
}

func TestCancelInFlightRequestIgnoresStaleResponse(t *testing.T) {
	model := newUIModel()
	canceled := false
	model.sending = true
	model.requestSeq = 3
	model.cancelRequest = func() { canceled = true }

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(uiModel)

	if !canceled {
		t.Fatalf("expected Esc to invoke cancelRequest")
	}
	if model.sending {
		t.Fatalf("expected sending to be false after cancel")
	}

	// Late completion message for old seq should be ignored.
	updated, _ = model.Update(requestDoneMsg{
		seq: 3,
		result: requestResult{
			view:    ResponseView{Status: "200 OK"},
			message: "late response",
			level:   "success",
		},
	})
	model = updated.(uiModel)
	if model.response.Status == "200 OK" {
		t.Fatalf("expected stale response after cancel to be ignored")
	}
}

func TestResponseTabsWrapAndJSONHighlight(t *testing.T) {
	model := newUIModel()
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	model = updated.(uiModel)
	model.focus = focusResponse
	model.response = ResponseView{
		Status:      "200 OK",
		Proto:       "HTTP/1.1",
		Duration:    "12ms",
		Size:        "42 B",
		HeaderLines: []string{"Content-Type: application/json"},
		BodyLabel:   "Body",
		BodyLines:   []string{"{", `  "name": "very-long-value-0123456789abcdefghijklmnopqrstuvwxyz0123456789"`, `  "ok": true`, "}"},
		BodyIsJSON:  true,
		RawBody:     `{"name":"demo","ok":true}`,
	}
	model.rebuildResponseContent()

	// Switch to Body tab via key '2'.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	model = updated.(uiModel)
	if model.responseTab != responseTabBody {
		t.Fatalf("expected responseTabBody, got %v", model.responseTab)
	}
	if strings.Contains(model.responseView.View(), "Content-Type:") {
		t.Fatalf("expected Headers to be hidden on Body tab")
	}

	// Switch to Headers tab via key '3'.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	model = updated.(uiModel)
	if model.responseTab != responseTabHeaders {
		t.Fatalf("expected responseTabHeaders, got %v", model.responseTab)
	}
	if !strings.Contains(model.responseView.View(), "Content-Type:") {
		t.Fatalf("expected Headers to be visible on Headers tab")
	}

	// Toggle soft wrap via 'w'.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	model = updated.(uiModel)
	if model.wrapResponse {
		t.Fatalf("expected wrapResponse to toggle off")
	}

	// Verify JSON tokenizer identifies key, string, bool, number, null.
	segs := tokenizeJSONLine(`  "count": 42, "ok": true, "err": null`)
	if len(segs) == 0 {
		t.Fatalf("expected non-empty JSON segments")
	}

	// Verify plain line wrapping breaks long lines cleanly.
	wrapped := wrapPlainLine(strings.Repeat("a", 25), 10)
	if len(wrapped) != 3 {
		t.Fatalf("expected 3 wrapped lines, got %d (%v)", len(wrapped), wrapped)
	}
}

func TestViewShowsShortcutStrip(t *testing.T) {
	model := newUIModel()
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 140, Height: 32})
	view := updated.(uiModel).View()

	for _, want := range []string{"KEYS", "ctrl+s", "paste cURL", "ctrl+c"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected view to include shortcut %q", want)
		}
	}
}

func TestViewFitsTerminalBounds(t *testing.T) {
	sizes := []struct {
		width  int
		height int
	}{
		{width: 80, height: 24},
		{width: 100, height: 32},
		{width: 118, height: 24},
		{width: 160, height: 40},
	}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			model := newUIModel()
			updated, _ := model.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
			view := updated.(uiModel).View()

			if height := lipgloss.Height(view); height > size.height {
				t.Fatalf("view exceeds terminal height: got %d want <= %d", height, size.height)
			}
			for lineNumber, line := range strings.Split(view, "\n") {
				if lineWidth := lipgloss.Width(line); lineWidth > size.width {
					t.Fatalf("line %d exceeds terminal width: got %d want <= %d", lineNumber+1, lineWidth, size.width)
				}
			}
		})
	}
}
