package browser

import (
	"strings"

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

// wrapSelectionContent applies Pane Fit to the plain Selection Mode text, so
// the viewport shows every line in full instead of cutting it at the pane
// edge. Each segment offset moves to the start of the wrapped line its segment
// begins on, which keeps the offsets ascending.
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
		sb.WriteString(el.FitLine(line, width))
		lineStart = lineEnd + 1
	}
	for _, offset := range offsets[len(moved):] {
		moved = append(moved, el.SegmentOffset{Offset: sb.Len(), MsgIndex: offset.MsgIndex})
	}
	return sb.String(), moved
}
