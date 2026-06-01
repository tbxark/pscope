package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/tbxark/portscope/internal/app"
	"github.com/tbxark/portscope/internal/config"
	"github.com/tbxark/portscope/internal/filter"
	"github.com/tbxark/portscope/internal/kill"
	"github.com/tbxark/portscope/internal/scanner"
	"github.com/tbxark/portscope/pkg/portscope"
)

var version = "dev"

type flags struct {
	listen       bool
	all          bool
	port         int
	pid          int
	query        string
	proto        string
	external     bool
	local        bool
	common       bool
	json         bool
	noTUI        bool
	watch        time.Duration
	sort         string
	desc         bool
	killSignal   string
	showVersion  bool
}

func newRootCmd() *cobra.Command {
	f := &flags{}
	cmd := &cobra.Command{
		Use:           "portscope",
		Short:         "TUI for inspecting local port usage",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: false,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, f)
		},
	}

	cmd.Flags().BoolVarP(&f.listen, "listen", "l", false, "Only show listening ports")
	cmd.Flags().BoolVarP(&f.all, "all", "a", false, "Show listening and established connections")
	cmd.Flags().IntVarP(&f.port, "port", "p", 0, "Filter by port")
	cmd.Flags().IntVar(&f.pid, "pid", 0, "Filter by PID")
	cmd.Flags().StringVarP(&f.query, "filter", "q", "", "Initial search query")
	cmd.Flags().StringVar(&f.proto, "proto", "", "Filter by protocol (tcp|udp)")
	cmd.Flags().BoolVar(&f.external, "external", false, "Only show externally reachable listeners")
	cmd.Flags().BoolVar(&f.local, "local", false, "Only show loopback listeners")
	cmd.Flags().BoolVar(&f.common, "common", false, "Only show common development ports")
	cmd.Flags().BoolVar(&f.json, "json", false, "Print JSON and exit")
	cmd.Flags().BoolVar(&f.noTUI, "no-tui", false, "Print table and exit")
	cmd.Flags().DurationVar(&f.watch, "watch", 0, "Auto refresh interval, e.g. 1s, 2s, 5s")
	cmd.Flags().StringVar(&f.sort, "sort", "", "Sort by port, pid, process, proto, address, user, state")
	cmd.Flags().BoolVar(&f.desc, "desc", false, "Descending sort")
	cmd.Flags().StringVar(&f.killSignal, "kill-signal", "TERM", "Default signal for kill action")
	cmd.Flags().BoolVarP(&f.showVersion, "version", "v", false, "Show version")

	return cmd
}

func run(cmd *cobra.Command, f *flags) error {
	if f.showVersion {
		fmt.Fprintf(cmd.OutOrStdout(), "portscope %s\n", version)
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to load config: %v\n", err)
		cfg = config.Default()
	}

	effectiveListen, effectiveAll, includeTCP, includeUDP := effectiveScanOptions(f.listen, f.all, f.proto)

	if !f.listen && !f.all {
		if strings.EqualFold(cfg.DefaultMode, "all") {
			effectiveListen = false
			effectiveAll = true
		} else {
			effectiveListen = true
			effectiveAll = false
		}
	}

	sigName := strings.TrimSpace(f.killSignal)
	if sigName == "" {
		sigName = cfg.KillSignal
	}
	var killSig = kill.DefaultSignal()
	if sigName != "" {
		s, err := kill.Signal(sigName)
		if err != nil {
			return err
		}
		killSig = s
	}

	var sortField filter.SortField
	switch {
	case strings.TrimSpace(f.sort) != "":
		sf, err := filter.ParseSortField(f.sort)
		if err != nil {
			return fmt.Errorf("invalid --sort: %w", err)
		}
		sortField = sf
	case strings.TrimSpace(cfg.DefaultSort) != "":
		sf, err := filter.ParseSortField(cfg.DefaultSort)
		if err != nil {
			sortField = filter.SortPort
		} else {
			sortField = sf
		}
	default:
		sortField = filter.SortPort
	}

	sortDesc := f.desc
	if !cmd.Flags().Changed("desc") {
		sortDesc = cfg.DefaultDesc
	}

	sc := scanner.NewScanner()
	scanOpts := scanner.ScanOptions{
		IncludeTCP:       includeTCP,
		IncludeUDP:       includeUDP,
		IncludeListening: effectiveListen,
		IncludeAllStates: effectiveAll,
		ResolveProcess:   true,
		ResolveCWD:       true,
		Timeout:          2 * time.Second,
	}

	filterOpts := buildFilterOptions(f, cfg, effectiveListen, effectiveAll)

	if f.json {
		ctx, cancel := context.WithTimeout(context.Background(), scanOpts.Timeout+time.Second)
		defer cancel()
		result, err := sc.Scan(ctx, scanOpts)
		if err != nil {
			return err
		}
		entries := filter.Apply(result.Entries, filterOpts)
		filter.Sort(entries, sortField, sortDesc)
		result.Entries = entries
		if result.ScannedAt.IsZero() {
			result.ScannedAt = time.Now()
		}
		result.DurationMS = result.Duration.Milliseconds()
		if result.Warnings == nil {
			result.Warnings = []string{}
		}
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		return enc.Encode(result)
	}

	if f.noTUI {
		ctx, cancel := context.WithTimeout(context.Background(), scanOpts.Timeout+time.Second)
		defer cancel()
		result, err := sc.Scan(ctx, scanOpts)
		if err != nil {
			return err
		}
		entries := filter.Apply(result.Entries, filterOpts)
		filter.Sort(entries, sortField, sortDesc)
		renderTable(cmd.OutOrStdout(), entries)
		for _, w := range result.Warnings {
			fmt.Fprintln(os.Stderr, "warning:", w)
		}
		return nil
	}

	return app.Run(app.Options{
		Config:       cfg,
		Scanner:      sc,
		InitialQuery: f.query,
		Port:         f.port,
		PID:          f.pid,
		Listen:       effectiveListen && !effectiveAll,
		AllStates:    effectiveAll,
		Proto:        f.proto,
		OnlyExternal: f.external,
		OnlyLocal:    f.local,
		OnlyCommon:   f.common,
		SortField:    sortField,
		SortDesc:     sortDesc,
		Watch:        f.watch,
		KillSignal:   killSig,
	})
}

func effectiveScanOptions(listen, all bool, proto string) (modeListen, modeAll, includeTCP, includeUDP bool) {
	switch strings.ToLower(strings.TrimSpace(proto)) {
	case "tcp":
		includeTCP = true
		includeUDP = false
	case "udp":
		includeTCP = false
		includeUDP = true
	default:
		includeTCP = true
		includeUDP = true
	}

	switch {
	case all:
		modeListen = false
		modeAll = true
	case listen:
		modeListen = true
		modeAll = false
	default:
		modeListen = true
		modeAll = false
	}
	return
}

func buildFilterOptions(f *flags, cfg config.Config, effectiveListen, effectiveAll bool) filter.Options {
	mode := filter.ModeListening
	if effectiveAll {
		mode = filter.ModeAll
	}

	proto := filter.ProtoAll
	switch strings.ToLower(strings.TrimSpace(f.proto)) {
	case "tcp":
		proto = filter.ProtoTCP
	case "udp":
		proto = filter.ProtoUDP
	}

	exposure := filter.ExposureAny
	if f.external {
		exposure = filter.ExposureExternal
	} else if f.local {
		exposure = filter.ExposureLocalhost
	}

	return filter.Options{
		Query:       f.query,
		Mode:        mode,
		Protocol:    proto,
		Exposure:    exposure,
		OnlyCommon:  f.common,
		CommonPorts: filter.CommonPortsSet(cfg.CommonPorts),
		Port:        f.port,
		PID:         f.pid,
	}
}

func renderTable(w io.Writer, entries []portscope.PortEntry) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PORT\tPROTO\tSTATE\tPID\tPROCESS\tUSER\tADDRESS\tDIR")
	for _, e := range entries {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%d\t%s\t%s\t%s\t%s\n",
			e.LocalPort,
			strings.ToUpper(string(e.Protocol)),
			string(e.State),
			e.PID,
			e.ProcessName,
			e.User,
			e.LocalAddress,
			e.WorkingDir,
		)
	}
	tw.Flush()
}

func main() {
	cmd := newRootCmd()
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
