package browser

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	el "github.com/rkuska/carn/internal/app/elements"
)

func (m viewerModel) renderSelectionContent(key viewerRenderKey) viewerModel {
	content, offsets := renderVisibleConversationOffsets(m.session, m.opts, m.planExpanded)
	wrapped, wrappedOffsets := wrapSelectionContent(content, offsets, m.contentWidth())
	value := viewerRenderValue{
		rawContent:   content,
		baseContent:  wrapped,
		searchLines:  buildSearchIndex(wrapped),
		contextLines: el.NewContextLineMap(wrapped, wrappedOffsets),
	}
	m = m.storeRenderCache(key, value)
	return m.applyRenderedContent(value)
}

// wrapSelectionContent wraps the plain Selection Mode text to width cells, so
// the viewport shows every line in full instead of cutting it at the pane
// edge. Lines break at spaces; a word longer than width is cut; tabs become
// the spaces they are drawn as. Each segment offset moves to the start of the
// wrapped line its segment begins on, which keeps the offsets ascending.
func wrapSelectionContent(content string, offsets []el.SegmentOffset, width int) (string, []el.SegmentOffset) {
	if width < 1 || content == "" {
		return content, offsets
	}

	var sb strings.Builder
	sb.Grow(len(content) + len(content)/width)
	moved := make([]el.SegmentOffset, 0, len(offsets))
	lineStart := 0
	for line := range strings.SplitSeq(content, "\n") {
		if lineStart > 0 {
			sb.WriteByte('\n')
		}
		// An offset on the line's own newline still counts as this line.
		lineEnd := lineStart + len(line)
		for len(moved) < len(offsets) && offsets[len(moved)].Offset <= lineEnd {
			moved = append(moved, el.SegmentOffset{Offset: sb.Len(), MsgIndex: offsets[len(moved)].MsgIndex})
		}
		sb.WriteString(wrapSelectionLine(line, width))
		lineStart = lineEnd + 1
	}
	for _, offset := range offsets[len(moved):] {
		moved = append(moved, el.SegmentOffset{Offset: sb.Len(), MsgIndex: offset.MsgIndex})
	}
	return sb.String(), moved
}

// selectionTabSpaces is what lipgloss draws for a tab when the viewport renders
// its lines. A tab measures zero cells, so wrapping has to see the spaces.
const selectionTabSpaces = "    "

// wrapSelectionLine wraps one line. A cell is at least one byte, so a line of
// at most width bytes always fits and skips the grapheme walk.
func wrapSelectionLine(line string, width int) string {
	line = strings.ReplaceAll(line, "\t", selectionTabSpaces)
	if len(line) <= width {
		return line
	}
	return ansi.Wrap(line, width, "")
}
