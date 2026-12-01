package elements

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// paneTabStop is the column step of a tab, the one CommonMark uses for block
// structure, so expanding the tabs of a markdown source keeps its meaning.
const paneTabStop = 4

// ExpandTabs replaces every tab of s with spaces up to the next tab stop,
// counted in cells from the start of its line. A tab has no width of its own:
// text is measured as if the tab were not there and drawn with the tab
// expanded, so Pane Fit removes tabs before anything measures the text.
func ExpandTabs(s string) string {
	if strings.IndexByte(s, '\t') < 0 {
		return s
	}

	var sb strings.Builder
	sb.Grow(len(s) + paneTabStop*strings.Count(s, "\t"))
	column := 0
	for {
		next := strings.IndexAny(s, "\t\n")
		if next < 0 {
			sb.WriteString(s)
			return sb.String()
		}
		sb.WriteString(s[:next])
		if s[next] == '\n' {
			sb.WriteByte('\n')
			column = 0
		} else {
			column += ansi.StringWidth(s[:next])
			fill := paneTabStop - column%paneTabStop
			sb.WriteString(strings.Repeat(" ", fill))
			column += fill
		}
		s = s[next+1:]
	}
}

// FitLine applies Pane Fit to one line of plain text and returns its rows
// joined by newlines: tabs are expanded, the line breaks at spaces and only a
// word longer than width is cut.
func FitLine(line string, width int) string {
	line = ExpandTabs(line)
	// A cell is at least one byte, so a line of at most width bytes fits.
	if width < 1 || len(line) <= width {
		return line
	}
	return ansi.Wrap(line, width, "")
}

// FitText applies FitLine to every line of text.
func FitText(text string, width int) string {
	if strings.IndexByte(text, '\n') < 0 {
		return FitLine(text, width)
	}

	var sb strings.Builder
	sb.Grow(len(text))
	first := true
	for line := range strings.SplitSeq(text, "\n") {
		if !first {
			sb.WriteByte('\n')
		}
		first = false
		sb.WriteString(FitLine(line, width))
	}
	return sb.String()
}

// FitStyledText applies Pane Fit to text that is already rendered with ANSI
// styles, such as markdown. Only lines wider than width change: each new row
// reopens the styles that were active at the break, and keeps the indentation
// of its line so the rows stay inside the block they belong to. Text that
// fits is returned as it is, without copying.
func FitStyledText(text string, width int) string {
	if width < 1 {
		return text
	}

	var sb strings.Builder
	written := 0
	for start := 0; start <= len(text); {
		end := len(text)
		if next := strings.IndexByte(text[start:], '\n'); next >= 0 {
			end = start + next
		}
		// A cell is at least one byte, so most lines are settled by their length.
		if line := text[start:end]; len(line) > width && ansi.StringWidth(line) > width {
			sb.WriteString(text[written:start])
			sb.WriteString(fitStyledLine(line, width))
			written = end
		}
		start = end + 1
	}
	if written == 0 {
		return text
	}
	sb.WriteString(text[written:])
	return sb.String()
}

// fitStyledLine wraps a styled line that is wider than width. Indentation
// wider than half the pane is not repeated; it would leave too little room.
func fitStyledLine(line string, width int) string {
	plain := ansi.Strip(line)
	indent := len(plain) - len(strings.TrimLeft(plain, " "))
	if indent == 0 || indent > width/2 {
		return lipgloss.Wrap(line, width, "")
	}

	body := ansi.Cut(line, indent, ansi.StringWidth(line))
	pad := strings.Repeat(" ", indent)
	return pad + strings.ReplaceAll(lipgloss.Wrap(body, width-indent, ""), "\n", "\n"+pad)
}
