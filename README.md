# PortScope

A fast, keyboard-first TUI for inspecting local port usage, owning processes, and working directories.

PortScope is built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea). It shows what's listening on your machine, which process owns each port, where that process lives, and lets you search, sort, filter, copy, and safely terminate processes — all from the terminal.

## Features

- Listening and established TCP/UDP connections at a glance
- Process name, PID, user, executable path, and working directory per port
- btop-style panel: the title, active filters, view settings, and key hints all live in the border, so no screen row is spent on chrome
- Live filter by process name with `f`, edited inline in the border
- Live search across port, process, PID, user, address, path, and command line with `/`
- Sort by port, PID, process, protocol, address, user, or state
- Quick filters: listening only, TCP/UDP, external vs. localhost, common dev ports
- Detail popup with per-field copy, opened over the list instead of replacing it
- Safe `kill` with confirmation and configurable signal (defaults to `SIGTERM`)
- Mouse support: click to select, double-click to open details, scroll wheel to navigate
- Colour-coded table with a scrollbar, so protocol, state, and exposure read at a glance
- Long paths stay readable: the popup wraps them in full, the table elides their middle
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

## Interface

The list is drawn as one panel whose borders carry the interface, btop style:

```
╭─┐portscope┌─┐f filter┌─┐/ search┌─┐a listening┌─┐s port↑┌───┐tcp 27  udp 7  listen 34┌─┐01:03:23┌─╮
│ PORT      PROTO   STATE    PROCESS       PID     ADDRESS     USER     DIRECTORY                 ↑│
│ 3722      UDP     UNKNOWN  rapportd      655     0.0.0.0     tbxark   /                         ┃│
│ 5432      TCP     LISTEN   postgres      812     127.0.0.1   postgres /usr/local/var/postgres   ┃│
╰─┘↑↓ select└─┘↵ info└─┘c copy└─┘k kill└─┘r refresh└─┘? help└─┘q quit└──────────────────────┘1/34└─╯
```

The top border shows the panel name, the two filters, and the current view settings; the bottom border shows the available actions and your position in the list. Each label highlights the key that drives it. Labels are dropped from the middle outwards as the terminal narrows, so the panel name and the position counter survive longest.

Pressing `f` turns the filter label into an inline editor (`┐f postgres_ ↵┌`) that narrows the list by process name as you type. `Enter` keeps the filter, `Esc` abandons it. `/` works the same way but searches every field.

### `f` vs `/`

Both are live substring matches; they differ only in how much they look at, and they combine with AND.

| | Matches against |
|---|---|
| `f` | Process name only |
| `/` | Port, process name, PID, user, address, working directory, executable path, command line |

`f` is the precise one. `/ node` also matches every process whose working directory happens to contain `node_modules`, and `/ 3000` matches PID 13000 and any path containing `3000`; `f node` matches only processes actually named `node`. Use `/` to cast a wide net, `f` to pin down a program — or both at once: `f node` plus `/ 8080` gives you node processes on a port containing 8080.

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `↑` / `↓` / `j` / `k` | Move selection |
| `PgUp` / `PgDn` | Page up / down |
| `Home` / `End` | Jump to first / last |
| `f` | Filter by process name |
| `/` | Search every field |
| `Esc` | Clear filters / Back |
| `r` | Refresh |
| `a` | Toggle listening / all |
| `t` | Toggle TCP filter |
| `u` | Toggle UDP filter |
| `e` | Only external |
| `l` | Only localhost |
| `s` | Cycle sort field |
| `S` | Toggle asc / desc |
| `d` / `Enter` | Open the detail popup (same keys close it) |
| `c` | Copy row summary |
| `p` | Copy PID |
| `o` | Copy port |
| `w` | Copy working directory |
| `x` | Copy executable path |
| `k` | Kill process (with confirmation) |
| `?` | Help |
| `q` / `Ctrl+C` | Quit |

Inside the detail popup, `↑`/`↓` walk the fields, `c` copies the selected field, `y` copies them all, and `Esc` closes. Values too long for one line wrap across several, indented under the value column; a value long enough to crowd out every other field (a big command line, say) is capped with an `…` — `c` still copies it in full.

In the table, where wrapping is not an option, long paths are elided in the middle rather than the tail, so `/Users/tbxark/Library/Containers/com.apple.WeChat` shows as `/Users/…/com.apple.WeChat` instead of losing the part that names the app. The help popup scrolls with `↑`/`↓` when the terminal is too short to show it in one go; any other key closes it.

### Mouse

- Single click: select row
- Double click: open the detail popup
- Scroll wheel: move selection, or move between fields while a popup is open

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
# rounded (default), normal, thick, or double — used for the popup frames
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
