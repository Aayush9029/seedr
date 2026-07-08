<div align="center">
  <img src="assets/icon.png" width="128" alt="seedr icon">

  # seedr

  CLI and TUI for [seedr.cc](https://www.seedr.cc) — add torrents, watch progress, and download from the terminal.

  <img src="assets/demo.gif" alt="seedr demo" width="800">
</div>

## Install

```bash
brew install aayush9029/tap/seedr
```

Or tap first:

```bash
brew tap aayush9029/tap
brew install seedr
```

## Usage

```bash
seedr                                  # interactive TUI
seedr login -e user@example.com -p pw  # saves token to ~/.config/seedr/config.json
seedr add "magnet:?xt=urn:btih:..."    # add torrent (-w to watch progress)
seedr proxy "magnet:..." -o ~/Movies   # add, wait, download locally (--clean to remove after)
seedr ls                               # browse files
seedr dl 67890                         # get download URL
seedr rm 12345                         # delete (auto-detects type)
```

Also: `search`, `archive`, `status`, `config`.

## TUI Keybindings

| Key | Action |
|---|---|
| `j/k` or `↑/↓` | Navigate |
| `Enter` / `l` | Open folder |
| `Backspace` / `h` | Go back |
| `d` | Download (get URL) |
| `x` | Delete |
| `a` / `m` | Add magnet link |
| `/` | Search |
| `Tab` | Switch Browse/Torrents |
| `r` | Refresh |
| `g` / `G` | Jump to top/bottom |
| `q` | Quit |
