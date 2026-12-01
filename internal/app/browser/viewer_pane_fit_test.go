package browser

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	el "github.com/rkuska/carn/internal/app/elements"
	"github.com/rkuska/carn/internal/app/testutil"
	conv "github.com/rkuska/carn/internal/conversation"
)

const (
	paneFitToken  = "https://example.com/" + "segment/segment/segment/segment/segment/segment/segment/segment/TOKEN_END"
	paneFitGoCode = "func main() {\n\tif ready {\n" +
		"\t\treturn compute(alpha, beta, gamma, delta, epsilon, zeta, eta, CODE_END)\n\t}\n}"
)

func paneFitProse(end string) string {
	return strings.Repeat("several plain words in a row ", 8) + end
}

// paneFitSession is the context fixture with content that does not fit a pane
// in every segment kind: long prose, tokens without a break, tab-indented code,
// long tool calls (with and without a Growth Tag) and tabbed tool results.
func paneFitSession() conv.Session {
	session := contextFixtureSession()
	msgs := session.Messages
	msgs[0].Text = "m00 " + paneFitProse("USER_END") + " " + paneFitToken
	msgs[1].Thinking = "m01 short thought\n\tindented thought\n" + paneFitProse("THINK_END") + "\n" + paneFitToken
	msgs[1].Text = "m01 see " + paneFitToken + "\n\n```go\n" + paneFitGoCode + "\n```\n\n" +
		"- item " + paneFitToken + "\n\n> quote " + paneFitProse("QUOTE_END") + "\n\n" +
		"| col | value |\n|---|---|\n| a | " + paneFitToken + " |\n\n-\ttabbed item\n"
	msgs[2].ToolCalls[0].Summary = "internal/parser.go " + paneFitProse("TAGGED_CALL_END")
	msgs[3].ToolResults[0].ToolSummary = paneFitProse("SUMMARY_END")
	msgs[3].ToolResults[0].Content = "m03 file body\n" + paneFitGoCode + "\n" + paneFitToken + "\n1\tcolumn\tRESULT_END"
	msgs[4].ToolCalls[0].Summary = "go test " + paneFitProse("PLAIN_CALL_END") + " " + paneFitToken
	msgs[12].ToolCalls[0].Summary = paneFitToken
	msgs[13].ToolResults[0].StructuredPatch = []conv.DiffHunk{{
		OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 2,
		Lines: []string{"-\told " + paneFitProse("PATCH_OLD"), "+\tnew " + paneFitToken, " \tcontext"},
	}}
	return session
}

func paneFitViewer(width, height int) viewerModel {
	session := paneFitSession()
	return newViewerModel(session, contextFixtureConversation(session), "dark", "2006-01-02 15:04", width, height)
}

// paneFitOverflow describes the first line of the rendered content that breaks
// Pane Fit, or returns "" when every line fits.
func paneFitOverflow(m viewerModel) string {
	if strings.Contains(m.baseContent, "\t") {
		return "content contains a tab"
	}
	for i, line := range strings.Split(m.baseContent, "\n") {
		if w := lipgloss.Width(line); w > m.contentWidth() {
			return fmt.Sprintf("line %d is %d cells, pane content is %d: %q", i, w, m.contentWidth(), ansi.Strip(line))
		}
	}
	rows := strings.Split(m.viewport.View(), "\n")
	if len(rows) != m.viewport.Height() {
		return fmt.Sprintf("viewport drew %d rows for a height of %d", len(rows), m.viewport.Height())
	}
	for i, row := range rows {
		if w := lipgloss.Width(row); w != m.viewport.Width() {
			return fmt.Sprintf("row %d is %d cells, viewport is %d: %q", i, w, m.viewport.Width(), ansi.Strip(row))
		}
	}
	return ""
}

func TestPaneFitHoldsForEveryToggleCombination(t *testing.T) {
	t.Parallel()

	for _, width := range []int{46, 90, 132} {
		t.Run(fmt.Sprintf("width=%d", width), func(t *testing.T) {
			t.Parallel()

			m := paneFitViewer(width, 2000)
			for _, opts := range toggleCombos() {
				for _, selection := range []bool{false, true} {
					m.opts = opts
					m.selectionMode = selection
					m = m.applySelectionMode().renderContent()

					require.Less(t, m.viewport.TotalLineCount(), m.viewport.Height(), "fixture must fit the viewport")
					require.Empty(t, paneFitOverflow(m), "%+v selection=%t", opts, selection)
				}
			}
		})
	}
}

func TestPaneFitKeepsAllContentVisible(t *testing.T) {
	t.Parallel()

	m := paneFitViewer(90, 2000)
	m.opts = allTranscriptOptions()
	m = m.renderContent()

	text := ansi.Strip(m.baseContent)
	for _, marker := range []string{
		"USER_END", "THINK_END", "CODE_END", "QUOTE_END", "TAGGED_CALL_END", "PLAIN_CALL_END",
		"SUMMARY_END", "RESULT_END", "PATCH_OLD", "tabbed item",
	} {
		assert.Contains(t, text, marker)
	}
	assert.GreaterOrEqual(
		t,
		strings.Count(paneFitJoinedRows(text), paneFitToken),
		8,
		"every cut token must join back from its rows",
	)
}

// paneFitJoinedRows glues rendered rows back together: it drops the row
// decorations (margins, thinking and tool result borders, table rules) and the
// line breaks, so a token cut over several rows reads as one again.
func paneFitJoinedRows(text string) string {
	var sb strings.Builder
	for row := range strings.SplitSeq(text, "\n") {
		row = strings.TrimSpace(row)
		row = strings.TrimSpace(strings.TrimPrefix(row, "▎"))
		row = strings.TrimSpace(strings.Trim(row, "|│"))
		sb.WriteString(row)
	}
	return sb.String()
}

func TestRenderThinkingBlockFitsThePane(t *testing.T) {
	t.Parallel()

	text := "short\n\tindented thought\n" + paneFitProse("THINK_END") + "\n" + strings.Repeat("z", 70)

	got := ansi.Strip(renderThinkingBlock(testutil.NewTestTheme(), text, 40))

	rows := strings.Split(strings.TrimRight(got, "\n"), "\n")
	require.Equal(t, "Thinking", rows[0])
	for _, row := range rows[1:] {
		assert.True(t, strings.HasPrefix(row, "▎ "), "row %q must keep the border", row)
		assert.LessOrEqual(t, lipgloss.Width(row), 40, "row %q", row)
	}
	assert.Contains(t, rows, "▎ short")
	assert.Contains(t, rows, "▎     indented thought")
	assert.Contains(t, rows, "▎ "+strings.Repeat("z", 38))
	assert.Contains(t, rows, "▎ "+strings.Repeat("z", 32))
	assert.Contains(t, got, "THINK_END")
	assert.True(t, strings.HasSuffix(got, "\n\n"), "the block still ends with a blank line")
}

func TestRenderThinkingUnavailableBlockFitsThePane(t *testing.T) {
	t.Parallel()

	got := ansi.Strip(renderThinkingUnavailableBlock(testutil.NewTestTheme(), 30))

	rows := strings.Split(strings.TrimRight(got, "\n"), "\n")
	require.Equal(t, "Thinking unavailable", rows[0])
	require.Greater(t, len(rows), 2)
	var words []string
	for _, row := range rows[1:] {
		assert.True(t, strings.HasPrefix(row, "▎ "), "row %q must keep the border", row)
		assert.LessOrEqual(t, lipgloss.Width(row), 30, "row %q", row)
		words = append(words, strings.Fields(strings.TrimPrefix(row, "▎ "))...)
	}
	assert.Equal(t, strings.Fields(hiddenThinkingUnavailableText), words)
}

func TestRenderStyledToolResultFitsTabbedContent(t *testing.T) {
	t.Parallel()

	tr := conv.ToolResult{
		ToolName:    "Read",
		ToolSummary: paneFitProse("SUMMARY_END"),
		Content:     paneFitGoCode + "\n1\tcolumn",
	}

	got := renderStyledToolResult(testutil.NewTestTheme(), tr, 40)

	assert.NotContains(t, got, "\t")
	rows := strings.Split(strings.TrimRight(ansi.Strip(got), "\n"), "\n")
	for _, row := range rows {
		assert.LessOrEqual(t, lipgloss.Width(row), 40, "row %q", row)
	}
	assert.Contains(t, rows, "▎     if ready {"+strings.Repeat(" ", 24))
	assert.Contains(t, rows, "▎ 1   column"+strings.Repeat(" ", 28))
	assert.Contains(t, strings.Join(rows, " "), "SUMMARY_END")
	assert.Contains(t, paneFitJoinedRows(strings.Join(rows, "\n")), "CODE_END", "content rows are cut, not wrapped")
}

func TestRenderToolCallSegmentFitsThePane(t *testing.T) {
	t.Parallel()

	theme := testutil.NewTestTheme()
	call := "[Bash: go test " + paneFitProse("CALL_END") + "]"

	tests := []struct {
		name   string
		ledger el.LedgerItem
	}{
		{name: "plain call"},
		{name: "call with a growth tag", ledger: el.LedgerItem{HasGrowth: true, Growth: 31_700, GrowthLarge: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			seg := transcriptSegment{kind: segmentToolCall, text: call, ledger: tt.ledger}

			got := ansi.Strip(renderToolCallSegment(theme, seg, 40))

			require.True(t, strings.HasSuffix(got, "\n"))
			rows := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
			require.Greater(t, len(rows), 1)
			for _, row := range rows {
				assert.LessOrEqual(t, lipgloss.Width(row), 40, "row %q", row)
			}
			assert.Contains(t, got, "CALL_END]")
			assert.Equal(t, tt.ledger.HasGrowth, strings.Contains(rows[0], "▲ +31.7k"))
		})
	}
}

func TestViewerMarkdownTokenRowsKeepTheMargin(t *testing.T) {
	t.Parallel()

	session := testSession("pane-fit-margin")
	session.Messages[1].Text = "intro\n\n" + paneFitToken + "\n\noutro"
	m := newTestViewer(session, 60, 40)

	var joined strings.Builder
	rows := 0
	for _, line := range viewerLines(m) {
		if !strings.Contains(line, "segment") && !strings.Contains(line, "TOKEN_END") {
			continue
		}
		rows++
		assert.True(t, strings.HasPrefix(line, "  "), "row %q must keep the markdown margin", line)
		assert.LessOrEqual(t, lipgloss.Width(line), m.contentWidth(), "row %q", line)
		joined.WriteString(strings.TrimSpace(line))
	}
	assert.Greater(t, rows, 1)
	assert.Contains(t, joined.String(), strings.TrimPrefix(paneFitToken, "https://example."))
}

func TestViewerMarkdownCodeBlockTabsFollowTabStops(t *testing.T) {
	t.Parallel()

	session := testSession("pane-fit-code")
	session.Messages[1].Text = "```go\nfunc main() {\n\tif ready {\n\t\treturn\n\t}\n}\n```"
	m := newTestViewer(session, 80, 40)

	require.NotContains(t, m.baseContent, "\t")
	lines := viewerLines(m)
	indent := func(code string) int {
		for _, line := range lines {
			if strings.TrimSpace(line) == code {
				return len(line) - len(strings.TrimLeft(line, " "))
			}
		}
		require.FailNowf(t, "missing code line", "%q not rendered", code)
		return 0
	}
	base := indent("func main() {")
	assert.Equal(t, base+4, indent("if ready {"))
	assert.Equal(t, base+8, indent("return"))
	assert.Empty(t, paneFitOverflow(m))
}

func TestViewerDoesNotScrollSideways(t *testing.T) {
	t.Parallel()

	m := newTestViewer(testSession("pane-fit-sideways"), 60, 20)
	m.viewport.SetContent(strings.Repeat("x", 500))

	for _, msg := range []tea.KeyPressMsg{{Text: "l"}, {Code: tea.KeyRight}} {
		m, _ = m.Update(msg)
	}

	assert.Equal(t, 0, m.viewport.XOffset(), "Pane Fit leaves nothing to scroll to")
}
