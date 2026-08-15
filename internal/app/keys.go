package app

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Quit           key.Binding
	Up             key.Binding
	Down           key.Binding
	PageUp         key.Binding
	PageDown       key.Binding
	Home           key.Binding
	End            key.Binding
	Search         key.Binding
	ProcFilter     key.Binding
	Esc            key.Binding
	Refresh        key.Binding
	ToggleAll      key.Binding
	FilterTCP      key.Binding
	FilterUDP      key.Binding
	OnlyExternal   key.Binding
	OnlyLocalhost  key.Binding
	CycleSort      key.Binding
	ToggleDesc     key.Binding
	Details        key.Binding
	CopyRow        key.Binding
	CopyPID        key.Binding
	CopyPort       key.Binding
	CopyWorkingDir key.Binding
	CopyExecutable key.Binding
	Kill           key.Binding
	Help           key.Binding
	Confirm        key.Binding
	Cancel         key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		Up: key.NewBinding(
			key.WithKeys("up"),
			key.WithHelp("↑/k", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup"),
			key.WithHelp("pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown"),
			key.WithHelp("pgdn", "page down"),
		),
		Home: key.NewBinding(
			key.WithKeys("home"),
			key.WithHelp("home", "first"),
		),
		End: key.NewBinding(
			key.WithKeys("end"),
			key.WithHelp("end", "last"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search"),
		),
		ProcFilter: key.NewBinding(
			key.WithKeys("f"),
			key.WithHelp("f", "filter by process"),
		),
		Esc: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "refresh"),
		),
		ToggleAll: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "toggle all/listening"),
		),
		FilterTCP: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "TCP filter"),
		),
		FilterUDP: key.NewBinding(
			key.WithKeys("u"),
			key.WithHelp("u", "UDP filter"),
		),
		OnlyExternal: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "external only"),
		),
		OnlyLocalhost: key.NewBinding(
			key.WithKeys("l"),
			key.WithHelp("l", "localhost only"),
		),
		CycleSort: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "cycle sort"),
		),
		ToggleDesc: key.NewBinding(
			key.WithKeys("S"),
			key.WithHelp("S", "toggle asc/desc"),
		),
		Details: key.NewBinding(
			key.WithKeys("d", "enter"),
			key.WithHelp("d/enter", "details"),
		),
		CopyRow: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "copy row"),
		),
		CopyPID: key.NewBinding(
			key.WithKeys("p"),
			key.WithHelp("p", "copy PID"),
		),
		CopyPort: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "copy port"),
		),
		CopyWorkingDir: key.NewBinding(
			key.WithKeys("w"),
			key.WithHelp("w", "copy working dir"),
		),
		CopyExecutable: key.NewBinding(
			key.WithKeys("x"),
			key.WithHelp("x", "copy executable"),
		),
		Kill: key.NewBinding(
			key.WithKeys("k"),
			key.WithHelp("k", "kill"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		Confirm: key.NewBinding(
			key.WithKeys("y"),
			key.WithHelp("y", "yes"),
		),
		Cancel: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "no"),
		),
	}
}
