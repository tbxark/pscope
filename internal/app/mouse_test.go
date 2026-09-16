package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tbxark/pscope/internal/filter"
)

func click(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

// tabPoint locates the centre of the border tab carrying a shortcut id.
func tabPoint(m Model, top bool, id string) (int, int, bool) {
	var left, right []tab
	y := 0
	if top {
		left, right = m.topFrameTabs()
	} else {
		left, right = m.bottomFrameTabs()
		y = m.height - 1
	}
	for _, h := range m.frameHits(left, right) {
		if h.id == id {
			return h.x + h.w/2, y, true
		}
	}
	return 0, 0, false
}

func TestMouseClickSelectsAndOpensRows(t *testing.T) {
	m := sampleModel(120, 30)
	next, _ := updateMouse(m, click(5, tableBodyTopY+1))
	m = next.(Model)
	if m.selectedIndex != 1 {
		t.Fatalf("click on the second row selected index %d, want 1", m.selectedIndex)
	}

	// A second click on the same row within the double-click window opens the
	// detail popup.
	next, _ = updateMouse(m, click(5, tableBodyTopY+1))
	m = next.(Model)
	if !m.detailMode {
		t.Fatal("double click should open the detail popup")
	}
}

func TestMouseClicksBorderTabs(t *testing.T) {
	m := sampleModel(120, 30)

	x, y, ok := tabPoint(m, true, "/")
	if !ok {
		t.Fatal("search tab has no hit region")
	}
	next, _ := updateMouse(m, click(x, y))
	if got := next.(Model); !got.searchMode {
		t.Error("clicking / should enter search mode")
	}

	// The proto tab only exists while a protocol filter is active; clicking it
	// clears the filter, exactly as pressing "t" does.
	tcp := sampleModel(120, 30)
	tcp.protocol = filter.ProtoTCP
	x, y, ok = tabPoint(tcp, true, "t")
	if !ok {
		t.Fatal("active tcp tab has no hit region")
	}
	next, _ = updateMouse(tcp, click(x, y))
	if got := next.(Model); got.protocol != filter.ProtoAll {
		t.Errorf("clicking the active tcp tab left protocol %v, want all", got.protocol)
	}

	x, y, _ = tabPoint(m, false, "?")
	next, _ = updateMouse(m, click(x, y))
	if got := next.(Model); !got.helpMode {
		t.Error("clicking ? should open help")
	}

	x, y, _ = tabPoint(m, false, "enter")
	next, _ = updateMouse(m, click(x, y))
	if got := next.(Model); !got.detailMode {
		t.Error("clicking info should open the detail popup")
	}

	x, y, _ = tabPoint(m, false, "r")
	next, cmd := updateMouse(m, click(x, y))
	if got := next.(Model); !got.loading || cmd == nil {
		t.Error("clicking refresh should start a scan")
	}

	x, y, _ = tabPoint(m, false, "q")
	if _, cmd := updateMouse(m, click(x, y)); cmd == nil {
		t.Error("clicking quit should return the quit command")
	}
}

func TestMouseClickHeaderSorts(t *testing.T) {
	m := sampleModel(120, 30)
	m.sortField = filter.SortProcess
	m.sortDesc = true

	// The Port column is first, so any x inside its header hits it.
	next, _ := updateMouse(m, click(3, tableHeaderY))
	m = next.(Model)
	if m.sortField != filter.SortPort || m.sortDesc {
		t.Fatalf("clicking the Port header gave field=%v desc=%v, want port ascending", m.sortField, m.sortDesc)
	}

	next, _ = updateMouse(m, click(3, tableHeaderY))
	m = next.(Model)
	if m.sortField != filter.SortPort || !m.sortDesc {
		t.Fatalf("clicking the active header should flip direction, got field=%v desc=%v", m.sortField, m.sortDesc)
	}

	// The column right of PID is Address; verify a non-first column maps too.
	cols, widths := m.tableLayout()
	addr := -1
	for i, c := range cols {
		if c.Sortable && c.SortBy == filter.SortAddress {
			addr = i
			break
		}
	}
	if addr < 0 {
		t.Fatal("Address column not found")
	}
	x := 2
	for i := 0; i < addr; i++ {
		x += widths[i] + 1
	}
	next, _ = updateMouse(m, click(x+1, tableHeaderY))
	m = next.(Model)
	if m.sortField != filter.SortAddress || m.sortDesc {
		t.Fatalf("clicking the Address header gave field=%v desc=%v, want address ascending", m.sortField, m.sortDesc)
	}
}

func TestMouseDetailSelectsFieldAndOutsideCloses(t *testing.T) {
	m := sampleModel(120, 40)
	m.detailMode = true
	entry, ok := currentEntry(m)
	if !ok {
		t.Fatal("sample model has no selection")
	}
	rows, start, end, _, _ := m.detailLayout(entry)
	target := -1
	for i := start; i < end; i++ {
		if rows[i].field == 1 {
			target = i
			break
		}
	}
	if target < 0 {
		t.Fatal("field 1 is not visible in the detail popup")
	}

	modal := clampBlock(m.renderDetail(), m.width, m.height)
	mx, my, _, _ := m.modalRect(modal)
	y := my + 1 + m.modalPad() + 2 + (target - start)
	next, _ := updateMouse(m, click(mx+3, y))
	m = next.(Model)
	if m.detailIndex != 1 {
		t.Fatalf("click on the second field selected index %d, want 1", m.detailIndex)
	}

	next, _ = updateMouse(m, click(0, 0))
	if got := next.(Model); got.detailMode {
		t.Error("click outside the detail popup should close it")
	}
}

func TestMouseHelpAndConfirmDismiss(t *testing.T) {
	m := sampleModel(120, 30)
	m.helpMode = true
	next, _ := updateMouse(m, click(5, 5))
	if got := next.(Model); got.helpMode {
		t.Error("click should dismiss the help popup")
	}

	k := sampleModel(120, 30)
	k.confirmKill = true
	modal := clampBlock(k.renderConfirm(), k.width, k.height)
	mx, my, _, _ := k.modalRect(modal)
	next, _ = updateMouse(k, click(mx+2, my+2))
	if got := next.(Model); !got.confirmKill {
		t.Error("click inside the confirmation should leave it open")
	}
	next, _ = updateMouse(k, click(0, 0))
	if got := next.(Model); got.confirmKill {
		t.Error("click outside the confirmation should cancel the kill")
	}
}

// Tab hit regions must stay inside the frame and never overlap, or clicks would
// land on the wrong action at some widths.
func TestFrameHitsStayInBounds(t *testing.T) {
	for width := 3; width <= 200; width++ {
		m := sampleModel(width, 20)
		m.query = "search"
		m.procFilter = "filter"
		m.protocol = filter.ProtoTCP
		m.exposure = filter.ExposureExternal
		for _, top := range []bool{true, false} {
			var left, right []tab
			if top {
				left, right = m.topFrameTabs()
			} else {
				left, right = m.bottomFrameTabs()
			}
			hits := m.frameHits(left, right)
			for i, h := range hits {
				if h.x < 0 || h.x+h.w > width {
					t.Fatalf("width=%d top=%v: tab %q spans [%d,%d), outside the frame", width, top, h.id, h.x, h.x+h.w)
				}
				if h.w <= 0 {
					t.Fatalf("width=%d top=%v: tab %q has width %d", width, top, h.id, h.w)
				}
				if i > 0 && h.x < hits[i-1].x+hits[i-1].w {
					t.Fatalf("width=%d top=%v: tabs %q and %q overlap", width, top, hits[i-1].id, h.id)
				}
			}
		}
	}
}
