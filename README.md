# PScope

A keyboard-first TUI for inspecting local ports, owning processes, and working directories.

![PScope preview](preview.png)

Built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea). Search, sort, filter, copy, and safely kill processes from the terminal.

## Install

```sh
go install github.com/tbxark/pscope/cmd/pscope@latest
```

Or build locally:

```sh
git clone https://github.com/tbxark/pscope.git
cd pscope
go build -o pscope ./cmd/pscope
```

## Usage

```sh
pscope                      # interactive TUI
pscope --listen             # listening ports only
pscope --port 3000          # filter by port
pscope --pid 12345          # filter by PID
pscope --filter java        # pre-fill search
pscope --watch 2s           # auto-refresh
pscope --json               # JSON and exit
pscope --no-tui --listen    # plain table for pipes
```

## Flags

| Flag | Description |
|------|-------------|
| `-l, --listen` | Listening ports only |
| `-a, --all` | Listening and established |
| `-p, --port <port>` | Filter by port |
| `--pid <pid>` | Filter by PID |
| `-q, --filter <query>` | Initial search query |
| `--proto <tcp\|udp>` | Filter by protocol |
| `--external` / `--local` | External or loopback listeners |
| `--common` | Common development ports |
| `--json` / `--no-tui` | Print and exit |
| `--watch <duration>` | Auto-refresh, e.g. `2s` |
| `--sort <field>` | `port`, `pid`, `process`, `proto`, `address`, `user`, `state` |
| `--desc` | Descending sort |
| `--kill-signal <sig>` | Kill signal (default `TERM`) |

## Keyboard

| Key | Action |
|-----|--------|
| `↑` `↓` `j` `k` | Move |
| `f` | Filter by process name |
| `/` | Search all fields |
| `a` `t` `u` | Listening / TCP / UDP |
| `e` `l` | External / localhost |
| `s` `S` | Cycle sort / toggle direction |
| `Enter` | Detail popup |
| `c` `p` `o` `w` `x` | Copy row / PID / port / cwd / exe |
| `k` | Kill (with confirmation) |
| `r` | Refresh |
| `?` | Help |
| `q` | Quit |

`f` matches process name only; `/` matches port, process, PID, user, address, path, and command. They combine with AND.

The mouse works too: click a row to select it, double-click for details, and scroll to navigate. The labels in the panel borders are buttons — click a filter tab to toggle it, click a column header to sort by it (again to reverse). Modals close on an outside click, and clicking a field in the detail popup selects it.

## Config

Optional TOML at `~/.config/pscope/config.toml` (Windows: `%APPDATA%\pscope\config.toml`):

```toml
refresh_interval = "2s"
default_mode = "listening"
default_sort = "port"
confirm_kill = true
kill_signal = "TERM"

[columns]
directory = true
executable = false
command = false

[theme]
border = "rounded"  # rounded | normal | thick | double
```

## Platform

| Platform | Backend |
|----------|---------|
| macOS | `lsof` |
| Linux | `ss` + `/proc` |
| Windows | Not yet |

Some process details (e.g. other users' working directories) need elevated permissions. PScope never prompts for `sudo`.

## License

**PScope** is released under the MIT license. See [LICENSE](LICENSE) for details..
