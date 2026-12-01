package browser

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	el "github.com/rkuska/carn/internal/app/elements"
	conv "github.com/rkuska/carn/internal/conversation"
)

const leftBorderPrefixW = 2 // ▎ border (1 cell) + space (1 cell)

// renderStyledToolResult renders a tool result with lipgloss styling:
// colored header badge, dark background content area with left border,
// and per-line diff coloring for structured patches.
func renderStyledToolResult(theme *el.Theme, tr conv.ToolResult, width int) string {
	// Choose badge color based on error status
	borderColor := theme.ColorPrimary
	if tr.IsError {
		borderColor = theme.ColorDiffRemove
	}

	// Build content lines early so we can show line count
	contentLines := buildContentLines(tr)

	var sb strings.Builder
	writeToolResultHeader(theme, &sb, tr, len(contentLines))
	// A header that fits comes back as it is and stays in the builder.
	header := sb.String()
	if fitted := el.FitStyledText(header, width); fitted != header {
		sb.Reset()
		sb.WriteString(fitted)
	}
	sb.WriteString("\n")

	// Content area
	if len(contentLines) > 0 {
		renderContentArea(theme, &sb, contentLines, tr.StructuredPatch != nil, width, borderColor)
	}

	sb.WriteString("\n")
	return sb.String()
}

// writeToolResultHeader writes the badge, the summary and the line count of a
// tool result as one line; the caller fits it to the pane.
func writeToolResultHeader(theme *el.Theme, sb *strings.Builder, tr conv.ToolResult, lineCount int) {
	name := "Result"
	if tr.ToolName != "" {
		name = tr.ToolName
	}
	if tr.IsError {
		sb.WriteString(theme.StyleToolResultErrorBadge.Render(name))
	} else {
		sb.WriteString(theme.StyleToolResultBadge.Render(name))
	}

	summary := tr.ToolSummary
	if summary == "" && tr.ToolName == "" {
		summary = contentFallbackSummary(tr.Content)
	}
	if summary != "" {
		sb.WriteString(" ")
		sb.WriteString(theme.StyleSubtitle.Render(el.ExpandTabs(summary)))
	}
	if lineCount > 0 {
		sb.WriteString(theme.StyleSubtitle.Render(fmt.Sprintf(" %d lines", lineCount)))
	}
}

// contentFallbackSummary returns the first non-empty trimmed line of content,
// truncated to 80 chars. Used when toolSummary is empty and tool is unresolved.
func contentFallbackSummary(content string) string {
	for line := range strings.SplitSeq(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			return conv.Truncate(trimmed, 80)
		}
	}
	return ""
}

func buildContentLines(tr conv.ToolResult) []string {
	if len(tr.StructuredPatch) > 0 {
		var lines []string
		for _, hunk := range tr.StructuredPatch {
			lines = append(lines, fmt.Sprintf("@@ -%d,%d +%d,%d @@",
				hunk.OldStart, hunk.OldLines,
				hunk.NewStart, hunk.NewLines))
			lines = append(lines, hunk.Lines...)
		}
		return lines
	}

	if tr.Content != "" {
		return strings.Split(tr.Content, "\n")
	}

	return nil
}

func renderContentArea(
	theme *el.Theme,
	sb *strings.Builder,
	lines []string,
	isDiff bool,
	width int,
	borderClr color.Color,
) {
	border := lipgloss.NewStyle().
		Foreground(borderClr).
		Render("▎")

	contentWidth := max(width-leftBorderPrefixW, 1)

	for _, line := range lines {
		style := theme.StyleDiffBg
		if isDiff {
			switch {
			case strings.HasPrefix(line, "+"):
				style = theme.StyleDiffAdd
			case strings.HasPrefix(line, "-"):
				style = theme.StyleDiffRemoveLine
			case strings.HasPrefix(line, "@@"):
				style = theme.StyleDiffHunkLine
			}
		}

		wrapped := ansi.Hardwrap(el.ExpandTabs(line), contentWidth, false)
		for subLine := range strings.SplitSeq(wrapped, "\n") {
			sb.WriteString(border)
			sb.WriteString(" ")
			padded := fitToWidth(subLine, contentWidth)
			sb.WriteString(style.Render(padded))
			sb.WriteString("\n")
		}
	}
}
