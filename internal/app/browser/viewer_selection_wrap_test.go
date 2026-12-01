package browser

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	el "github.com/rkuska/carn/internal/app/elements"
	conv "github.com/rkuska/carn/internal/conversation"
)

const (
	selectionWrapLongLine  = "alpha bravo charlie delta echo foxtrot golf hotel india juliet kilo lima mike LASTWORD"
	selectionWrapLongToken = "https://example.com/" + "segment/segment/segment/segment/segment/segment/segment/TOKENEND"
)

func selectionWrapSession() conv.Session {
	return conv.Session{
		Meta: conv.SessionMeta{
			ID:        "selection-wrap",
			Timestamp: time.Now(),
			Project:   conv.Project{DisplayName: "test"},
		},
		Messages: []conv.Message{
			{Role: conv.RoleUser, Text: selectionWrapLongLine},
			{Role: conv.RoleAssistant, Text: selectionWrapLongToken},
			{Role: conv.RoleUser, Text: "short follow up"},
		},
	}
}

func newSelectionWrapViewer(t *testing.T, width, height int) viewerModel {
	t.Helper()

	m := newTestViewer(selectionWrapSession(), width, height)
	m, _ = m.Update(tea.KeyPressMsg{Text: "v"})
	require.True(t, m.selectionMode)
	return m
}

func TestWrapSelectionContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
		width   int
		want    string
	}{
		{name: "short lines stay as they are", content: "one\ntwo\n", width: 10, want: "one\ntwo\n"},
		{name: "line at the width is not broken", content: "abcdefghij\n", width: 10, want: "abcdefghij\n"},
		{
			name:    "long line breaks at spaces",
			content: "alpha beta gamma delta\n",
			width:   11,
			want:    "alpha beta\ngamma delta\n",
		},
		{name: "word longer than the width is cut", content: "abcdefghij\n", width: 4, want: "abcd\nefgh\nij\n"},
		{name: "blank lines are kept", content: "a\n\n\nb\n", width: 4, want: "a\n\n\nb\n"},
		{
			name:    "only the long line of several is wrapped",
			content: "## You\n\nalpha beta gamma\n\nend\n",
			width:   10,
			want:    "## You\n\nalpha beta\ngamma\n\nend\n",
		},
		{
			name:    "indentation of the first row is kept",
			content: "    indented code line\n",
			width:   12,
			want:    "    indented\ncode line\n",
		},
		{
			name:    "wide runes count as two cells",
			content: "日本語のテキスト\n",
			width:   6,
			want:    "日本語\nのテキ\nスト\n",
		},
		{name: "multibyte line that fits is not broken", content: "héllo wörld\n", width: 11, want: "héllo wörld\n"},
		{name: "tab becomes the four spaces the viewport draws", content: "\tif x {\n", width: 20, want: "    if x {\n"},
		{
			name:    "tab indentation counts toward the width",
			content: "\t\treturn alpha beta\n",
			width:   20,
			want:    "        return alpha\nbeta\n",
		},
		{name: "empty content stays empty", content: "", width: 10, want: ""},
		{name: "non-positive width leaves content alone", content: "alpha beta\n", width: 0, want: "alpha beta\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, _ := wrapSelectionContent(tt.content, nil, tt.width)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestWrapSelectionContentMovesOffsetsToWrappedLines(t *testing.T) {
	t.Parallel()

	const (
		first  = "## You\n\nalpha beta gamma delta epsilon\n\n"
		second = "## Assistant\n\nabcdefghijklmnopqrstuvwxyz\n\n"
		third  = "## You\n\nbye\n"
	)
	content := first + second + third
	offsets := []el.SegmentOffset{
		{Offset: 0, MsgIndex: 0},
		{Offset: len(first), MsgIndex: 1},
		{Offset: len(first) + len(second), MsgIndex: 2},
	}

	wrapped, moved := wrapSelectionContent(content, offsets, 12)

	require.Len(t, moved, len(offsets))
	assert.True(t, strings.HasPrefix(wrapped[moved[0].Offset:], "## You\n\nalpha beta"))
	assert.True(t, strings.HasPrefix(wrapped[moved[1].Offset:], "## Assistant\n\nabcdefghijkl\n"))
	assert.True(t, strings.HasPrefix(wrapped[moved[2].Offset:], "## You\n\nbye"))
	for i, offset := range moved {
		assert.Equal(t, offsets[i].MsgIndex, offset.MsgIndex)
	}

	lines := strings.Split(wrapped, "\n")
	anchors := el.NewContextLineMap(wrapped, moved)
	for msgIndex, header := range []string{"## You", "## Assistant", "## You"} {
		line, ok := anchors.LineOf(msgIndex)
		require.True(t, ok)
		assert.Equal(t, header, lines[line], "message %d", msgIndex)
	}
}

func TestWrapSelectionContentKeepsCallerOffsets(t *testing.T) {
	t.Parallel()

	content := "alpha beta gamma delta\n\nnext\n"
	offsets := []el.SegmentOffset{{Offset: 0, MsgIndex: 0}, {Offset: 24, MsgIndex: 1}}

	_, moved := wrapSelectionContent(content, offsets, 6)

	assert.Equal(t, []el.SegmentOffset{{Offset: 0, MsgIndex: 0}, {Offset: 24, MsgIndex: 1}}, offsets)
	assert.Equal(t, 1, moved[1].MsgIndex)
}

func TestWrapSelectionContentOffsetInsideWrappedLineMovesToItsFirstRow(t *testing.T) {
	t.Parallel()

	content := "alpha beta gamma delta\nnext\n"
	offsets := []el.SegmentOffset{{Offset: strings.Index(content, "delta"), MsgIndex: 3}}

	wrapped, moved := wrapSelectionContent(content, offsets, 11)

	require.Equal(t, "alpha beta\ngamma delta\nnext\n", wrapped)
	assert.Equal(t, []el.SegmentOffset{{Offset: 0, MsgIndex: 3}}, moved)
}

func TestViewerSelectionModeShowsLongLinesInFull(t *testing.T) {
	t.Parallel()

	m := newSelectionWrapViewer(t, 40, 60)

	plain := ansi.Strip(m.paneView(m.theme.ColorPrimary))

	assert.Contains(t, plain, "LASTWORD", "the end of a long line must be visible")
	assert.Contains(
		t,
		strings.ReplaceAll(plain, "\n", ""),
		selectionWrapLongToken,
		"the rows of a long unbreakable token must show all of it",
	)
	assert.Contains(t, plain, "short follow up")
}

func TestViewerSelectionModeLinesFitThePane(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		width int
	}{
		{name: "narrow", width: 24},
		{name: "medium", width: 40},
		{name: "wide enough for everything", width: 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := newSelectionWrapViewer(t, tt.width, 60)

			for line := range strings.SplitSeq(m.baseContent, "\n") {
				assert.LessOrEqual(t, lipgloss.Width(line), tt.width, "line %q", line)
			}
			assert.Equal(t, 0, m.viewport.XOffset())
		})
	}
}

func TestViewerSelectionModeWrapKeepsEveryWord(t *testing.T) {
	t.Parallel()

	m := newSelectionWrapViewer(t, 40, 60)

	assert.Subset(t, strings.Fields(m.baseContent), strings.Fields(selectionWrapLongLine))
	assert.Equal(
		t,
		selectionWrapLongToken,
		strings.Join(strings.Fields(strings.SplitN(
			strings.SplitN(m.baseContent, "## Assistant\n\n", 2)[1], "\n\n", 2,
		)[0]), ""),
		"the rows of a cut token must join back into the token",
	)
}

func TestViewerSelectionModeWrapLeavesRawContentUnwrapped(t *testing.T) {
	t.Parallel()

	m := newSelectionWrapViewer(t, 40, 60)

	assert.Contains(t, m.rawContent, selectionWrapLongLine)
	assert.Contains(t, m.rawContent, selectionWrapLongToken)
}

func TestViewerSelectionModeRewrapsOnResize(t *testing.T) {
	t.Parallel()

	m := newSelectionWrapViewer(t, 200, 60)
	require.Contains(t, m.baseContent, selectionWrapLongLine, "a wide pane needs no wrapping")

	m = m.SetSize(30, 60)

	assert.NotContains(t, m.baseContent, selectionWrapLongLine)
	for line := range strings.SplitSeq(m.baseContent, "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 30, "line %q", line)
	}
	assert.Contains(t, ansi.Strip(m.paneView(m.theme.ColorPrimary)), "LASTWORD")
}

func TestViewerSelectionModeContextLinesFollowWrappedLines(t *testing.T) {
	t.Parallel()

	m := newSelectionWrapViewer(t, 24, 60)
	lines := viewerLines(m)

	headers := []string{"## You", "## Assistant", "## You"}
	for msgIndex, header := range headers {
		line, ok := m.contextLines.LineOf(msgIndex)
		require.True(t, ok, "message %d", msgIndex)
		assert.Equal(t, header, lines[line], "message %d", msgIndex)
		assert.Equal(t, msgIndex, m.messageAtLine(line))
	}

	second, ok := m.contextLines.LineOf(1)
	require.True(t, ok)
	assert.Equal(t, 0, m.messageAtLine(second-1), "wrapped rows of the first message still belong to it")
}

func TestViewerSelectionModeSearchJumpsPastWrappedLines(t *testing.T) {
	t.Parallel()

	m := newSelectionWrapViewer(t, 24, 6)
	require.NotContains(t, ansi.Strip(m.paneView(m.theme.ColorPrimary)), "follow")
	m.searchQuery = "follow"

	m = m.performSearch()

	require.Len(t, m.matches, 1)
	assert.Equal(t, "short follow up", viewerLines(m)[m.matches[0].line])
	assert.Contains(t, ansi.Strip(m.paneView(m.theme.ColorPrimary)), "short follow up")
}

func TestViewerSelectionModeResetsHorizontalScroll(t *testing.T) {
	t.Parallel()

	session := selectionWrapSession()
	session.Messages[1].Text = "```\n" + selectionWrapLongToken + selectionWrapLongToken + "\n```"
	m := newTestViewer(session, 40, 60)
	m.viewport.ScrollRight(20)
	require.Positive(t, m.viewport.XOffset(), "an unwrapped code line scrolls sideways in the framed view")

	m, _ = m.Update(tea.KeyPressMsg{Text: "v"})

	assert.Equal(t, 0, m.viewport.XOffset())
	plain := ansi.Strip(m.paneView(m.theme.ColorPrimary))
	assert.Contains(t, plain, "## You", "the start of every wrapped line must be visible")
	assert.Contains(t, plain, "alpha bravo")
}

func TestViewerSelectionModeTabIndentedLinesFitThePane(t *testing.T) {
	t.Parallel()

	session := selectionWrapSession()
	session.Messages[0].Text = "\tif ready {\n\t\treturn " + strings.Repeat("word ", 12) + "TABEND\n\t}"
	m := newTestViewer(session, 40, 9)
	m, _ = m.Update(tea.KeyPressMsg{Text: "v"})

	rows := strings.Split(ansi.Strip(m.paneView(m.theme.ColorPrimary)), "\n")

	assert.Len(t, rows, m.bodyHeight(), "a tab-indented line must not push rows out of the pane")
	for _, row := range rows {
		assert.LessOrEqual(t, lipgloss.Width(row), 40, "row %q", row)
	}
	assert.Contains(t, rows, "    if ready {")
	assert.Contains(t, strings.Join(rows, "\n"), "TABEND")
}
