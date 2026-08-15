package app

import (
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/tbxark/portscope/internal/config"
	"github.com/tbxark/portscope/internal/filter"
	"github.com/tbxark/portscope/internal/kill"
	"github.com/tbxark/portscope/internal/scanner"
	"github.com/tbxark/portscope/pkg/portscope"
)

type Options struct {
	Config       config.Config
	Scanner      scanner.Scanner
	InitialQuery string
	Port         int
	PID          int
	Listen       bool
	AllStates    bool
	Proto        string
	OnlyExternal bool
	OnlyLocal    bool
	OnlyCommon   bool
	SortField    filter.SortField
	SortDesc     bool
	Watch        time.Duration
	KillSignal   os.Signal
}

type Model struct {
	width, height int

	entries       []portscope.PortEntry
	filtered      []portscope.PortEntry
	selectedIndex int
	offset        int

	query       string
	queryBuffer string

	// procFilter narrows the list by process name, driven by the "f" key.
	procFilter string

	searchMode  bool
	procMode    bool
	detailMode  bool
	helpMode    bool
	confirmKill bool

	detailIndex int
	helpOffset  int

	filterMode filter.Mode
	protocol   filter.ProtocolFilter
	exposure   filter.Exposure
	onlyCommon bool

	sortField filter.SortField
	sortDesc  bool

	loading      bool
	lastScanAt   time.Time
	scanDuration time.Duration
	warnings     []string
	errors       []portscope.ScanError
	err          error

	config config.Config
	keys   KeyMap
	theme  Theme

	scanner     scanner.Scanner
	commonPorts map[int]bool
	killSignal  os.Signal

	initialQuery string
	initialPort  int
	initialPID   int

	watchInterval time.Duration

	statusMsg   string
	statusMsgAt time.Time

	input     textinput.Model
	procInput textinput.Model

	lastClickAt  time.Time
	lastClickIdx int
}

func New(opts Options) Model {
	cfg := opts.Config
	if cfg.RefreshInterval == 0 && cfg.DefaultMode == "" {
		cfg = config.Default()
	}

	mode := filter.ModeListening
	if strings.EqualFold(cfg.DefaultMode, "all") {
		mode = filter.ModeAll
	}
	if opts.Listen {
		mode = filter.ModeListening
	}
	if opts.AllStates {
		mode = filter.ModeAll
	}

	proto := filter.ProtoAll
	switch strings.ToLower(opts.Proto) {
	case "tcp":
		proto = filter.ProtoTCP
	case "udp":
		proto = filter.ProtoUDP
	}

	exposure := filter.ExposureAny
	if opts.OnlyExternal {
		exposure = filter.ExposureExternal
	} else if opts.OnlyLocal {
		exposure = filter.ExposureLocalhost
	}

	sortField := opts.SortField
	if sortField == 0 && cfg.DefaultSort != "" {
		if f, err := filter.ParseSortField(cfg.DefaultSort); err == nil {
			sortField = f
		}
	}
	sortDesc := opts.SortDesc || cfg.DefaultDesc

	sig := opts.KillSignal
	if sig == nil {
		sig = defaultKillSignal(cfg)
	}

	s := opts.Scanner
	if s == nil {
		s = scanner.NewScanner()
	}

	// Both inputs are edited inline in the panel border, so they carry no
	// prompt or placeholder of their own.
	ti := textinput.New()
	ti.CharLimit = 256
	ti.Prompt = ""
	if opts.InitialQuery != "" {
		ti.SetValue(opts.InitialQuery)
	}

	// btop-style process filter, edited inline in the top border.
	pi := textinput.New()
	pi.CharLimit = 64
	pi.Prompt = ""

	m := Model{
		entries:       nil,
		filtered:      nil,
		selectedIndex: 0,
		offset:        0,
		query:         opts.InitialQuery,
		queryBuffer:   opts.InitialQuery,
		filterMode:    mode,
		protocol:      proto,
		exposure:      exposure,
		onlyCommon:    opts.OnlyCommon,
		sortField:     sortField,
		sortDesc:      sortDesc,
		loading:       true,
		config:        cfg,
		keys:          DefaultKeyMap(),
		theme:         DefaultTheme(cfg.Theme.Border),
		scanner:       s,
		commonPorts:   filter.CommonPortsSet(cfg.CommonPorts),
		killSignal:    sig,
		initialQuery:  opts.InitialQuery,
		initialPort:   opts.Port,
		initialPID:    opts.PID,
		watchInterval: opts.Watch,
		input:         ti,
		procInput:     pi,
	}
	return m
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{scanCmd(m.scanner, scanOptionsFromModel(m))}
	if m.watchInterval > 0 {
		cmds = append(cmds, tickCmd(m.watchInterval))
	}
	return tea.Batch(cmds...)
}

func defaultKillSignal(cfg config.Config) os.Signal {
	if cfg.KillSignal == "" {
		return kill.DefaultSignal()
	}
	if sig, err := kill.Signal(cfg.KillSignal); err == nil {
		return sig
	}
	return kill.DefaultSignal()
}
