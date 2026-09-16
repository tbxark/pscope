package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
	"github.com/tbxark/pscope/internal/config"
	"github.com/tbxark/pscope/internal/filter"
	"github.com/tbxark/pscope/pkg/pscope"
)

// chromeBase is the number of panel rows the table cannot use: the top border,
// the column header, and the bottom border.
const chromeBase = 3

type columnDef struct {
	Title   string
	Min     int
	Weight  int
	Enabled func(cols config.ColumnsConfig) bool
	Value   func(e pscope.PortEntry) string
	Style   func(t Theme, e pscope.PortEntry) lipgloss.Style
	// Shorten overrides how an oversized value is cut down to the column
	// width. Paths use it to elide their middle instead of their tail.
	Shorten func(s string, width int) string
	// SortBy is the field a click on the column header sorts by. Sortable
	// tells SortPort — which is the zero value — apart from "not sortable".
	SortBy   filter.SortField
	Sortable bool
}

func columnDefs() []columnDef {
	return []columnDef{
		{Title: "Port", Min: 5, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.Port }, Value: func(e pscope.PortEntry) string {
			return fmt.Sprintf("%d", e.LocalPort)
		}, Style: func(t Theme, e pscope.PortEntry) lipgloss.Style { return t.CellPort }, SortBy: filter.SortPort, Sortable: true},
		{Title: "Proto", Min: 5, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.Proto }, Value: func(e pscope.PortEntry) string {
			return strings.ToUpper(string(e.Protocol))
		}, SortBy: filter.SortProto, Sortable: true, Style: func(t Theme, e pscope.PortEntry) lipgloss.Style {
			if e.Protocol == pscope.ProtocolUDP {
				return t.CellUDP
			}
			return t.CellTCP
		}},
		{Title: "State", Min: 5, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.State }, Value: func(e pscope.PortEntry) string {
			return string(e.State)
		}, SortBy: filter.SortState, Sortable: true, Style: func(t Theme, e pscope.PortEntry) lipgloss.Style {
			switch e.State {
			case pscope.StateListen:
				return t.CellListen
			case pscope.StateEstablished:
				return t.CellActive
			default:
				return t.CellIdle
			}
		}},
		{Title: "Process", Min: 8, Weight: 3, Enabled: func(c config.ColumnsConfig) bool { return c.Process }, Value: func(e pscope.PortEntry) string {
			return e.ProcessName
		}, Style: func(t Theme, e pscope.PortEntry) lipgloss.Style { return t.CellProcess }, SortBy: filter.SortProcess, Sortable: true},
		{Title: "PID", Min: 6, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.PID }, Value: func(e pscope.PortEntry) string {
			return fmt.Sprintf("%d", e.PID)
		}, Style: func(t Theme, e pscope.PortEntry) lipgloss.Style { return t.CellMuted }, SortBy: filter.SortPID, Sortable: true},
		{Title: "Address", Min: 9, Weight: 2, Enabled: func(c config.ColumnsConfig) bool { return c.Address }, Value: func(e pscope.PortEntry) string {
			return e.LocalAddress
		}, SortBy: filter.SortAddress, Sortable: true, Style: func(t Theme, e pscope.PortEntry) lipgloss.Style {
			if e.IsExternal {
				return t.CellExposed
			}
			return t.CellMuted
		}},
		{Title: "User", Min: 5, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.User }, Value: func(e pscope.PortEntry) string {
			return e.User
		}, Style: func(t Theme, e pscope.PortEntry) lipgloss.Style { return t.CellMuted }, SortBy: filter.SortUser, Sortable: true},
		{Title: "Directory", Min: 8, Weight: 4, Enabled: func(c config.ColumnsConfig) bool { return c.Directory }, Value: func(e pscope.PortEntry) string {
			return e.WorkingDir
		}, Shorten: truncatePath},
		{Title: "Executable", Min: 8, Weight: 3, Enabled: func(c config.ColumnsConfig) bool { return c.Executable }, Value: func(e pscope.PortEntry) string {
			return e.ExecutablePath
		}, Shorten: truncatePath},
		{Title: "Command", Min: 10, Weight: 4, Enabled: func(c config.ColumnsConfig) bool { return c.Command }, Value: func(e pscope.PortEntry) string {
			return joinCmd(e.CommandLine)
		}},
	}
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	lines := []string{m.renderTopFrame(), m.renderColumnHeader()}
	lines = append(lines, m.renderRows()...)
	if notice := m.renderNotice(); notice != "" {
		lines = append(lines, notice)
	}
	lines = append(lines, m.renderBottomFrame())
	// Clamp so a terminal too small for even the frame still gets a clean draw.
	body := clampBlock(strings.Join(lines, "\n"), m.width, m.height)

	switch {
	case m.confirmKill:
		return m.withModal(body, m.renderConfirm())
	case m.helpMode:
		return m.withModal(body, m.renderHelp())
	case m.detailMode:
		return m.withModal(body, m.renderDetail())
	}
	return body
}

// chromeLines is the number of rows the table cannot use: the two borders, the
// column header, and the notice line when one is showing.
func (m Model) chromeLines() int {
	n := chromeBase
	if m.renderNotice() != "" {
		n++
	}
	return n
}

func (m Model) rowsAvailable() int {
	n := m.height - m.chromeLines()
	if n < 1 {
		n = 1
	}
	return n
}

// viewport returns the half-open range of filtered entries currently on screen.
func (m Model) viewport() (start, end int) {
	rows := m.rowsAvailable()
	if m.selectedIndex >= rows {
		start = m.selectedIndex - rows + 1
	}
	end = start + rows
	if end > len(m.filtered) {
		end = len(m.filtered)
	}
	return start, end
}

// topFrameTabs builds the top border's tabs: the panel name, the live filters,
// and the current view settings.
func (m Model) topFrameTabs() (left, right []tab) {
	left = []tab{
		m.tabOf("", "", "pscope"),
		m.procFilterTab(),
		m.searchTab(),
	}

	mode := "listening"
	if m.filterMode == filter.ModeAll {
		mode = "all"
	}
	left = append(left, m.tabValue("a", "a", "", mode))

	arrow := "↑"
	if m.sortDesc {
		arrow = "↓"
	}
	left = append(left, m.tabValue("s", "s", "", m.sortField.String()+arrow))

	switch m.protocol {
	case filter.ProtoTCP:
		left = append(left, m.tabValue("t", "t", "", "tcp"))
	case filter.ProtoUDP:
		left = append(left, m.tabValue("u", "u", "", "udp"))
	}
	switch m.exposure {
	case filter.ExposureExternal:
		left = append(left, m.tabValue("e", "e", "", "external"))
	case filter.ExposureLocalhost:
		left = append(left, m.tabValue("l", "l", "", "localhost"))
	}
	if m.onlyCommon {
		left = append(left, m.tabOf("", "", "common"))
	}

	tcp, udp, listen, ext := countSummary(m.entries)
	right = []tab{
		m.tabOf("", "", fmt.Sprintf("tcp %d  udp %d  listen %d  ext %d", tcp, udp, listen, ext)),
	}
	if m.loading {
		right = append(right, rawTab(m.theme.Loading.Render("scanning…")))
	} else if !m.lastScanAt.IsZero() {
		right = append(right, m.tabOf("", "", m.lastScanAt.Format("15:04:05")))
	}
	return left, right
}

// renderTopFrame draws the top border with the panel name, the live filters,
// and the current view settings embedded in it.
func (m Model) renderTopFrame() string {
	left, right := m.topFrameTabs()
	return m.frameLine(true, left, right)
}

// procFilterTab is the btop-style "f" filter, edited in place in the border.
func (m Model) procFilterTab() tab {
	if m.procMode {
		return rawTab(m.theme.FrameHot.Render("f") + " " +
			m.procInput.View() + " " + m.theme.FrameTab.Render("↵"))
	}
	if m.procFilter == "" {
		return m.tabOf("f", "f", "filter")
	}
	return m.tabValue("f", "f", "", m.procFilter)
}

func (m Model) searchTab() tab {
	if m.searchMode {
		return rawTab(m.theme.FrameHot.Render("/") + " " +
			m.input.View() + " " + m.theme.FrameTab.Render("↵"))
	}
	if m.query == "" {
		return m.tabOf("/", "/", "search")
	}
	return m.tabValue("/", "/", "", m.query)
}

// bottomFrameTabs builds the bottom border's tabs: the action hints, each
// clickable as the shortcut it advertises, plus the position counter.
func (m Model) bottomFrameTabs() (left, right []tab) {
	left = []tab{
		m.tabOf("", "↑↓", "select"),
		m.tabOf("enter", "↵", "info"),
		m.tabOf("c", "c", "copy"),
		m.tabOf("k", "k", "kill"),
		m.tabOf("r", "r", "refresh"),
		m.tabOf("?", "?", "help"),
		m.tabOf("q", "q", "quit"),
	}
	if n := len(m.filtered); n > 0 {
		right = append(right, m.tabValue("", "", "", fmt.Sprintf("%d/%d", m.selectedIndex+1, n)))
	}
	return left, right
}

// renderBottomFrame draws the bottom border with the action hints and the
// position counter.
func (m Model) renderBottomFrame() string {
	left, right := m.bottomFrameTabs()
	return m.frameLine(false, left, right)
}

// tableHeaderY is the screen row carrying the column headers.
const tableHeaderY = 1

// headerFieldAt maps a click on the column header row to the sort field of the
// column under it.
func (m Model) headerFieldAt(x int) (filter.SortField, bool) {
	cols, widths := m.tableLayout()
	colX := 2 // left border plus the one-cell padding inside it
	for i, c := range cols {
		if c.Sortable && x >= colX && x < colX+widths[i] {
			return c.SortBy, true
		}
		colX += widths[i] + 1
	}
	return 0, false
}

// sortByField switches the sort to f, flipping the direction when f is already
// the active field — the behaviour a column header click promises.
func (m Model) sortByField(f filter.SortField) Model {
	if m.sortField == f {
		m.sortDesc = !m.sortDesc
	} else {
		m.sortField = f
		m.sortDesc = false
	}
	applyFiltersAndSort(&m)
	return m
}

func (m Model) renderColumnHeader() string {
	cols, widths := m.tableLayout()
	if len(cols) == 0 {
		return m.bodyLine(padRight("", m.contentWidth()), " ")
	}
	cells := make([]string, len(cols))
	for i, c := range cols {
		cells[i] = padOrTruncate(strings.ToUpper(c.Title), widths[i])
	}
	header := " " + strings.Join(cells, " ")
	// The rail cell doubles as the sort direction indicator on this row.
	arrow := "↑"
	if m.sortDesc {
		arrow = "↓"
	}
	return m.bodyLine(
		m.theme.TableHeader.Render(padRight(header, m.contentWidth())),
		m.theme.FrameOn.Render(arrow),
	)
}

func (m Model) tableLayout() ([]columnDef, []int) {
	// One leading space of padding inside the left border.
	return layoutColumns(activeColumns(m.config.Columns), m.contentWidth()-1)
}

func (m Model) renderRows() []string {
	rows := m.rowsAvailable()
	cols, widths := m.tableLayout()
	if len(m.filtered) == 0 || len(cols) == 0 {
		return m.renderEmpty(rows)
	}

	start, end := m.viewport()
	bar := scrollbar(len(m.filtered), start, end-start, rows)

	lines := make([]string, 0, rows)
	for i := start; i < end; i++ {
		entry := m.filtered[i]
		cells := make([]string, len(cols))
		for j, c := range cols {
			val := c.Value(entry)
			if c.Shorten != nil {
				val = c.Shorten(val, widths[j])
			}
			cells[j] = padOrTruncate(val, widths[j])
		}

		var content string
		if i == m.selectedIndex {
			content = m.theme.RowSelected.Render(padRight(" "+strings.Join(cells, " "), m.contentWidth()))
		} else {
			for j, c := range cols {
				if c.Style != nil {
					cells[j] = c.Style(m.theme, entry).Render(cells[j])
				} else {
					cells[j] = m.theme.Row.Render(cells[j])
				}
			}
			content = " " + strings.Join(cells, " ")
		}
		lines = append(lines, m.bodyLine(content, m.railCell(bar, i-start)))
	}
	// Keep the panel a fixed height so the bottom border never moves.
	for i := len(lines); i < rows; i++ {
		lines = append(lines, m.bodyLine(strings.Repeat(" ", m.contentWidth()), " "))
	}
	return lines
}

func (m Model) railCell(bar []bool, i int) string {
	if bar == nil || i < 0 || i >= len(bar) {
		return " "
	}
	if bar[i] {
		return m.theme.ScrollThumb.Render("┃")
	}
	return m.theme.ScrollTrack.Render("│")
}

// scrollbar reports, for each visible row, whether the scrollbar thumb covers
// it. It returns nil when everything already fits on screen.
func scrollbar(total, start, visible, height int) []bool {
	if total <= visible || height <= 0 {
		return nil
	}
	bar := make([]bool, height)
	size := height * visible / total
	if size < 1 {
		size = 1
	}
	span := total - visible
	pos := 0
	if span > 0 {
		pos = start * (height - size) / span
	}
	for i := pos; i < pos+size && i < height; i++ {
		bar[i] = true
	}
	return bar
}

func (m Model) renderEmpty(rows int) []string {
	msg := "No matching ports"
	hint := "r refresh · / search · f filter by process · esc clear"
	if m.loading {
		msg, hint = "Scanning…", ""
	}
	block := lipgloss.JoinVertical(lipgloss.Center,
		m.theme.Title.Render(msg),
		m.theme.Hint.Render(hint),
	)
	placed := lipgloss.Place(m.contentWidth(), rows, lipgloss.Center, lipgloss.Center, block)

	lines := strings.Split(placed, "\n")
	out := make([]string, 0, rows)
	for i := 0; i < rows; i++ {
		content := strings.Repeat(" ", m.contentWidth())
		if i < len(lines) {
			content = padRight(lines[i], m.contentWidth())
		}
		out = append(out, m.bodyLine(content, " "))
	}
	return out
}

// renderNotice is the single in-panel line used for copy feedback, scan errors
// and permission warnings. It is collapsed to one line so the table height
// stays predictable.
func (m Model) renderNotice() string {
	var line string
	switch {
	case m.statusMsg != "" && time.Since(m.statusMsgAt) < statusVisible:
		line = m.theme.StatusOK.Render("✓ " + m.statusMsg)
	case m.err != nil:
		line = m.theme.Error.Render("✗ " + m.err.Error())
	case len(m.warnings) > 0:
		line = m.theme.Warning.Render("! " + m.warnings[0])
		if len(m.warnings) > 1 {
			line += m.theme.Hint.Render(fmt.Sprintf("  (+%d more)", len(m.warnings)-1))
		}
	case len(m.errors) > 0:
		line = m.theme.Warning.Render(fmt.Sprintf("! %d processes hidden (permission denied) — try sudo for details", len(m.errors)))
	default:
		return ""
	}
	return m.bodyLine(padRight(" "+truncateStyled(line, m.contentWidth()-1), m.contentWidth()), " ")
}

func (m Model) joinBits(bits []string) string {
	return strings.Join(bits, m.theme.Separator.Render("  ·  "))
}

func (m Model) modalPad() int {
	if m.height < 16 {
		return 0
	}
	return 1
}

// modalBudget is how many content lines a modal may use before it would spill
// past the edge of the screen.
func (m Model) modalBudget() int {
	h := m.height - 2 - 2*m.modalPad()
	if h < 1 {
		h = 1
	}
	return h
}

// modalStyle sizes a modal so that its content area is exactly inner cells
// wide. lipgloss counts horizontal padding inside Width but draws the border
// outside it, so the box ends up inner+6 cells wide overall.
func (m Model) modalStyle(base lipgloss.Style, inner int) lipgloss.Style {
	return base.Padding(m.modalPad(), 2).Width(inner + 4)
}

func (m Model) modalWidth() int {
	w := m.width - 8
	if w > 100 {
		w = 100
	}
	if w > m.width-4 {
		w = m.width - 4
	}
	if w < 24 {
		w = 24
	}
	return w
}

func (m Model) renderConfirm() string {
	entry, ok := currentEntry(m)
	if !ok {
		return ""
	}
	inner := m.modalWidth() - 6
	sigName := signalName(m.killSignal)

	lines := []string{
		m.theme.Error.Render("Kill process"),
		"",
		m.theme.DetailKey.Render(padRight("process", 10)) + " " + m.theme.DetailValue.Render(entry.ProcessName),
		m.theme.DetailKey.Render(padRight("pid", 10)) + " " + m.theme.DetailValue.Render(fmt.Sprintf("%d", entry.PID)),
		m.theme.DetailKey.Render(padRight("port", 10)) + " " + m.theme.DetailValue.Render(fmt.Sprintf("%d", entry.LocalPort)),
		m.theme.DetailKey.Render(padRight("signal", 10)) + " " + m.theme.DetailValue.Render("SIG"+sigName),
	}
	if entry.IsSystemProcess || (entry.User != "" && entry.User != currentUser()) {
		lines = append(lines, "", m.theme.Warning.Render("! may require elevated permissions"))
	}
	lines = append(lines,
		"",
		m.theme.Rule.Render(strings.Repeat("─", inner)),
		m.theme.HelpKey.Render("y")+" "+m.theme.HelpDesc.Render("confirm")+
			m.theme.Separator.Render("  ·  ")+
			m.theme.HelpKey.Render("n/esc")+" "+m.theme.HelpDesc.Render("cancel"),
	)
	lines = fitLines(lines, m.modalBudget())
	return m.modalStyle(m.theme.ModalDanger, inner).Render(strings.Join(lines, "\n"))
}

// fitLines squeezes a modal body into budget lines, first by dropping blank
// spacers and only then by cutting from the middle, which keeps the title and
// the key hints visible.
func fitLines(lines []string, budget int) []string {
	if len(lines) <= budget {
		return lines
	}
	kept := dropSpacers(lines)
	if len(kept) <= budget {
		return kept
	}
	if budget < 1 {
		budget = 1
	}
	head := budget / 2
	tail := budget - head
	return append(append([]string{}, kept[:head]...), kept[len(kept)-tail:]...)
}

// maxValueLines bounds how far a single field may wrap, so that one enormous
// command line cannot push every other field out of the popup. The untruncated
// value is always still available via the copy keys.
const maxValueLines = 6

// detailRow is one rendered line of the detail popup. A field that wraps owns
// several consecutive rows, all tagged with the same field index.
type detailRow struct {
	field int
	label string
	value string
	empty bool
}

// wrapDetailFields lays each field out as label plus a wrapped value, with
// continuation lines indented under the value column.
func wrapDetailFields(fields []detailField, labelWidth, valueWidth int) []detailRow {
	var rows []detailRow
	for i, f := range fields {
		empty := strings.TrimSpace(f.Value) == ""
		text := f.Value
		if empty {
			text = "—"
		}
		chunks := wrapCells(text, valueWidth)
		if len(chunks) > maxValueLines {
			chunks = chunks[:maxValueLines]
			last := chunks[maxValueLines-1]
			if runewidth.StringWidth(last) > valueWidth-1 {
				last = runewidth.Truncate(last, valueWidth-1, "")
			}
			chunks[maxValueLines-1] = last + "…"
		}
		for j, c := range chunks {
			label := strings.Repeat(" ", labelWidth)
			if j == 0 {
				label = padRight(strings.ToLower(f.Label), labelWidth)
			}
			rows = append(rows, detailRow{
				field: i,
				label: label,
				value: padOrTruncate(c, valueWidth),
				empty: empty,
			})
		}
	}
	return rows
}

// detailWindow picks the slice of rows to show, keeping the selected field in
// view. A field taller than the popup is anchored to its first line.
func detailWindow(rows []detailRow, field, visible int) (start, end int) {
	first, last := 0, len(rows)-1
	for i, r := range rows {
		if r.field == field {
			first = i
			break
		}
	}
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].field == field {
			last = i
			break
		}
	}
	if last >= visible {
		start = last - visible + 1
	}
	if start > first {
		start = first
	}
	end = start + visible
	if end > len(rows) {
		end = len(rows)
	}
	return start, end
}

const detailLabelWidth = 12

// detailLayout wraps the entry's fields and picks the visible slice of rows.
// Rendering and mouse hit testing share it so a click always lands on the field
// the user actually sees.
func (m Model) detailLayout(entry pscope.PortEntry) (rows []detailRow, start, end, inner, valueWidth int) {
	inner = m.modalWidth() - 6
	valueWidth = inner - detailLabelWidth - 1
	if valueWidth < 8 {
		valueWidth = 8
	}
	// Reserve room for the title, the two rules, the hint line and the status.
	chrome := 4
	if m.statusMsg != "" && time.Since(m.statusMsgAt) < statusVisible {
		chrome++
	}
	visible := m.modalBudget() - chrome
	if visible < 1 {
		visible = 1
	}
	rows = wrapDetailFields(detailFields(entry), detailLabelWidth, valueWidth)
	start, end = detailWindow(rows, m.detailIndex, visible)
	return rows, start, end, inner, valueWidth
}

// detailFieldAt maps a row inside the detail modal (0 being its first line) to
// the field drawn there.
func (m Model) detailFieldAt(entry pscope.PortEntry, relY int) (int, bool) {
	rows, start, end, _, _ := m.detailLayout(entry)
	i := relY - (1 + m.modalPad() + 2) // border, padding, title and rule
	if i < 0 || start+i >= end {
		return 0, false
	}
	return rows[start+i].field, true
}

func (m Model) renderDetail() string {
	entry, ok := currentEntry(m)
	if !ok {
		return m.theme.Modal.Render(m.theme.Hint.Render("No entry selected — press esc to close."))
	}
	rows, start, end, inner, valueWidth := m.detailLayout(entry)

	protoStyle := m.theme.CellTCP
	if entry.Protocol == pscope.ProtocolUDP {
		protoStyle = m.theme.CellUDP
	}
	stateStyle := m.theme.CellIdle
	switch entry.State {
	case pscope.StateListen:
		stateStyle = m.theme.CellListen
	case pscope.StateEstablished:
		stateStyle = m.theme.CellActive
	}

	title := m.theme.ModalTitle.Render(fmt.Sprintf("%d", entry.LocalPort)) + "  " +
		m.theme.CellProcess.Render(entry.ProcessName) + "  " +
		protoStyle.Render(strings.ToUpper(string(entry.Protocol))) + " " +
		stateStyle.Render(string(entry.State))

	showStatus := m.statusMsg != "" && time.Since(m.statusMsgAt) < statusVisible

	more := ""
	if end-start < len(rows) {
		more = m.theme.Hint.Render(fmt.Sprintf("%d/%d", m.detailIndex+1, detailFieldCount))
	} else {
		more = m.theme.Hint.Render("esc close")
	}

	lines := []string{
		spread(title, more, inner),
		m.theme.Rule.Render(strings.Repeat("─", inner)),
	}
	for _, r := range rows[start:end] {
		switch {
		case r.field == m.detailIndex:
			lines = append(lines, m.theme.RowSelected.Render(r.label+" "+r.value))
		case r.empty:
			lines = append(lines, m.theme.DetailKey.Render(r.label)+" "+m.theme.Hint.Render(r.value))
		default:
			lines = append(lines, m.theme.DetailKey.Render(r.label)+" "+m.theme.DetailValue.Render(r.value))
		}
	}
	lines = append(lines,
		m.theme.Rule.Render(strings.Repeat("─", inner)),
		m.joinBits([]string{
			m.theme.HelpKey.Render("↑↓") + " " + m.theme.HelpDesc.Render("field"),
			m.theme.HelpKey.Render("c") + " " + m.theme.HelpDesc.Render("copy"),
			m.theme.HelpKey.Render("y") + " " + m.theme.HelpDesc.Render("copy all"),
		}),
	)
	if showStatus {
		lines = append(lines, m.theme.StatusOK.Render("✓ "+truncate(m.statusMsg, valueWidth)))
	}
	lines = fitLines(lines, m.modalBudget())
	return m.modalStyle(m.theme.Modal, inner).Render(strings.Join(lines, "\n"))
}

func (m Model) renderHelp() string {
	type row struct{ Keys, Desc string }
	groups := []struct {
		Title string
		Rows  []row
	}{
		{"Navigate", []row{
			{"↑/↓ · j", "move up/down"},
			{"pgup/pgdn", "page up/down"},
			{"home/end", "jump to first/last"},
			{"d · enter", "open details"},
			{"esc", "back / clear search"},
			{"q · ctrl+c", "quit"},
			{"click", "select row · tabs · headers"},
			{"wheel", "scroll list"},
		}},
		{"Filter", []row{
			{"f", "filter by process name"},
			{"/", "search every field"},
			{"r", "refresh"},
			{"a", "toggle listening/all"},
			{"t · u", "toggle TCP / UDP"},
			{"e · l", "toggle external / localhost"},
			{"s · S", "cycle sort / reverse"},
		}},
		{"Act", []row{
			{"c", "copy row summary"},
			{"p · o", "copy PID / port"},
			{"w · x", "copy working dir / executable"},
			{"k", "kill process"},
		}},
	}

	inner := m.modalWidth() - 6
	const keyWidth = 12

	var body []string
	for i, g := range groups {
		if i > 0 {
			body = append(body, "")
		}
		body = append(body, m.theme.FilterLabel.Render(g.Title))
		for _, r := range g.Rows {
			body = append(body, "  "+m.theme.HelpKey.Render(padRight(r.Keys, keyWidth))+"  "+m.theme.HelpDesc.Render(r.Desc))
		}
	}

	// Two lines of chrome: the title and the rule beneath it.
	visible := m.modalBudget() - 2
	if visible < 1 {
		visible = 1
	}
	hint := "any key closes"
	if len(body) > visible {
		// Drop the spacers before giving up screen real estate to scrolling.
		body = dropSpacers(body)
	}
	if len(body) > visible {
		offset := clampInt(m.helpOffset, 0, len(body)-visible)
		hint = fmt.Sprintf("↑↓ scroll · %d/%d", offset+visible, len(body))
		body = body[offset : offset+visible]
	}

	lines := append([]string{
		spread(m.theme.ModalTitle.Render("PScope"), m.theme.Hint.Render(hint), inner),
		m.theme.Rule.Render(strings.Repeat("─", inner)),
	}, body...)
	return m.modalStyle(m.theme.Modal, inner).Render(strings.Join(lines, "\n"))
}

// dropSpacers removes the blank separator lines from a modal body.
func dropSpacers(lines []string) []string {
	kept := make([]string, 0, len(lines))
	for _, l := range lines {
		if strings.TrimSpace(ansiStrip(l)) == "" {
			continue
		}
		kept = append(kept, l)
	}
	return kept
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func activeColumns(c config.ColumnsConfig) []columnDef {
	all := columnDefs()
	out := make([]columnDef, 0, len(all))
	for _, def := range all {
		if def.Enabled(c) {
			out = append(out, def)
		}
	}
	return out
}

// layoutColumns fits cols into total cells, dropping trailing columns when even
// their minimum widths do not fit. The returned widths always sum to exactly
// total (minus the single-cell gaps) so the scrollbar stays aligned.
func layoutColumns(cols []columnDef, total int) ([]columnDef, []int) {
	if total <= 0 || len(cols) == 0 {
		return nil, nil
	}
	for len(cols) > 1 {
		used := len(cols) - 1
		for _, c := range cols {
			used += c.Min
		}
		if used <= total {
			break
		}
		cols = cols[:len(cols)-1]
	}

	avail := total - (len(cols) - 1)
	widths := make([]int, len(cols))
	used, totalWeight := 0, 0
	for i, c := range cols {
		widths[i] = c.Min
		used += c.Min
		totalWeight += c.Weight
	}

	if extra := avail - used; extra > 0 && totalWeight > 0 {
		for i, c := range cols {
			add := extra * c.Weight / totalWeight
			widths[i] += add
			used += add
		}
	}
	// Hand any rounding leftovers to the heaviest column.
	if slack := avail - used; slack != 0 {
		heaviest := 0
		for i, c := range cols {
			if c.Weight > cols[heaviest].Weight {
				heaviest = i
			}
		}
		if widths[heaviest]+slack >= 1 {
			widths[heaviest] += slack
		}
	}
	return cols, widths
}

func padOrTruncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	w := runewidth.StringWidth(s)
	if w == width {
		return s
	}
	if w > width {
		return padRight(runewidth.Truncate(s, width, "…"), width)
	}
	return s + strings.Repeat(" ", width-w)
}

// truncatePath shortens a filesystem path to width cells by eliding its middle,
// which keeps both the root and the trailing segments — usually the parts that
// identify the process — readable. Plain tail truncation would drop exactly the
// segments that matter.
func truncatePath(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= width {
		return s
	}
	if !strings.Contains(s, "/") {
		return runewidth.Truncate(s, width, "…")
	}

	lead := ""
	if strings.HasPrefix(s, "/") {
		lead = "/"
	}
	segs := strings.Split(strings.Trim(s, "/"), "/")
	const gap = "…/"
	snapped := ""
	if len(segs) >= 3 {
		head := lead + segs[0] + "/"
		budget := width - runewidth.StringWidth(head) - runewidth.StringWidth(gap)
		if tail := longestTail(segs, 1, budget); tail != "" {
			snapped = head + gap + tail
		}
	}
	if snapped == "" {
		// No room for a head, but still try to cut on a segment boundary.
		if tail := longestTail(segs, 0, width-runewidth.StringWidth(gap)); tail != "" {
			snapped = gap + tail
		}
	}
	// Snapping to a segment boundary reads best, but only when the segments that
	// survive are worth the column. Paths like ".../com.apple.foo/Data" end in a
	// generic segment, so snapping would waste most of the width on "…/Data" and
	// hide the part that identifies the process. Fall back to a plain middle cut
	// whenever snapping leaves too much of the column unused.
	if snapped != "" && runewidth.StringWidth(snapped) >= width-width/4 {
		return snapped
	}
	return truncateMiddle(s, width)
}

// longestTail returns the longest run of trailing segments (down to index min)
// that fits in budget cells, or "" if not even the last segment fits.
func longestTail(segs []string, min, budget int) string {
	tail := ""
	for i := len(segs) - 1; i >= min; i-- {
		cand := segs[i]
		if tail != "" {
			cand += "/" + tail
		}
		if runewidth.StringWidth(cand) > budget {
			break
		}
		tail = cand
	}
	return tail
}

// truncateMiddle elides the centre of s so that both of its ends survive.
func truncateMiddle(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	keep := width - 1
	head := keep / 2
	return runewidth.Truncate(s, head, "") + "…" + lastCells(s, keep-head)
}

// lastCells returns the longest suffix of s that fits in want cells.
func lastCells(s string, want int) string {
	r := []rune(s)
	w, i := 0, len(r)
	for i > 0 {
		rw := runewidth.RuneWidth(r[i-1])
		if w+rw > want {
			break
		}
		w += rw
		i--
	}
	return string(r[i:])
}

func padRight(s string, width int) string {
	w := runewidth.StringWidth(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

// spread pushes left and right to opposite ends of a width-wide line, keeping
// any ANSI styling intact.
func spread(left, right string, width int) string {
	lw := lipgloss.Width(left)
	rw := lipgloss.Width(right)
	if right == "" {
		return left
	}
	gap := width - lw - rw
	if gap < 1 {
		return truncateStyled(left, width)
	}
	return left + strings.Repeat(" ", gap) + right
}

func countSummary(entries []pscope.PortEntry) (tcp, udp, listen, external int) {
	for _, e := range entries {
		if e.Protocol == pscope.ProtocolTCP {
			tcp++
		} else if e.Protocol == pscope.ProtocolUDP {
			udp++
		}
		if e.State == pscope.StateListen || e.Protocol == pscope.ProtocolUDP {
			listen++
		}
		if e.IsExternal {
			external++
		}
	}
	return
}
