package app

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// The list is drawn as a single btop-style panel: one box whose top and bottom
// borders carry the labels, so no screen row is spent on a separate header or
// footer bar. Labels hang off the border as little tabs — "┐label┌" on top,
// "┘label└" underneath — with their shortcut key highlighted.
const (
	tabOpenTop     = "┐"
	tabCloseTop    = "┌"
	tabOpenBottom  = "┘"
	tabCloseBottom = "└"
)

// tab is a label embedded in a panel border. width is tracked separately
// because styled carries ANSI sequences.
type tab struct {
	styled string
	width  int
}

func (t tab) empty() bool { return t.width == 0 }

// tabOf builds "hot rest", e.g. "f" + "filter", with the shortcut highlighted.
func (m Model) tabOf(hot, rest string) tab {
	t := tab{}
	if hot != "" {
		t.styled += m.theme.FrameHot.Render(hot)
		t.width += runewidth.StringWidth(hot)
	}
	if rest != "" {
		if hot != "" {
			t.styled += " "
			t.width++
		}
		t.styled += m.theme.FrameTab.Render(rest)
		t.width += runewidth.StringWidth(rest)
	}
	return t
}

// tabValue builds a label followed by an emphasised current value, e.g.
// "s" + "sort" + "port ↑".
func (m Model) tabValue(hot, label, value string) tab {
	t := m.tabOf(hot, label)
	if value == "" {
		return t
	}
	if t.width > 0 {
		t.styled += " "
		t.width++
	}
	t.styled += m.theme.FrameOn.Render(value)
	t.width += runewidth.StringWidth(value)
	return t
}

// rawTab embeds already-styled content (such as a live text input), measuring
// its printable width rather than trusting the caller to.
func rawTab(styled string) tab {
	return tab{styled: styled, width: lipgloss.Width(styled)}
}

// frameLine draws one horizontal border with left- and right-aligned tabs.
// Tabs that do not fit are dropped: the left group loses its trailing entries
// and the right group its leading ones, so the panel name and the position
// counter are the last things to go.
func (m Model) frameLine(top bool, left, right []tab) string {
	b := m.theme.Border
	lc, rc, dash := b.TopLeft, b.TopRight, b.Top
	open, close := tabOpenTop, tabCloseTop
	if !top {
		lc, rc, dash = b.BottomLeft, b.BottomRight, b.Bottom
		open, close = tabOpenBottom, tabCloseBottom
	}

	left = dropEmpty(left)
	right = dropEmpty(right)

	// Each tab costs its own width plus the two connector runes, and every tab
	// is preceded by at least one dash.
	cost := func(tabs []tab) int {
		n := 0
		for _, t := range tabs {
			n += t.width + 3
		}
		return n
	}
	budget := m.width - 2 - 1 // corners plus the trailing dash before the right corner
	for cost(left)+cost(right) > budget {
		switch {
		case len(right) > 0 && cost(right) >= cost(left):
			right = right[1:]
		case len(left) > 0:
			left = left[:len(left)-1]
		default:
			return m.theme.Frame.Render(lc + strings.Repeat(dash, maxInt(m.width-2, 0)) + rc)
		}
	}

	render := func(tabs []tab) string {
		s := ""
		for _, t := range tabs {
			s += m.theme.Frame.Render(dash+open) + t.styled + m.theme.Frame.Render(close)
		}
		return s
	}
	fill := budget - cost(left) - cost(right)
	return m.theme.Frame.Render(lc) +
		render(left) +
		m.theme.Frame.Render(strings.Repeat(dash, maxInt(fill, 0))) +
		render(right) +
		m.theme.Frame.Render(dash+rc)
}

func dropEmpty(tabs []tab) []tab {
	out := tabs[:0:0]
	for _, t := range tabs {
		if !t.empty() {
			out = append(out, t)
		}
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// bodyLine wraps one row of panel content between the side borders. rail is the
// single cell just inside the right border, used for the scrollbar.
func (m Model) bodyLine(content, rail string) string {
	return m.theme.Frame.Render(m.theme.Border.Left) +
		content +
		rail +
		m.theme.Frame.Render(m.theme.Border.Right)
}

// contentWidth is the number of cells available inside the panel, excluding the
// side borders and the scrollbar rail.
func (m Model) contentWidth() int {
	return maxInt(m.width-3, 1)
}
