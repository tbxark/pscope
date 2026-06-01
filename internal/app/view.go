package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
	"github.com/tbxark/portscope/internal/config"
	"github.com/tbxark/portscope/internal/filter"
	"github.com/tbxark/portscope/pkg/portscope"
)

type columnDef struct {
	Title   string
	Min     int
	Weight  int
	Enabled func(cols config.ColumnsConfig) bool
	Value   func(e portscope.PortEntry) string
}

func columnDefs() []columnDef {
	return []columnDef{
		{Title: "Port", Min: 5, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.Port }, Value: func(e portscope.PortEntry) string {
			return fmt.Sprintf("%d", e.LocalPort)
		}},
		{Title: "Proto", Min: 5, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.Proto }, Value: func(e portscope.PortEntry) string {
			return strings.ToUpper(string(e.Protocol))
		}},
		{Title: "State", Min: 5, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.State }, Value: func(e portscope.PortEntry) string {
			return string(e.State)
		}},
		{Title: "Process", Min: 8, Weight: 3, Enabled: func(c config.ColumnsConfig) bool { return c.Process }, Value: func(e portscope.PortEntry) string {
			return e.ProcessName
		}},
		{Title: "PID", Min: 6, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.PID }, Value: func(e portscope.PortEntry) string {
			return fmt.Sprintf("%d", e.PID)
		}},
		{Title: "Address", Min: 9, Weight: 2, Enabled: func(c config.ColumnsConfig) bool { return c.Address }, Value: func(e portscope.PortEntry) string {
			return e.LocalAddress
		}},
		{Title: "User", Min: 5, Weight: 1, Enabled: func(c config.ColumnsConfig) bool { return c.User }, Value: func(e portscope.PortEntry) string {
			return e.User
		}},
		{Title: "Directory", Min: 8, Weight: 4, Enabled: func(c config.ColumnsConfig) bool { return c.Directory }, Value: func(e portscope.PortEntry) string {
			return e.WorkingDir
		}},
		{Title: "Executable", Min: 8, Weight: 3, Enabled: func(c config.ColumnsConfig) bool { return c.Executable }, Value: func(e portscope.PortEntry) string {
			return e.ExecutablePath
		}},
		{Title: "Command", Min: 10, Weight: 4, Enabled: func(c config.ColumnsConfig) bool { return c.Command }, Value: func(e portscope.PortEntry) string {
			return joinCmd(e.CommandLine)
		}},
	}
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}
	if m.helpMode {
		return m.renderHelp()
	}
	if m.detailMode {
		return m.renderDetail()
	}

	var sections []string
	sections = append(sections, m.renderHeader())
	sections = append(sections, m.renderFilterBar())
	sections = append(sections, m.renderTable())

	if msg := m.renderStatus(); msg != "" {
		sections = append(sections, msg)
	}
	if warn := m.renderWarnings(); warn != "" {
		sections = append(sections, warn)
	}
	sections = append(sections, m.renderFooter())

	body := lipgloss.JoinVertical(lipgloss.Left, sections...)

	if m.confirmKill {
		return lipgloss.JoinVertical(lipgloss.Left, body, m.renderConfirm())
	}
	return body
}

func (m Model) renderHeader() string {
	tcp, udp, listen, ext := countSummary(m.entries)
	parts := []string{
		m.theme.Title.Render("PortScope"),
		fmt.Sprintf("TCP: %d", tcp),
		fmt.Sprintf("UDP: %d", udp),
		fmt.Sprintf("Listening: %d", listen),
		fmt.Sprintf("External: %d", ext),
	}
	if !m.lastScanAt.IsZero() {
		parts = append(parts, "Refreshed: "+m.lastScanAt.Format("15:04:05"))
	}
	if m.loading {
		parts = append(parts, m.theme.Loading.Render("scanning..."))
	}
	line := strings.Join(parts, "  ")
	return m.theme.HeaderBar.Width(m.width).Render(line)
}

func (m Model) renderFilterBar() string {
	var bits []string

	if m.searchMode {
		bits = append(bits, m.input.View())
	} else {
		q := m.query
		if q == "" {
			q = "(none)"
		}
		bits = append(bits, m.theme.FilterLabel.Render("Filter:")+" "+q)
	}

	mode := "Listening"
	if m.filterMode == filter.ModeAll {
		mode = "All"
	}
	bits = append(bits, m.theme.FilterLabel.Render("Mode:")+" "+mode)

	arrow := "↑"
	if m.sortDesc {
		arrow = "↓"
	}
	bits = append(bits, m.theme.FilterLabel.Render("Sort:")+" "+m.sortField.String()+" "+arrow)

	switch m.protocol {
	case filter.ProtoTCP:
		bits = append(bits, m.theme.FilterLabel.Render("Proto:")+" TCP")
	case filter.ProtoUDP:
		bits = append(bits, m.theme.FilterLabel.Render("Proto:")+" UDP")
	}
	switch m.exposure {
	case filter.ExposureExternal:
		bits = append(bits, m.theme.FilterLabel.Render("Exposure:")+" External")
	case filter.ExposureLocalhost:
		bits = append(bits, m.theme.FilterLabel.Render("Exposure:")+" Localhost")
	}
	if m.onlyCommon {
		bits = append(bits, m.theme.FilterLabel.Render("Only:")+" Common")
	}
	line := strings.Join(bits, "  ")
	return m.theme.StatusBar.Width(m.width).Render(line)
}

func (m Model) renderTable() string {
	cols := activeColumns(m.config.Columns)
	if len(cols) == 0 {
		return m.theme.Hint.Render("(no columns enabled)")
	}
	widths := computeWidths(cols, m.width)

	var lines []string

	// Header row
	var headerCells []string
	for i, c := range cols {
		headerCells = append(headerCells, padOrTruncate(c.Title, widths[i]))
	}
	header := strings.Join(headerCells, " ")
	lines = append(lines, m.theme.TableHeader.Render(header))

	// Body rows
	if len(m.filtered) == 0 {
		lines = append(lines, m.theme.Hint.Render("No matching ports — press r to refresh, / to search."))
		return strings.Join(lines, "\n")
	}

	rowsAvail := m.height - 7
	if rowsAvail < 3 {
		rowsAvail = 3
	}
	start := 0
	if m.selectedIndex >= rowsAvail {
		start = m.selectedIndex - rowsAvail + 1
	}
	end := start + rowsAvail
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	for i := start; i < end; i++ {
		entry := m.filtered[i]
		var cells []string
		for j, c := range cols {
			cells = append(cells, padOrTruncate(c.Value(entry), widths[j]))
		}
		row := strings.Join(cells, " ")
		if i == m.selectedIndex {
			row = m.theme.RowSelected.Render(row)
		} else if i%2 == 1 {
			row = m.theme.RowAlt.Render(row)
		} else {
			row = m.theme.Row.Render(row)
		}
		lines = append(lines, row)
	}

	pos := fmt.Sprintf("%d/%d", m.selectedIndex+1, len(m.filtered))
	lines = append(lines, m.theme.Hint.Render(pos))

	return strings.Join(lines, "\n")
}

func (m Model) renderFooter() string {
	hints := []string{
		"↑/↓ move",
		"/ search",
		"r refresh",
		"d details",
		"c copy",
		"k kill",
		"s sort",
		"? help",
		"q quit",
	}
	line := strings.Join(hints, "  ")
	return m.theme.StatusBar.Width(m.width).Render(line)
}

func (m Model) renderWarnings() string {
	if len(m.warnings) == 0 && m.err == nil && len(m.errors) == 0 {
		return ""
	}
	var parts []string
	if m.err != nil {
		parts = append(parts, m.theme.Error.Render("Error: "+m.err.Error()))
	}
	for _, w := range m.warnings {
		parts = append(parts, m.theme.Warning.Render("Warning: "+w))
	}
	if len(m.errors) > 0 {
		parts = append(parts, m.theme.Warning.Render(fmt.Sprintf("Warning: %d processes hidden due to permission denied. Try sudo for more details.", len(m.errors))))
	}
	return strings.Join(parts, "\n")
}

func (m Model) renderStatus() string {
	if m.statusMsg == "" {
		return ""
	}
	if time.Since(m.statusMsgAt) >= statusVisible {
		return ""
	}
	return m.theme.StatusOK.Render(m.statusMsg)
}

func (m Model) renderConfirm() string {
	entry, ok := currentEntry(m)
	if !ok {
		return ""
	}
	sigName := signalName(m.killSignal)
	lines := []string{
		fmt.Sprintf("Kill process %s PID %d using SIG%s?", entry.ProcessName, entry.PID, sigName),
		"[y] yes   [n/esc] cancel",
	}
	if entry.IsSystemProcess || (entry.User != "" && entry.User != currentUser()) {
		lines = append(lines, m.theme.Warning.Render("This process may require elevated permissions."))
	}
	return m.theme.Modal.Render(strings.Join(lines, "\n"))
}

func (m Model) renderDetail() string {
	entry, ok := currentEntry(m)
	if !ok {
		return m.theme.Hint.Render("No entry selected. Press esc to go back.")
	}
	fields := detailFields(entry)
	var lines []string
	lines = append(lines, m.theme.Title.Render("Detail"))
	lines = append(lines, "")
	for i, f := range fields {
		key := m.theme.DetailKey.Render(padRight(f.Label+":", 14))
		val := m.theme.DetailValue.Render(f.Value)
		line := key + " " + val
		if i == m.detailIndex {
			line = m.theme.RowSelected.Render(padRight(f.Label+": "+f.Value, m.width-4))
		}
		lines = append(lines, line)
	}
	lines = append(lines, "")
	lines = append(lines, m.theme.Hint.Render("c copy selected field  y copy all  j/k move  esc back"))
	if msg := m.renderStatus(); msg != "" {
		lines = append(lines, msg)
	}
	body := strings.Join(lines, "\n")
	return m.theme.Box.Render(body)
}

func (m Model) renderHelp() string {
	type row struct {
		Keys string
		Desc string
	}
	rows := []row{
		{"q / ctrl+c", "Quit"},
		{"↑/↓ / j", "Move up/down"},
		{"pgup/pgdn", "Page up/down"},
		{"home/end", "Jump to first/last"},
		{"/", "Search"},
		{"esc", "Exit search / Back"},
		{"r", "Refresh"},
		{"a", "Toggle listening/all"},
		{"t", "Toggle TCP filter"},
		{"u", "Toggle UDP filter"},
		{"e", "Toggle external"},
		{"l", "Toggle localhost"},
		{"s", "Cycle sort field"},
		{"S", "Toggle asc/desc"},
		{"d / enter", "Details"},
		{"c", "Copy row summary"},
		{"p", "Copy PID"},
		{"o", "Copy port"},
		{"w", "Copy working dir"},
		{"x", "Copy executable"},
		{"k", "Kill process"},
		{"?", "Help"},
	}
	var lines []string
	lines = append(lines, m.theme.Title.Render("PortScope Help"))
	lines = append(lines, "")
	for _, r := range rows {
		lines = append(lines, m.theme.HelpKey.Render(padRight(r.Keys, 14))+"  "+m.theme.HelpDesc.Render(r.Desc))
	}
	lines = append(lines, "")
	lines = append(lines, m.theme.Hint.Render("Press any key to return."))
	return m.theme.Box.Render(strings.Join(lines, "\n"))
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

func computeWidths(cols []columnDef, total int) []int {
	if total <= 0 {
		total = 80
	}
	avail := total - (len(cols) - 1)
	if avail < 0 {
		avail = total
	}
	widths := make([]int, len(cols))
	used := 0
	totalWeight := 0
	for i, c := range cols {
		widths[i] = c.Min
		used += c.Min
		totalWeight += c.Weight
	}
	extra := avail - used
	if extra > 0 && totalWeight > 0 {
		for i, c := range cols {
			add := (extra * c.Weight) / totalWeight
			widths[i] += add
		}
	}
	return widths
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
		return runewidth.Truncate(s, width, "…")
	}
	return s + strings.Repeat(" ", width-w)
}

func padRight(s string, width int) string {
	w := runewidth.StringWidth(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func countSummary(entries []portscope.PortEntry) (tcp, udp, listen, external int) {
	for _, e := range entries {
		if e.Protocol == portscope.ProtocolTCP {
			tcp++
		} else if e.Protocol == portscope.ProtocolUDP {
			udp++
		}
		if e.State == portscope.StateListen || e.Protocol == portscope.ProtocolUDP {
			listen++
		}
		if e.IsExternal {
			external++
		}
	}
	return
}
