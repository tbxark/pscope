package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
	"github.com/tbxark/portscope/internal/config"
	"github.com/tbxark/portscope/internal/filter"
	"github.com/tbxark/portscope/pkg/portscope"
)

func sampleEntries() []portscope.PortEntry {
	return []portscope.PortEntry{
		{Protocol: portscope.ProtocolTCP, LocalAddress: "0.0.0.0", LocalPort: 3000, State: portscope.StateListen,
			PID: 4242, ProcessName: "node", User: "tbxark", WorkingDir: "/Users/tbxark/Repos/tbxark/portscope",
			ExecutablePath: "/usr/local/bin/node", CommandLine: []string{"node", "server.js"}, IsExternal: true},
		{Protocol: portscope.ProtocolTCP, LocalAddress: "127.0.0.1", LocalPort: 5432, State: portscope.StateListen,
			PID: 812, ProcessName: "postgres", User: "postgres", WorkingDir: "/usr/local/var/postgres"},
		{Protocol: portscope.ProtocolUDP, LocalAddress: "::", LocalPort: 5353, State: portscope.StateUnknown,
			PID: 190, ProcessName: "mDNSResponder", User: "root", IsExternal: true, IsSystemProcess: true},
		{Protocol: portscope.ProtocolTCP, LocalAddress: "127.0.0.1", LocalPort: 6379, State: portscope.StateEstablished,
			PID: 1337, ProcessName: "redis-server", User: "tbxark", WorkingDir: "/tmp"},
	}
}

func sampleModel(width, height int) Model {
	m := New(Options{Config: config.Default()})
	m.width = width
	m.height = height
	m.loading = false
	m.lastScanAt = time.Date(2026, 8, 16, 15, 4, 5, 0, time.UTC)
	m.entries = sampleEntries()
	applyFiltersAndSort(&m)
	return m
}

// checkFrame asserts the rendered frame exactly fills the terminal it was given.
func checkFrame(t *testing.T, name, frame string, width, height int) {
	t.Helper()
	lines := strings.Split(frame, "\n")
	if len(lines) != height {
		t.Errorf("%s: got %d lines, want %d", name, len(lines), height)
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w > width {
			t.Errorf("%s: line %d is %d cells wide, want <= %d: %q", name, i, w, width, ansi.Strip(line))
		}
	}
}

func TestViewFillsTerminal(t *testing.T) {
	sizes := [][2]int{{120, 40}, {100, 24}, {80, 20}, {60, 12}, {40, 10}, {30, 8}, {20, 5}, {12, 3}}
	for _, s := range sizes {
		w, h := s[0], s[1]
		m := sampleModel(w, h)
		checkFrame(t, fmt.Sprintf("list %dx%d", w, h), m.View(), w, h)

		d := m
		d.detailMode = true
		checkFrame(t, fmt.Sprintf("detail %dx%d", w, h), d.View(), w, h)

		hp := m
		hp.helpMode = true
		checkFrame(t, fmt.Sprintf("help %dx%d", w, h), hp.View(), w, h)

		k := m
		k.confirmKill = true
		checkFrame(t, fmt.Sprintf("confirm %dx%d", w, h), k.View(), w, h)
	}
}

// The list is one box, so every row must be exactly as wide as the terminal or
// the border will not line up.
func TestPanelIsRectangular(t *testing.T) {
	for _, size := range [][2]int{{120, 40}, {100, 24}, {80, 20}, {60, 12}, {40, 10}} {
		w, h := size[0], size[1]
		for _, tc := range []struct {
			name string
			mut  func(*Model)
		}{
			{"plain", func(*Model) {}},
			{"filtering", func(m *Model) { m.procMode = true; m.procInput.Focus(); m.procInput.SetValue("node") }},
			{"searching", func(m *Model) { m.searchMode = true; m.input.Focus(); m.input.SetValue("tcp") }},
			{"scanning", func(m *Model) { m.loading = true }},
			{"notice", func(m *Model) { m.statusMsg = "Copied: 3000"; m.statusMsgAt = time.Now() }},
			{"empty", func(m *Model) { m.entries = nil; applyFiltersAndSort(m) }},
		} {
			m := sampleModel(w, h)
			tc.mut(&m)
			for i, line := range strings.Split(m.View(), "\n") {
				if got := ansi.StringWidth(line); got != w {
					t.Errorf("%s %dx%d: row %d is %d cells wide, want %d: %q",
						tc.name, w, h, i, got, w, ansi.Strip(line))
				}
			}
		}
	}
}

// The border tabs must never overflow the frame, however many are active.
func TestFrameTabsDegradeGracefully(t *testing.T) {
	for width := 10; width <= 160; width++ {
		m := sampleModel(width, 20)
		m.query = "some-long-search-query"
		m.procFilter = "some-long-process-name"
		m.protocol = filter.ProtoTCP
		m.exposure = filter.ExposureExternal
		m.onlyCommon = true
		for _, line := range []string{m.renderTopFrame(), m.renderBottomFrame()} {
			if got := ansi.StringWidth(line); got != width {
				t.Errorf("width=%d: frame is %d cells wide: %q", width, got, ansi.Strip(line))
			}
		}
	}
}

func TestProcessFilterNarrowsByProcessName(t *testing.T) {
	m := sampleModel(120, 30)
	before := len(m.filtered)

	m.procFilter = "postgres"
	applyFiltersAndSort(&m)
	if len(m.filtered) == before || len(m.filtered) == 0 {
		t.Fatalf("filter had no effect: %d entries before, %d after", before, len(m.filtered))
	}
	for _, e := range m.filtered {
		if !strings.Contains(strings.ToLower(e.ProcessName), "postgres") {
			t.Errorf("entry %q leaked through the process filter", e.ProcessName)
		}
	}

	// Matching is case-insensitive and partial.
	m.procFilter = "DNSResp"
	applyFiltersAndSort(&m)
	if len(m.filtered) != 1 || m.filtered[0].ProcessName != "mDNSResponder" {
		t.Errorf("case-insensitive substring match failed, got %d entries", len(m.filtered))
	}
}

func TestProcessFilterKeys(t *testing.T) {
	m := sampleModel(120, 30)

	// "f" opens the inline editor, typing narrows the list live.
	next, _ := updateKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m = next.(Model)
	if !m.procMode {
		t.Fatal("f should open the process filter editor")
	}
	for _, r := range "postgres" {
		next, _ = updateKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	if m.procFilter != "postgres" || len(m.filtered) != 1 {
		t.Fatalf("live filtering failed: filter=%q, %d entries", m.procFilter, len(m.filtered))
	}

	// Enter keeps it.
	next, _ = updateKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.procMode || m.procFilter != "postgres" {
		t.Fatalf("enter should commit the filter, got mode=%v filter=%q", m.procMode, m.procFilter)
	}

	// esc from the list clears it again.
	next, _ = updateKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.procFilter != "" || len(m.filtered) < 3 {
		t.Fatalf("esc should clear the filter, got %q with %d entries", m.procFilter, len(m.filtered))
	}

	// esc while editing abandons the filter instead of committing it.
	next, _ = updateKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m = next.(Model)
	next, _ = updateKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = next.(Model)
	next, _ = updateKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.procMode || m.procFilter != "" {
		t.Fatalf("esc while editing should abandon, got mode=%v filter=%q", m.procMode, m.procFilter)
	}
}

// Modal bodies are laid out against a fixed inner width, so any mismatch with
// the box lipgloss actually draws shows up as wrapped lines.
func TestModalsAreRectangular(t *testing.T) {
	for _, size := range [][2]int{{120, 40}, {100, 24}, {80, 20}, {60, 16}} {
		w, h := size[0], size[1]
		m := sampleModel(w, h)
		want := m.modalWidth()
		for name, modal := range map[string]string{
			"detail":  m.renderDetail(),
			"help":    m.renderHelp(),
			"confirm": m.renderConfirm(),
		} {
			for i, line := range strings.Split(modal, "\n") {
				if got := ansi.StringWidth(line); got != want {
					t.Errorf("%s %dx%d: line %d is %d cells wide, want %d: %q",
						name, w, h, i, got, want, ansi.Strip(line))
				}
			}
		}
	}
}

func TestViewHandlesEmptyAndLoading(t *testing.T) {
	m := sampleModel(100, 24)
	m.entries = nil
	applyFiltersAndSort(&m)
	checkFrame(t, "empty", m.View(), 100, 24)

	m.loading = true
	checkFrame(t, "loading", m.View(), 100, 24)
}

func TestLayoutColumnsFillsWidth(t *testing.T) {
	for _, total := range []int{200, 120, 76, 40, 20, 10, 4} {
		cols, widths := layoutColumns(activeColumns(config.Default().Columns), total)
		if len(cols) == 0 {
			continue
		}
		sum := len(cols) - 1
		for _, w := range widths {
			if w < 1 {
				t.Fatalf("total=%d: got non-positive column width %d", total, w)
			}
			sum += w
		}
		if sum != total {
			t.Errorf("total=%d: columns span %d cells, want %d", total, sum, total)
		}
	}
}

func TestTruncatePathKeepsBothEnds(t *testing.T) {
	const p = "/Users/tbxark/Library/Containers/com.apple.WeChat"
	cases := []struct {
		width int
		want  string
	}{
		{len(p), p},
		{40, "/Users/…/Containers/com.apple.WeChat"},
		{30, "/Users/…/com.apple.WeChat"},
		{20, "…/com.apple.WeChat"},
	}
	for _, c := range cases {
		got := truncatePath(p, c.width)
		if got != c.want {
			t.Errorf("truncatePath(width=%d) = %q, want %q", c.width, got, c.want)
		}
		if w := runewidth.StringWidth(got); w > c.width {
			t.Errorf("truncatePath(width=%d) is %d cells wide", c.width, w)
		}
	}
}

// A path whose final segment is generic ("Data", "MacOS") must not collapse to
// "/Users/…/Data" — that wastes the column and hides the identifying segment.
func TestTruncatePathAvoidsUselessTails(t *testing.T) {
	const p = "/Users/tbxark/Library/Containers/com.apple.CoreDevice.remotepairingd/Data"
	got := truncatePath(p, 26)
	if w := runewidth.StringWidth(got); w != 26 {
		t.Errorf("truncatePath = %q (%d cells), want the full 26 cells", got, w)
	}
	if !strings.Contains(got, "pairingd") {
		t.Errorf("truncatePath = %q, want it to keep the identifying segment", got)
	}
}

func TestTruncatePathNeverExceedsWidth(t *testing.T) {
	paths := []string{
		"/",
		"relative/path/to/thing",
		"nofsslashes",
		"/Applications/GitHub Desktop.app/Contents/Frameworks/GitHub Desktop Helper (Renderer).app/Contents/MacOS/GitHub Desktop Helper",
		"/一/二/三/四/五/六/七/八/九/十",
	}
	for _, p := range paths {
		for width := 1; width <= 60; width++ {
			if w := runewidth.StringWidth(truncatePath(p, width)); w > width {
				t.Fatalf("truncatePath(%q, %d) is %d cells wide", p, width, w)
			}
		}
	}
}

func TestDetailWrapsLongValues(t *testing.T) {
	const long = "/Applications/GitHub Desktop.app/Contents/Frameworks/GitHub Desktop Helper (Renderer).app/Contents/MacOS/GitHub Desktop Helper"
	fields := []detailField{
		{"Port", "3000"},
		{"Executable", long},
		{"Started", ""},
	}
	rows := wrapDetailFields(fields, 12, 45)

	var exec []detailRow
	for _, r := range rows {
		if r.field == 1 {
			exec = append(exec, r)
		}
	}
	if len(exec) < 2 {
		t.Fatalf("expected the long value to wrap, got %d row(s)", len(exec))
	}
	if strings.TrimSpace(exec[0].label) != "executable" {
		t.Errorf("first row should carry the label, got %q", exec[0].label)
	}
	for i, r := range exec[1:] {
		if strings.TrimSpace(r.label) != "" {
			t.Errorf("continuation row %d should have a blank label, got %q", i, r.label)
		}
	}
	// The wrapped chunks must reassemble into the original value.
	var joined strings.Builder
	for _, r := range exec {
		joined.WriteString(strings.TrimRight(r.value, " "))
	}
	if got := joined.String(); got != long {
		t.Errorf("wrapped value lost content:\n got %q\nwant %q", got, long)
	}
	// Empty values still render a placeholder on exactly one row.
	var started []detailRow
	for _, r := range rows {
		if r.field == 2 {
			started = append(started, r)
		}
	}
	if len(started) != 1 || !started[0].empty || strings.TrimSpace(started[0].value) != "—" {
		t.Errorf("empty field should be a single placeholder row, got %+v", started)
	}
}

func TestDetailValueIsCappedAndMarked(t *testing.T) {
	huge := strings.Repeat("abcdefghij", 60)
	rows := wrapDetailFields([]detailField{{"Command", huge}}, 12, 20)
	if len(rows) != maxValueLines {
		t.Fatalf("got %d rows, want the %d-row cap", len(rows), maxValueLines)
	}
	if last := strings.TrimRight(rows[len(rows)-1].value, " "); !strings.HasSuffix(last, "…") {
		t.Errorf("capped value should end with an ellipsis, got %q", last)
	}
}

func TestDetailWindowKeepsSelectedFieldVisible(t *testing.T) {
	fields := make([]detailField, 8)
	for i := range fields {
		fields[i] = detailField{"F", strings.Repeat("x", 90)}
	}
	rows := wrapDetailFields(fields, 12, 30)
	const visible = 5
	for field := 0; field < len(fields); field++ {
		start, end := detailWindow(rows, field, visible)
		if start < 0 || end > len(rows) || end-start > visible {
			t.Fatalf("field %d: bad window [%d,%d) over %d rows", field, start, end, len(rows))
		}
		found := false
		for _, r := range rows[start:end] {
			if r.field == field {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("field %d is not visible in window [%d,%d)", field, start, end)
		}
	}
}

func TestScrollbarThumb(t *testing.T) {
	if bar := scrollbar(4, 0, 4, 10); bar != nil {
		t.Errorf("expected no scrollbar when everything fits, got %v", bar)
	}
	bar := scrollbar(100, 0, 10, 10)
	if bar == nil || !bar[0] || bar[9] {
		t.Errorf("thumb should sit at the top when scrolled to the start: %v", bar)
	}
	bar = scrollbar(100, 90, 10, 10)
	if bar == nil || bar[0] || !bar[9] {
		t.Errorf("thumb should sit at the bottom when scrolled to the end: %v", bar)
	}
}

func TestOverlayPreservesSurroundingCells(t *testing.T) {
	bg := strings.Repeat("abcdefghij\n", 4)
	got := overlay(strings.TrimRight(bg, "\n"), "XX", 3, 1)
	lines := strings.Split(ansi.Strip(got), "\n")
	if lines[0] != "abcdefghij" {
		t.Errorf("row above the overlay changed: %q", lines[0])
	}
	if lines[1] != "abcXXfghij" {
		t.Errorf("overlay row = %q, want %q", lines[1], "abcXXfghij")
	}
}

// TestRenderSample is an eyeball aid: `go test ./internal/app -run Sample -v`.
func TestRenderSample(t *testing.T) {
	m := sampleModel(110, 20)
	t.Log("\n" + m.View())

	d := m
	d.detailMode = true
	d.selectedIndex = 0
	t.Log("\n" + d.View())

	k := m
	k.confirmKill = true
	t.Log("\n" + k.View())

	h := m
	h.helpMode = true
	t.Log("\n" + h.View())
}
