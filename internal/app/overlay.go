package app

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const ansiReset = "\x1b[0m"

// overlay composites fg on top of bg starting at cell coordinates (x, y).
// Both strings may contain ANSI styling; background cells covered by fg are
// discarded while the surrounding cells keep their original styling.
func overlay(bg, fg string, x, y int) string {
	if fg == "" {
		return bg
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	bgLines := strings.Split(bg, "\n")
	fgLines := strings.Split(fg, "\n")
	for i, fgLine := range fgLines {
		row := y + i
		for len(bgLines) <= row {
			bgLines = append(bgLines, "")
		}
		bgLines[row] = spliceLine(bgLines[row], fgLine, x)
	}
	return strings.Join(bgLines, "\n")
}

// spliceLine replaces the cells [x, x+width(fg)) of bg with fg.
func spliceLine(bg, fg string, x int) string {
	var b strings.Builder
	if x > 0 {
		left := ansi.Truncate(bg, x, "")
		b.WriteString(left)
		if w := ansi.StringWidth(left); w < x {
			b.WriteString(ansiReset)
			b.WriteString(strings.Repeat(" ", x-w))
		} else if left != "" {
			b.WriteString(ansiReset)
		}
	}
	b.WriteString(fg)
	if right := ansi.TruncateLeft(bg, x+ansi.StringWidth(fg), ""); right != "" {
		b.WriteString(ansiReset)
		b.WriteString(right)
	}
	return b.String()
}

// ansiStrip removes every escape sequence from s.
func ansiStrip(s string) string { return ansi.Strip(s) }

// wrapCells breaks s into lines of at most limit cells. It deliberately hard
// wraps rather than word wraps: word wrapping consumes the whitespace it breaks
// on, and these values are paths and command lines where a silently dropped
// space changes what the user reads.
func wrapCells(s string, limit int) []string {
	if limit <= 0 {
		return []string{s}
	}
	return strings.Split(ansi.Hardwrap(s, limit, true), "\n")
}

// truncateStyled cuts s to width cells without breaking its ANSI sequences.
func truncateStyled(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= width {
		return s
	}
	return ansi.Truncate(s, width, "…")
}

// canvas pads s into a solid width x height block so an overlay can be placed
// anywhere inside it without leaving ragged edges.
func canvas(s string, width, height int) string {
	lines := strings.Split(s, "\n")
	for len(lines) < height {
		lines = append(lines, "")
	}
	if height > 0 && len(lines) > height {
		lines = lines[:height]
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w < width {
			lines[i] = line + ansiReset + strings.Repeat(" ", width-w)
		}
	}
	return strings.Join(lines, "\n")
}

// dim flattens every style in s and repaints it with style, used to push the
// background behind a modal.
func dim(s string, style lipgloss.Style) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines[i] = style.Render(line)
	}
	return strings.Join(lines, "\n")
}

// clampBlock crops a block of text to at most width x height cells.
func clampBlock(s string, width, height int) string {
	lines := strings.Split(s, "\n")
	if height > 0 && len(lines) > height {
		lines = lines[:height]
	}
	for i, line := range lines {
		lines[i] = truncateStyled(line, width)
	}
	return strings.Join(lines, "\n")
}

// withModal dims the background and drops the modal in the middle of it.
func (m Model) withModal(background, modal string) string {
	if modal == "" {
		return background
	}
	modal = clampBlock(modal, m.width, m.height)
	bg := canvas(dim(background, m.theme.Dimmed), m.width, m.height)
	x, y, _, _ := m.modalRect(modal)
	return clampBlock(overlay(bg, modal, x, y), m.width, m.height)
}

// modalRect reports where withModal places an already-clamped modal, so mouse
// hit testing can tell the modal apart from the dimmed background around it.
func (m Model) modalRect(modal string) (x, y, w, h int) {
	w, h = lipgloss.Width(modal), lipgloss.Height(modal)
	return (m.width - w) / 2, (m.height - h) / 2, w, h
}
