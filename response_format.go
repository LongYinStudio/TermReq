package main

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

type styledSegment struct {
	text  string
	style lipgloss.Style
}

func renderResponseLines(lines []string, width int, wrap bool, isJSON bool) []string {
	contentWidth := max(10, width-2)
	rendered := make([]string, 0, len(lines))

	for _, line := range lines {
		if isJSON {
			segments := tokenizeJSONLine(line)
			if wrap {
				for _, wrapped := range wrapStyledSegments(segments, contentWidth) {
					rendered = append(rendered, "  "+wrapped)
				}
			} else {
				rendered = append(rendered, "  "+renderStyledSegments(segments))
			}
			continue
		}

		if wrap {
			for _, chunk := range wrapPlainLine(line, contentWidth) {
				rendered = append(rendered, styles.text.Render("  "+chunk))
			}
		} else {
			rendered = append(rendered, styles.text.Render("  "+line))
		}
	}

	return rendered
}

func wrapPlainLine(line string, maxWidth int) []string {
	if maxWidth <= 0 || lipgloss.Width(line) <= maxWidth {
		return []string{line}
	}

	var result []string
	var current strings.Builder
	currentWidth := 0

	for _, r := range line {
		rw := lipgloss.Width(string(r))
		if currentWidth > 0 && currentWidth+rw > maxWidth {
			result = append(result, current.String())
			current.Reset()
			currentWidth = 0
		}
		current.WriteRune(r)
		currentWidth += rw
	}
	if current.Len() > 0 || len(result) == 0 {
		result = append(result, current.String())
	}
	return result
}

func tokenizeJSONLine(line string) []styledSegment {
	var segments []styledSegment
	n := len(line)
	i := 0

	for i < n {
		ch := line[i]

		if ch == ' ' || ch == '\t' {
			start := i
			for i < n && (line[i] == ' ' || line[i] == '\t') {
				i++
			}
			segments = append(segments, styledSegment{text: line[start:i], style: styles.text})
			continue
		}

		if ch == '"' {
			start := i
			i++
			for i < n {
				if line[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if line[i] == '"' {
					i++
					break
				}
				i++
			}
			token := line[start:i]

			// Determine if this string token is an object key (followed by optional spaces and ':').
			j := i
			for j < n && (line[j] == ' ' || line[j] == '\t') {
				j++
			}
			if j < n && line[j] == ':' {
				segments = append(segments, styledSegment{text: token, style: styles.jsonKey})
			} else {
				segments = append(segments, styledSegment{text: token, style: styles.jsonString})
			}
			continue
		}

		if ch == '-' || (ch >= '0' && ch <= '9') {
			start := i
			i++
			for i < n && isJSONNumberChar(line[i]) {
				i++
			}
			segments = append(segments, styledSegment{text: line[start:i], style: styles.jsonNumber})
			continue
		}

		if strings.HasPrefix(line[i:], "true") && isJSONTokenBoundary(line, i+4) {
			segments = append(segments, styledSegment{text: "true", style: styles.jsonBool})
			i += 4
			continue
		}
		if strings.HasPrefix(line[i:], "false") && isJSONTokenBoundary(line, i+5) {
			segments = append(segments, styledSegment{text: "false", style: styles.jsonBool})
			i += 5
			continue
		}
		if strings.HasPrefix(line[i:], "null") && isJSONTokenBoundary(line, i+4) {
			segments = append(segments, styledSegment{text: "null", style: styles.jsonNull})
			i += 4
			continue
		}

		if strings.ContainsRune("{}[]:,", rune(ch)) {
			segments = append(segments, styledSegment{text: string(ch), style: styles.jsonPunct})
			i++
			continue
		}

		// Fallback for non-JSON lines (e.g., truncation banner).
		start := i
		i++
		for i < n && !strings.ContainsRune("\"{}[]:, \t", rune(line[i])) {
			i++
		}
		segments = append(segments, styledSegment{text: line[start:i], style: styles.text})
	}

	return segments
}

func isJSONNumberChar(b byte) bool {
	return (b >= '0' && b <= '9') || b == '.' || b == 'e' || b == 'E' || b == '+' || b == '-'
}

func isJSONTokenBoundary(line string, pos int) bool {
	if pos >= len(line) {
		return true
	}
	r := rune(line[pos])
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
}

func renderStyledSegments(segments []styledSegment) string {
	var builder strings.Builder
	for _, seg := range segments {
		builder.WriteString(seg.style.Render(seg.text))
	}
	return builder.String()
}

func wrapStyledSegments(segments []styledSegment, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{renderStyledSegments(segments)}
	}

	var lines []string
	var current strings.Builder
	currentWidth := 0

	flush := func() {
		lines = append(lines, current.String())
		current.Reset()
		currentWidth = 0
	}

	for _, seg := range segments {
		var chunk strings.Builder
		flushChunk := func() {
			if chunk.Len() > 0 {
				current.WriteString(seg.style.Render(chunk.String()))
				chunk.Reset()
			}
		}

		for _, r := range seg.text {
			rw := lipgloss.Width(string(r))
			if currentWidth > 0 && currentWidth+rw > maxWidth {
				flushChunk()
				flush()
			}
			chunk.WriteRune(r)
			currentWidth += rw
		}
		flushChunk()
	}

	if current.Len() > 0 || len(lines) == 0 {
		flush()
	}
	return lines
}
