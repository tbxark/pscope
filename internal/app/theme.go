package app

import "github.com/charmbracelet/lipgloss"

type Theme struct {
	HeaderBar    lipgloss.Style
	StatusBar    lipgloss.Style
	Border       lipgloss.Border
	TableHeader  lipgloss.Style
	RowSelected  lipgloss.Style
	RowAlt       lipgloss.Style
	Row          lipgloss.Style
	Warning      lipgloss.Style
	Error        lipgloss.Style
	Loading      lipgloss.Style
	HelpKey      lipgloss.Style
	HelpDesc     lipgloss.Style
	DetailKey    lipgloss.Style
	DetailValue  lipgloss.Style
	Hint         lipgloss.Style
	Title        lipgloss.Style
	FilterLabel  lipgloss.Style
	Modal        lipgloss.Style
	StatusOK     lipgloss.Style
	StatusErr    lipgloss.Style
	Box          lipgloss.Style
}

func DefaultTheme(border string) Theme {
	var b lipgloss.Border
	switch border {
	case "normal":
		b = lipgloss.NormalBorder()
	default:
		b = lipgloss.RoundedBorder()
	}
	return Theme{
		HeaderBar: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("4")).
			Padding(0, 1),
		StatusBar: lipgloss.NewStyle().
			Foreground(lipgloss.Color("7")).
			Padding(0, 1),
		Border: b,
		TableHeader: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("11")).
			Underline(true),
		RowSelected: lipgloss.NewStyle().
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("6")),
		RowAlt: lipgloss.NewStyle().
			Foreground(lipgloss.Color("7")),
		Row: lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")),
		Warning: lipgloss.NewStyle().
			Foreground(lipgloss.Color("11")).
			Bold(true),
		Error: lipgloss.NewStyle().
			Foreground(lipgloss.Color("9")).
			Bold(true),
		Loading: lipgloss.NewStyle().
			Foreground(lipgloss.Color("14")).
			Italic(true),
		HelpKey: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("14")),
		HelpDesc: lipgloss.NewStyle().
			Foreground(lipgloss.Color("7")),
		DetailKey: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12")),
		DetailValue: lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")),
		Hint: lipgloss.NewStyle().
			Foreground(lipgloss.Color("8")).
			Italic(true),
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")),
		FilterLabel: lipgloss.NewStyle().
			Foreground(lipgloss.Color("10")).
			Bold(true),
		Modal: lipgloss.NewStyle().
			Border(b).
			BorderForeground(lipgloss.Color("11")).
			Padding(1, 2),
		StatusOK: lipgloss.NewStyle().
			Foreground(lipgloss.Color("10")),
		StatusErr: lipgloss.NewStyle().
			Foreground(lipgloss.Color("9")),
		Box: lipgloss.NewStyle().
			Border(b).
			BorderForeground(lipgloss.Color("8")),
	}
}
