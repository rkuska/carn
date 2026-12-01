package elements

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpandTabs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "text without tabs is returned as is", in: "plain text", want: "plain text"},
		{name: "leading tab is one tab stop", in: "\tif x {", want: "    if x {"},
		{name: "two leading tabs are two tab stops", in: "\t\treturn", want: "        return"},
		{name: "tab after text fills up to the next stop", in: "ab\tc", want: "ab  c"},
		{name: "tab on a stop advances a whole stop", in: "abcd\te", want: "abcd    e"},
		{name: "list marker and tab reach the first stop", in: "-\tfoo", want: "-   foo"},
		{name: "space and tab reach the first stop", in: " \tfoo", want: "    foo"},
		{name: "stops restart on every line", in: "abc\n\tx\nab\ty", want: "abc\n    x\nab  y"},
		{name: "wide runes count as two cells", in: "日\tx", want: "日  x"},
		{name: "escape sequences take no cells", in: "\x1b[31mab\x1b[0m\tc", want: "\x1b[31mab\x1b[0m  c"},
		{name: "empty text stays empty", in: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, ExpandTabs(tt.in))
		})
	}
}

func TestFitLine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		line  string
		width int
		want  string
	}{
		{name: "short line stays as it is", line: "one two", width: 10, want: "one two"},
		{name: "line at the width is not broken", line: "abcdefghij", width: 10, want: "abcdefghij"},
		{name: "long line breaks at spaces", line: "alpha beta gamma delta", width: 11, want: "alpha beta\ngamma delta"},
		{name: "word longer than the width is cut", line: "abcdefghij", width: 4, want: "abcd\nefgh\nij"},
		{
			name: "indentation of the first row is kept", line: "    indented code line", width: 12,
			want: "    indented\ncode line",
		},
		{name: "wide runes count as two cells", line: "日本語のテキスト", width: 6, want: "日本語\nのテキ\nスト"},
		{name: "multibyte line that fits is not broken", line: "héllo wörld", width: 11, want: "héllo wörld"},
		{
			name: "tab is expanded before measuring", line: "\t\treturn alpha beta", width: 20,
			want: "        return alpha\nbeta",
		},
		{name: "tab is expanded in a line that fits", line: "\tif x {", width: 20, want: "    if x {"},
		{name: "empty line stays empty", line: "", width: 10, want: ""},
		{name: "non-positive width only expands tabs", line: "\talpha beta", width: 0, want: "    alpha beta"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, FitLine(tt.line, tt.width))
		})
	}
}

func TestFitText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		text  string
		width int
		want  string
	}{
		{
			name: "every line is fitted on its own", text: "alpha beta gamma\n\tx\nend", width: 10,
			want: "alpha beta\ngamma\n    x\nend",
		},
		{name: "blank lines and the final newline are kept", text: "a\n\nb\n", width: 4, want: "a\n\nb\n"},
		{name: "single line", text: "alpha beta", width: 5, want: "alpha\nbeta"},
		{name: "empty text stays empty", text: "", width: 5, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, FitText(tt.text, tt.width))
		})
	}
}

func TestFitStyledTextLeavesFittingLinesUntouched(t *testing.T) {
	t.Parallel()

	text := "\x1b[38;5;249m  short line\x1b[0m\n\n  \x1b[1mexactly ten\x1b[0m\n"

	assert.Equal(t, text, FitStyledText(text, 13))
}

func TestFitStyledTextReopensStylesOnEveryRow(t *testing.T) {
	t.Parallel()

	const style = "\x1b[38;5;203;48;5;236m"
	line := style + strings.Repeat("y", 30) + "\x1b[0m"

	rows := strings.Split(FitStyledText(line, 12), "\n")

	require.Len(t, rows, 3)
	for _, row := range rows {
		assert.True(t, strings.HasPrefix(row, style), "row %q must reopen the style", row)
		assert.LessOrEqual(t, lipgloss.Width(row), 12)
	}
	assert.Equal(t, strings.Repeat("y", 30), strings.ReplaceAll(ansi.Strip(strings.Join(rows, "\n")), "\n", ""))
}

func TestFitStyledTextKeepsIndentationOnContinuationRows(t *testing.T) {
	t.Parallel()

	token := strings.Repeat("seg/", 12) + "END"
	text := "  \x1b[38;5;249mintro\x1b[0m\n\x1b[0m  \x1b[38;5;114;4m" + token + "\x1b[0m\n  \x1b[38;5;249moutro\x1b[0m"

	rows := strings.Split(ansi.Strip(FitStyledText(text, 20)), "\n")

	require.Greater(t, len(rows), 3)
	assert.Equal(t, "  intro", rows[0])
	assert.Equal(t, "  outro", rows[len(rows)-1])
	var joined strings.Builder
	for _, row := range rows[1 : len(rows)-1] {
		assert.True(t, strings.HasPrefix(row, "  "), "row %q must keep the margin", row)
		assert.LessOrEqual(t, lipgloss.Width(row), 20, "row %q", row)
		joined.WriteString(strings.TrimPrefix(row, "  "))
	}
	assert.Equal(t, token, joined.String())
}

func TestFitStyledTextBreaksAtSpacesFirst(t *testing.T) {
	t.Parallel()

	line := "  \x1b[3malpha beta gamma delta\x1b[0m"

	rows := strings.Split(ansi.Strip(FitStyledText(line, 14)), "\n")

	assert.Equal(t, []string{"  alpha beta", "  gamma delta"}, rows)
}

func TestFitStyledTextIgnoresIndentationWiderThanHalfThePane(t *testing.T) {
	t.Parallel()

	line := strings.Repeat(" ", 9) + strings.Repeat("x", 20)

	for row := range strings.SplitSeq(FitStyledText(line, 12), "\n") {
		assert.LessOrEqual(t, lipgloss.Width(row), 12, "row %q", row)
	}
	assert.Contains(t, strings.ReplaceAll(FitStyledText(line, 12), "\n", ""), strings.Repeat("x", 20))
}

func TestFitStyledTextNonPositiveWidthLeavesTextAlone(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "alpha beta", FitStyledText("alpha beta", 0))
}
