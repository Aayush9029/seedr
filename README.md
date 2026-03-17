# seedr

CLI and TUI for [seedr.cc](https://www.seedr.cc) cloud torrent service. Browse files, add torrents, download, and manage your account from the terminal.

## Usage

```bash
# Launch interactive TUI
seedr

# Login (saves token to ~/.config/seedr/config.json)
seedr login -e user@example.com -p password

# List root files
seedr ls

# List a specific folder
seedr ls 12345

# Add a torrent
seedr add "magnet:?xt=urn:btih:..."

# Get download URL for a file
seedr dl 67890

# Delete a file/folder/torrent
seedr rm file 123
seedr rm folder 456
seedr rm torrent 789

# Search files
seedr search "movie name"

# Account status
seedr status

# Create zip archive
seedr archive 12345

# Show config location
seedr config
```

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

## Build

```bash
go build -o seedr ./cmd/seedr
```

## License

MIT
