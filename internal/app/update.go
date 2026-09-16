package app

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tbxark/pscope/internal/filter"
	"github.com/tbxark/pscope/internal/scanner"
	"github.com/tbxark/pscope/pkg/pscope"
)

const statusVisible = 3 * time.Second

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case scanStartedMsg:
		m.loading = true
		return m, nil

	case scanFinishedMsg:
		m.loading = false
		m.err = nil
		m.entries = msg.Result.Entries
		m.lastScanAt = msg.Result.ScannedAt
		m.scanDuration = msg.Result.Duration
		m.warnings = msg.Result.Warnings
		m.errors = msg.Result.Errors
		applyFiltersAndSort(&m)
		clampSelection(&m)
		var cmds []tea.Cmd
		if m.watchInterval > 0 {
			cmds = append(cmds, tickCmd(m.watchInterval))
		}
		return m, tea.Batch(cmds...)

	case scanFailedMsg:
		m.loading = false
		m.err = msg.Err
		var cmds []tea.Cmd
		if m.watchInterval > 0 {
			cmds = append(cmds, tickCmd(m.watchInterval))
		}
		return m, tea.Batch(cmds...)

	case tickMsg:
		if m.loading {
			return m, nil
		}
		m.loading = true
		return m, scanCmd(m.scanner, scanOptionsFromModel(m))

	case copyFinishedMsg:
		if msg.Err != nil {
			m.statusMsg = fmt.Sprintf("Copy failed: %s", msg.Err.Error())
		} else {
			m.statusMsg = fmt.Sprintf("Copied: %s", truncate(msg.Value, 60))
		}
		m.statusMsgAt = time.Now()
		return m, clearStatusCmd(statusVisible)

	case killFinishedMsg:
		if msg.Err != nil {
			m.statusMsg = fmt.Sprintf("Kill PID %d failed: %s", msg.PID, msg.Err.Error())
		} else {
			m.statusMsg = fmt.Sprintf("Signal sent to PID %d", msg.PID)
		}
		m.statusMsgAt = time.Now()
		m.loading = true
		return m, tea.Batch(clearStatusCmd(statusVisible), scanCmd(m.scanner, scanOptionsFromModel(m)))

	case statusClearMsg:
		if time.Since(m.statusMsgAt) >= statusVisible {
			m.statusMsg = ""
		}
		return m, nil

	case tea.KeyMsg:
		return updateKey(m, msg)

	case tea.MouseMsg:
		return updateMouse(m, msg)
	}
	return m, nil
}

const (
	// Row 0 is the panel's top border and row 1 the column header, so the first
	// data row lands on screen row 2.
	tableBodyTopY  = 2
	doubleClickGap = 400 * time.Millisecond
)

func updateMouse(m Model, msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.confirmKill {
		return updateConfirmMouse(m, msg)
	}
	if m.helpMode {
		return updateHelpMouse(m, msg)
	}
	if m.detailMode {
		return updateDetailMouse(m, msg)
	}
	if m.searchMode || m.procMode {
		return m, nil
	}
	if msg.Action != tea.MouseActionPress {
		return m, nil
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if m.selectedIndex > 0 {
			m.selectedIndex--
		}
		return m, nil
	case tea.MouseButtonWheelDown:
		if m.selectedIndex < len(m.filtered)-1 {
			m.selectedIndex++
		}
		return m, nil
	case tea.MouseButtonLeft:
		// The border tabs are buttons: clicking one presses the shortcut it
		// advertises, so mouse and keyboard share a single implementation.
		if id := m.frameTabAt(msg.X, msg.Y); id != "" {
			return updateKey(m, tabKeyMsg(id))
		}
		if msg.Y == tableHeaderY {
			if field, ok := m.headerFieldAt(msg.X); ok {
				return m.sortByField(field), nil
			}
			return m, nil
		}
		idx, ok := rowAtY(m, msg.Y)
		if !ok {
			return m, nil
		}
		now := time.Now()
		isDouble := idx == m.lastClickIdx && now.Sub(m.lastClickAt) < doubleClickGap
		m.selectedIndex = idx
		m.lastClickAt = now
		m.lastClickIdx = idx
		if isDouble {
			m.detailMode = true
			m.detailIndex = 0
		}
		return m, nil
	}
	return m, nil
}

// frameTabAt returns the shortcut of the border tab covering a screen cell.
func (m Model) frameTabAt(x, y int) string {
	switch y {
	case 0:
		left, right := m.topFrameTabs()
		return hitTab(m.frameHits(left, right), x)
	case m.height - 1:
		left, right := m.bottomFrameTabs()
		return hitTab(m.frameHits(left, right), x)
	}
	return ""
}

// tabKeyMsg turns a tab's shortcut id back into the key message updateKey
// expects.
func tabKeyMsg(id string) tea.KeyMsg {
	if id == "enter" {
		return tea.KeyMsg{Type: tea.KeyEnter}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(id)}
}

// updateHelpMouse scrolls the help modal; a click dismisses it, matching the
// "any key closes" hint.
func updateHelpMouse(m Model, msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action != tea.MouseActionPress {
		return m, nil
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if m.helpOffset > 0 {
			m.helpOffset--
		}
	case tea.MouseButtonWheelDown:
		m.helpOffset++
	case tea.MouseButtonLeft:
		m.helpMode = false
		m.helpOffset = 0
	}
	return m, nil
}

// updateConfirmMouse cancels the kill when the click lands outside the dialog.
// Cancelling is the safe reading of a stray click; there is nothing inside the
// box to hit.
func updateConfirmMouse(m Model, msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	modal := clampBlock(m.renderConfirm(), m.width, m.height)
	if x, y, w, h := m.modalRect(modal); msg.X < x || msg.X >= x+w || msg.Y < y || msg.Y >= y+h {
		m.confirmKill = false
	}
	return m, nil
}

// updateDetailMouse lets the wheel walk through the fields of the open detail
// modal instead of scrolling the list hidden behind it. A click selects the
// field under the cursor, or closes the modal when it lands outside.
func updateDetailMouse(m Model, msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action != tea.MouseActionPress {
		return m, nil
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if m.detailIndex > 0 {
			m.detailIndex--
		}
	case tea.MouseButtonWheelDown:
		if m.detailIndex < detailFieldCount-1 {
			m.detailIndex++
		}
	case tea.MouseButtonLeft:
		entry, ok := currentEntry(m)
		if !ok {
			m.detailMode = false
			return m, nil
		}
		modal := clampBlock(m.renderDetail(), m.width, m.height)
		x, y, w, h := m.modalRect(modal)
		if msg.X < x || msg.X >= x+w || msg.Y < y || msg.Y >= y+h {
			m.detailMode = false
			m.detailIndex = 0
			return m, nil
		}
		if field, ok := m.detailFieldAt(entry, msg.Y-y); ok {
			m.detailIndex = field
		}
	}
	return m, nil
}

func rowAtY(m Model, y int) (int, bool) {
	if y < tableBodyTopY {
		return 0, false
	}
	start, end := m.viewport()
	idx := start + (y - tableBodyTopY)
	if idx < start || idx >= end {
		return 0, false
	}
	return idx, true
}

func updateKey(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.searchMode {
		return updateSearch(m, msg)
	}
	if m.procMode {
		return updateProcFilter(m, msg)
	}
	if m.helpMode {
		return updateHelp(m, msg)
	}
	if m.confirmKill {
		return updateConfirm(m, msg)
	}
	if m.detailMode {
		return updateDetail(m, msg)
	}
	return updateList(m, msg)
}

func updateSearch(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.searchMode = false
		m.input.Blur()
		return m, nil
	case "enter":
		m.searchMode = false
		m.input.Blur()
		m.query = m.input.Value()
		applyFiltersAndSort(&m)
		clampSelection(&m)
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.query = m.input.Value()
	applyFiltersAndSort(&m)
	clampSelection(&m)
	return m, cmd
}

// updateProcFilter edits the process-name filter live, btop style: enter keeps
// it, esc abandons it and restores the list.
func updateProcFilter(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.procMode = false
		m.procInput.Blur()
		m.procInput.SetValue("")
		m.procFilter = ""
		applyFiltersAndSort(&m)
		clampSelection(&m)
		return m, nil
	case "enter":
		m.procMode = false
		m.procInput.Blur()
		m.procFilter = m.procInput.Value()
		applyFiltersAndSort(&m)
		clampSelection(&m)
		return m, nil
	}
	var cmd tea.Cmd
	m.procInput, cmd = m.procInput.Update(msg)
	m.procFilter = m.procInput.Value()
	applyFiltersAndSort(&m)
	clampSelection(&m)
	return m, cmd
}

// updateHelp scrolls the help modal; any other key dismisses it.
func updateHelp(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		m.helpOffset--
	case "down", "j":
		m.helpOffset++
	case "pgup":
		m.helpOffset -= 5
	case "pgdown":
		m.helpOffset += 5
	default:
		m.helpMode = false
		m.helpOffset = 0
		return m, nil
	}
	if m.helpOffset < 0 {
		m.helpOffset = 0
	}
	return m, nil
}

func updateConfirm(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		m.confirmKill = false
		entry, ok := currentEntry(m)
		if !ok {
			return m, nil
		}
		return m, killCmd(entry.PID, m.killSignal)
	case "n", "N", "esc":
		m.confirmKill = false
		return m, nil
	}
	return m, nil
}

func updateDetail(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	entry, ok := currentEntry(m)
	if !ok {
		m.detailMode = false
		return m, nil
	}
	switch msg.String() {
	case "esc", "d", "enter":
		m.detailMode = false
		m.detailIndex = 0
		return m, nil
	case "j", "down":
		if m.detailIndex < detailFieldCount-1 {
			m.detailIndex++
		}
		return m, nil
	case "k", "up":
		if m.detailIndex > 0 {
			m.detailIndex--
		}
		return m, nil
	case "c":
		return m, copyCmd(detailFieldValue(entry, m.detailIndex))
	case "y":
		return m, copyCmd(detailAllText(entry))
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func updateList(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up":
		if m.selectedIndex > 0 {
			m.selectedIndex--
		}
		return m, nil
	case "down", "j":
		if m.selectedIndex < len(m.filtered)-1 {
			m.selectedIndex++
		}
		return m, nil
	case "pgup":
		page := pageSize(m)
		m.selectedIndex -= page
		if m.selectedIndex < 0 {
			m.selectedIndex = 0
		}
		return m, nil
	case "pgdown":
		page := pageSize(m)
		m.selectedIndex += page
		if m.selectedIndex > len(m.filtered)-1 {
			m.selectedIndex = len(m.filtered) - 1
		}
		if m.selectedIndex < 0 {
			m.selectedIndex = 0
		}
		return m, nil
	case "home":
		m.selectedIndex = 0
		return m, nil
	case "end":
		m.selectedIndex = len(m.filtered) - 1
		if m.selectedIndex < 0 {
			m.selectedIndex = 0
		}
		return m, nil
	case "/":
		m.searchMode = true
		m.input.Focus()
		m.input.SetValue(m.query)
		m.input.CursorEnd()
		return m, nil
	case "f":
		m.procMode = true
		m.procInput.Focus()
		m.procInput.SetValue(m.procFilter)
		m.procInput.CursorEnd()
		return m, nil
	case "esc":
		if m.query != "" || m.procFilter != "" {
			m.query = ""
			m.input.SetValue("")
			m.procFilter = ""
			m.procInput.SetValue("")
			applyFiltersAndSort(&m)
			clampSelection(&m)
		}
		return m, nil
	case "r":
		m.loading = true
		return m, scanCmd(m.scanner, scanOptionsFromModel(m))
	case "a":
		if m.filterMode == filter.ModeListening {
			m.filterMode = filter.ModeAll
		} else {
			m.filterMode = filter.ModeListening
		}
		m.loading = true
		return m, scanCmd(m.scanner, scanOptionsFromModel(m))
	case "t":
		if m.protocol == filter.ProtoTCP {
			m.protocol = filter.ProtoAll
		} else {
			m.protocol = filter.ProtoTCP
		}
		applyFiltersAndSort(&m)
		clampSelection(&m)
		return m, nil
	case "u":
		if m.protocol == filter.ProtoUDP {
			m.protocol = filter.ProtoAll
		} else {
			m.protocol = filter.ProtoUDP
		}
		applyFiltersAndSort(&m)
		clampSelection(&m)
		return m, nil
	case "e":
		if m.exposure == filter.ExposureExternal {
			m.exposure = filter.ExposureAny
		} else {
			m.exposure = filter.ExposureExternal
		}
		applyFiltersAndSort(&m)
		clampSelection(&m)
		return m, nil
	case "l":
		if m.exposure == filter.ExposureLocalhost {
			m.exposure = filter.ExposureAny
		} else {
			m.exposure = filter.ExposureLocalhost
		}
		applyFiltersAndSort(&m)
		clampSelection(&m)
		return m, nil
	case "s":
		m.sortField = nextSortField(m.sortField)
		applyFiltersAndSort(&m)
		return m, nil
	case "S":
		m.sortDesc = !m.sortDesc
		applyFiltersAndSort(&m)
		return m, nil
	case "d", "enter":
		if len(m.filtered) > 0 {
			m.detailMode = true
			m.detailIndex = 0
		}
		return m, nil
	case "c":
		entry, ok := currentEntry(m)
		if !ok {
			return m, nil
		}
		return m, copyCmd(entry.Summary())
	case "p":
		entry, ok := currentEntry(m)
		if !ok {
			return m, nil
		}
		return m, copyCmd(fmt.Sprintf("%d", entry.PID))
	case "o":
		entry, ok := currentEntry(m)
		if !ok {
			return m, nil
		}
		return m, copyCmd(fmt.Sprintf("%d", entry.LocalPort))
	case "w":
		entry, ok := currentEntry(m)
		if !ok {
			return m, nil
		}
		return m, copyCmd(entry.WorkingDir)
	case "x":
		entry, ok := currentEntry(m)
		if !ok {
			return m, nil
		}
		return m, copyCmd(entry.ExecutablePath)
	case "k":
		entry, ok := currentEntry(m)
		if !ok {
			return m, nil
		}
		if m.config.ConfirmKill {
			m.confirmKill = true
			return m, nil
		}
		return m, killCmd(entry.PID, m.killSignal)
	case "?":
		m.helpMode = true
		return m, nil
	}
	return m, nil
}

func currentEntry(m Model) (pscope.PortEntry, bool) {
	if len(m.filtered) == 0 {
		return pscope.PortEntry{}, false
	}
	if m.selectedIndex < 0 || m.selectedIndex >= len(m.filtered) {
		return pscope.PortEntry{}, false
	}
	return m.filtered[m.selectedIndex], true
}

func clampSelection(m *Model) {
	if len(m.filtered) == 0 {
		m.selectedIndex = 0
		return
	}
	if m.selectedIndex < 0 {
		m.selectedIndex = 0
	}
	if m.selectedIndex >= len(m.filtered) {
		m.selectedIndex = len(m.filtered) - 1
	}
}

func applyFiltersAndSort(m *Model) {
	opts := filter.Options{
		Query:       m.query,
		Process:     m.procFilter,
		Mode:        m.filterMode,
		Protocol:    m.protocol,
		Exposure:    m.exposure,
		OnlyCommon:  m.onlyCommon,
		CommonPorts: m.commonPorts,
		Port:        m.initialPort,
		PID:         m.initialPID,
	}
	out := filter.Apply(m.entries, opts)
	filter.Sort(out, m.sortField, m.sortDesc)
	m.filtered = out
}

func scanOptionsFromModel(m Model) scanner.ScanOptions {
	return scanner.ScanOptions{
		IncludeTCP:       m.protocol != filter.ProtoUDP,
		IncludeUDP:       m.protocol != filter.ProtoTCP,
		IncludeListening: m.filterMode == filter.ModeListening,
		IncludeAllStates: m.filterMode == filter.ModeAll,
		ResolveProcess:   true,
		ResolveCWD:       true,
		Timeout:          2 * time.Second,
	}
}

func nextSortField(f filter.SortField) filter.SortField {
	order := []filter.SortField{
		filter.SortPort,
		filter.SortPID,
		filter.SortProcess,
		filter.SortProto,
		filter.SortAddress,
		filter.SortUser,
		filter.SortState,
	}
	for i, v := range order {
		if v == f {
			return order[(i+1)%len(order)]
		}
	}
	return filter.SortPort
}

func pageSize(m Model) int {
	return m.rowsAvailable()
}

func truncate(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

const detailFieldCount = 12

func detailFieldValue(e pscope.PortEntry, idx int) string {
	fields := detailFields(e)
	if idx < 0 || idx >= len(fields) {
		return ""
	}
	return fields[idx].Value
}

type detailField struct {
	Label string
	Value string
}

func detailFields(e pscope.PortEntry) []detailField {
	cmd := ""
	if len(e.CommandLine) > 0 {
		cmd = joinCmd(e.CommandLine)
	}
	started := ""
	if !e.StartTime.IsZero() {
		started = e.StartTime.Format("2006-01-02 15:04:05")
	}
	exposure := "Localhost only"
	if e.IsExternal {
		exposure = "External"
	}
	return []detailField{
		{"Port", fmt.Sprintf("%d", e.LocalPort)},
		{"Protocol", string(e.Protocol)},
		{"State", string(e.State)},
		{"Address", e.LocalAddress},
		{"PID", fmt.Sprintf("%d", e.PID)},
		{"Process", e.ProcessName},
		{"User", e.User},
		{"Executable", e.ExecutablePath},
		{"Working Dir", e.WorkingDir},
		{"Command", cmd},
		{"Started", started},
		{"Exposure", exposure},
	}
}

func detailAllText(e pscope.PortEntry) string {
	fields := detailFields(e)
	var b []byte
	for _, f := range fields {
		b = append(b, f.Label...)
		b = append(b, ':', ' ')
		b = append(b, f.Value...)
		b = append(b, '\n')
	}
	return string(b)
}

func joinCmd(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " "
		}
		out += p
	}
	return out
}
