# seedr

`seedr` is a Go CLI and TUI for the Seedr.cc cloud torrent service: add magnets, browse files, get download links, and download through a proxy flow. It ships through the Homebrew tap `aayush9029/tap`. Status: shipped.

## Commands

| Task | Command |
|------|---------|
| Build | `go build -ldflags "-s -w -X main.version=dev" -o seedr ./cmd/seedr` |
| Run the TUI | `go run ./cmd/seedr` |
| Run a command | `go run ./cmd/seedr ls` |
| Release | Load the `oss-cli-release` skill |

## Architecture

| Path | Role |
|------|------|
| `cmd/seedr` | Cobra commands (`login`, `add`, `proxy`, `ls`, `dl`, `rm`, `search`, `archive`, `status`, `config`) |
| `internal/api` | Seedr client. Most calls use the REST API at `https://www.seedr.cc/rest`; login uses the device and OAuth endpoints |
| `internal/config` | Token in `~/.config/seedr/config.json` |
| `internal/tui` | Bubble Tea app with Browse and Torrents tabs |

## Rules

- The Seedr API returns some fields as a bool or as an int. Keep the tolerant types `FlexBool` and `FlexFloat` in `internal/api/models.go`.
- `rm` finds the item type (file, folder, or torrent) from the ID. Do not add a type flag back.
- The main package is in `./cmd/seedr`, not at the root. The tap formula `../../homebrew-tap/Formula/seedr.rb` builds `./cmd/seedr`.
- The built `seedr` binary at the root is in `.gitignore`. Do not commit it.
