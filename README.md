# PortScope

A fast, keyboard-first TUI for inspecting local port usage, owning processes, and working directories.

PortScope is built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea). It shows what's listening on your machine, which process owns each port, where that process lives, and lets you search, sort, filter, copy, and safely terminate processes — all from the terminal.

## Features

- Listening and established TCP/UDP connections at a glance
- Process name, PID, user, executable path, and working directory per port
- Live search across port, process, PID, user, address, path, and command line
- Sort by port, PID, process, protocol, address, user, or state
- Quick filters: listening only, TCP/UDP, external vs. localhost, common dev ports
- Detail view with per-field copy
- Safe `kill` with confirmation and configurable signal (defaults to `SIGTERM`)
- Mouse support: click to select, double-click to open details, scroll wheel to navigate
- Auto-refresh via `--watch`
- JSON output for scripting (`--json`)
- Plain table output for pipes (`--no-tui`)
- TOML config file

## Install

### From source

```sh
go install github.com/tbxark/portscope/cmd/portscope@latest
```

### Build locally

```sh
git clone https://github.com/tbxark/portscope.git
cd portscope
go build -o portscope ./cmd/portscope
```

## Usage

Launch the interactive TUI:

```sh
portscope
```

Show only listening ports:

```sh
portscope --listen
```

Filter by a specific port or PID:

```sh
portscope --port 3000
portscope --pid 12345
```

Pre-fill the search query:

```sh
portscope --filter java
```

Auto-refresh every 2 seconds:

```sh
portscope --watch 2s
```

Print JSON and exit:

```sh
portscope --json
```

Print a plain table and exit (good for piping into `grep`, `awk`, etc.):

```sh
portscope --no-tui --listen
```

## Flags

| Flag | Description |
|------|-------------|
| `-l, --listen` | Only show listening ports |
| `-a, --all` | Show listening and established connections |
| `-p, --port <port>` | Filter by port |
| `--pid <pid>` | Filter by PID |
| `-q, --filter <query>` | Initial search query |
| `--proto <tcp\|udp>` | Filter by protocol |
| `--external` | Only show externally reachable listeners |
| `--local` | Only show loopback listeners |
| `--common` | Only show common development ports |
| `--json` | Print JSON and exit |
| `--no-tui` | Print table and exit |
| `--watch <duration>` | Auto-refresh interval, e.g. `1s`, `2s`, `5s` |
| `--sort <field>` | Sort by `port`, `pid`, `process`, `proto`, `address`, `user`, `state` |
| `--desc` | Descending sort |
| `--kill-signal <sig>` | Default signal for kill action (default `TERM`) |
| `-h, --help` | Show help |
| `-v, --version` | Show version |

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `↑` / `↓` / `j` / `k` | Move selection |
| `PgUp` / `PgDn` | Page up / down |
| `Home` / `End` | Jump to first / last |
| `/` | Search |
| `Esc` | Exit search / Back |
| `r` | Refresh |
| `a` | Toggle listening / all |
| `t` | Toggle TCP filter |
| `u` | Toggle UDP filter |
| `e` | Only external |
| `l` | Only localhost |
| `s` | Cycle sort field |
| `S` | Toggle asc / desc |
| `d` / `Enter` | Open details |
| `c` | Copy row summary |
| `p` | Copy PID |
| `o` | Copy port |
| `w` | Copy working directory |
| `x` | Copy executable path |
| `k` | Kill process (with confirmation) |
| `?` | Help |
| `q` / `Ctrl+C` | Quit |

### Mouse

- Single click: select row
- Double click: open detail view
- Scroll wheel: move selection

## Configuration

PortScope reads an optional TOML config file from:

- macOS / Linux: `~/.config/portscope/config.toml`
- Windows: `%APPDATA%\portscope\config.toml`

Example:

```toml
refresh_interval = "2s"
default_mode = "listening"
default_sort = "port"
default_desc = false
show_established = false
confirm_kill = true
kill_signal = "TERM"
common_ports = [80, 443, 3000, 3001, 5000, 5173, 5432, 6379, 8000, 8080, 9200, 27017]

[columns]
port = true
proto = true
state = true
process = true
pid = true
address = true
user = true
directory = true
executable = false
command = false

[theme]
border = "rounded"
compact = false
```

## JSON Output

```json
{
  "scanned_at": "2026-06-01T12:30:11Z",
  "duration_ms": 42,
  "entries": [
    {
      "protocol": "tcp",
      "local_address": "127.0.0.1",
      "local_port": 50074,
      "state": "LISTEN",
      "pid": 73468,
      "process_name": "java",
      "user": "easy",
      "executable_path": "/path/to/java",
      "working_dir": "/Users/easy/.gradle/caches/...",
      "command_line": ["java", "-jar", "..."],
      "is_loopback": true,
      "is_external": false
    }
  ],
  "warnings": []
}
```

## Platform Support

| Platform | Status | Backend |
|----------|--------|---------|
| macOS | Supported | `lsof` |
| Linux | Supported | `ss` (with `/proc` for process details) |
| Windows | Not yet | — |

Some process details (such as working directories of processes owned by other users) may require elevated permissions. PortScope never prompts for `sudo` on its own — re-run with `sudo` if you need full visibility.

## Security Notes

- `kill` requires explicit confirmation by default.
- The default signal is `SIGTERM`, never `SIGKILL`.
- PortScope never invokes a shell. All external commands are run with argument arrays.
- PortScope does not run as root by default and will not escalate privileges.

## Architecture

```
cmd/portscope/        CLI entry (Cobra)
internal/app/         Bubble Tea model / update / view
internal/scanner/     Platform-specific port scanners and parsers
internal/filter/      Filtering and sorting
internal/config/      TOML config loading
internal/clipboard/   Cross-platform clipboard
internal/kill/        Signal mapping and process termination
pkg/portscope/        Public types
```

## Development

```sh
go build ./...
go vet ./...
go test ./...
```

## License

MIT. See [LICENSE](LICENSE).
