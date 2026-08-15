package app

import "github.com/charmbracelet/lipgloss"

// Palette. Adaptive colours keep the UI legible on both light and dark
// terminal backgrounds.
var (
	colAccent = lipgloss.AdaptiveColor{Light: "25", Dark: "39"}
	// White reads well on both ends of the accent range and survives being
	// downgraded to a 16-colour palette.
	colOnAccnt = lipgloss.AdaptiveColor{Light: "231", Dark: "231"}
	colText    = lipgloss.AdaptiveColor{Light: "236", Dark: "252"}
	colStrong  = lipgloss.AdaptiveColor{Light: "232", Dark: "255"}
	colMuted   = lipgloss.AdaptiveColor{Light: "244", Dark: "245"}
	colFaint   = lipgloss.AdaptiveColor{Light: "250", Dark: "239"}
	colGreen   = lipgloss.AdaptiveColor{Light: "28", Dark: "78"}
	colYellow  = lipgloss.AdaptiveColor{Light: "130", Dark: "221"}
	colRed     = lipgloss.AdaptiveColor{Light: "160", Dark: "203"}
	colCyan    = lipgloss.AdaptiveColor{Light: "30", Dark: "80"}
	colMagenta = lipgloss.AdaptiveColor{Light: "90", Dark: "176"}
	colStripe  = lipgloss.AdaptiveColor{Light: "254", Dark: "236"}
	// Panel frame, kept quiet so the embedded labels carry the eye.
	colFrame = lipgloss.AdaptiveColor{Light: "247", Dark: "241"}
)

type Theme struct {
	Border lipgloss.Border

	// Chrome
	Badge       lipgloss.Style
	HeaderBar   lipgloss.Style
	StatLabel   lipgloss.Style
	StatValue   lipgloss.Style
	StatusBar   lipgloss.Style
	FilterLabel lipgloss.Style
	FilterValue lipgloss.Style
	Separator   lipgloss.Style
	Rule        lipgloss.Style

	// btop-style panel frame with labels embedded in the border
	Frame    lipgloss.Style
	FrameHot lipgloss.Style
	FrameTab lipgloss.Style
	FrameOn  lipgloss.Style

	// Table
	TableHeader lipgloss.Style
	Row         lipgloss.Style
	RowSelected lipgloss.Style
	Cursor      lipgloss.Style
	ScrollTrack lipgloss.Style
	ScrollThumb lipgloss.Style

	// Cell accents
	CellPort    lipgloss.Style
	CellProcess lipgloss.Style
	CellMuted   lipgloss.Style
	CellTCP     lipgloss.Style
	CellUDP     lipgloss.Style
	CellListen  lipgloss.Style
	CellActive  lipgloss.Style
	CellIdle    lipgloss.Style
	CellExposed lipgloss.Style

	// Modals
	Modal       lipgloss.Style
	ModalDanger lipgloss.Style
	ModalTitle  lipgloss.Style
	DetailKey   lipgloss.Style
	DetailValue lipgloss.Style
	Dimmed      lipgloss.Style

	// Misc
	Warning   lipgloss.Style
	Error     lipgloss.Style
	Loading   lipgloss.Style
	HelpKey   lipgloss.Style
	HelpDesc  lipgloss.Style
	Hint      lipgloss.Style
	Title     lipgloss.Style
	StatusOK  lipgloss.Style
	StatusErr lipgloss.Style
	Box       lipgloss.Style
}

func DefaultTheme(border string) Theme {
	var b lipgloss.Border
	switch border {
	case "normal":
		b = lipgloss.NormalBorder()
	case "thick":
		b = lipgloss.ThickBorder()
	case "double":
		b = lipgloss.DoubleBorder()
	default:
		b = lipgloss.RoundedBorder()
	}

	base := lipgloss.NewStyle()

	return Theme{
		Border: b,

		Badge: base.Bold(true).
			Foreground(colOnAccnt).
			Background(colAccent).
			Padding(0, 1),
		HeaderBar: base.Padding(0, 1),
		StatLabel: base.Foreground(colMuted),
		StatValue: base.Bold(true).Foreground(colText),
		StatusBar: base.Padding(0, 1),
		FilterLabel: base.Bold(true).
			Foreground(colGreen),
		FilterValue: base.Foreground(colText),
		Separator:   base.Foreground(colFaint),
		Rule:        base.Foreground(colFaint),

		Frame:    base.Foreground(colFrame),
		FrameHot: base.Bold(true).Foreground(colRed),
		FrameTab: base.Foreground(colText),
		FrameOn:  base.Bold(true).Foreground(colAccent),

		TableHeader: base.Bold(true).
			Foreground(colAccent).
			Background(colStripe),
		Row: base.Foreground(colText),
		RowSelected: base.Bold(true).
			Foreground(colOnAccnt).
			Background(colAccent),
		Cursor:      base.Foreground(colAccent),
		ScrollTrack: base.Foreground(colFaint),
		ScrollThumb: base.Foreground(colAccent),

		CellPort:    base.Bold(true).Foreground(colAccent),
		CellProcess: base.Foreground(colStrong),
		CellMuted:   base.Foreground(colMuted),
		CellTCP:     base.Foreground(colCyan),
		CellUDP:     base.Foreground(colMagenta),
		CellListen:  base.Foreground(colGreen),
		CellActive:  base.Foreground(colYellow),
		CellIdle:    base.Foreground(colMuted),
		CellExposed: base.Foreground(colYellow),

		Modal: base.Border(b).
			BorderForeground(colAccent).
			Padding(1, 2),
		ModalDanger: base.Border(b).
			BorderForeground(colRed).
			Padding(1, 2),
		ModalTitle:  base.Bold(true).Foreground(colAccent),
		DetailKey:   base.Foreground(colMuted),
		DetailValue: base.Foreground(colStrong),
		Dimmed:      base.Foreground(colFaint),

		Warning:   base.Foreground(colYellow),
		Error:     base.Bold(true).Foreground(colRed),
		Loading:   base.Italic(true).Foreground(colCyan),
		HelpKey:   base.Bold(true).Foreground(colAccent),
		HelpDesc:  base.Foreground(colMuted),
		Hint:      base.Foreground(colMuted),
		Title:     base.Bold(true).Foreground(colStrong),
		StatusOK:  base.Foreground(colGreen),
		StatusErr: base.Foreground(colRed),
		Box:       base.Border(b).BorderForeground(colFaint),
	}
}
