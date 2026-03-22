package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Aayush9029/seedr/internal/api"
	tea "github.com/charmbracelet/bubbletea"
)

// torrentsModel shows active torrents with progress.
type torrentsModel struct {
	torrents []api.Torrent
	cursor   int
	loading  bool
	err      error
	width    int
	height   int
}

func newTorrentsModel() torrentsModel {
	return torrentsModel{}
}

// torrentsLoadedMsg is sent when torrent list is refreshed.
type torrentsLoadedMsg struct {
	torrents []api.Torrent
	err      error
}

// torrentsTickMsg triggers periodic refresh.
type torrentsTickMsg time.Time

func torrentsTickCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
		return torrentsTickMsg(t)
	})
}

// loadTorrents fetches the root contents to get torrent list.
func loadTorrents(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		contents, err := client.ListContents("0")
		if err != nil {
			return torrentsLoadedMsg{err: err}
		}
		return torrentsLoadedMsg{torrents: contents.Torrents}
	}
}

func (m *torrentsModel) setTorrents(torrents []api.Torrent) {
	m.torrents = torrents
	m.loading = false
	m.err = nil
	if m.cursor >= len(m.torrents) {
		m.cursor = len(m.torrents) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m torrentsModel) view(width int) string {
	var b strings.Builder

	header := titleStyle.Render("  Torrents")
	b.WriteString(header)
	b.WriteString("\n")

	if m.loading {
		b.WriteString(helpStyle.Render("  Loading..."))
		return b.String()
	}

	if m.err != nil {
		b.WriteString(errorStyle.Render(fmt.Sprintf("  Error: %v", m.err)))
		return b.String()
	}

	if len(m.torrents) == 0 {
		b.WriteString(helpStyle.Render("  No torrents"))
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("  Press a to add a magnet link"))
		return b.String()
	}

	contentWidth := width - 6
	if contentWidth < 30 {
		contentWidth = 30
	}
	progressWidth := 20

	for i, t := range m.torrents {
		cursor := "  "
		if i == m.cursor {
			cursor = cursorStyle.Render("▸ ")
		}

		name := t.Name
		maxNameWidth := contentWidth - progressWidth - 20
		if maxNameWidth < 10 {
			maxNameWidth = 10
		}
		runes := []rune(name)
		if len(runes) > maxNameWidth {
			name = string(runes[:maxNameWidth-1]) + "…"
		}

		var line string
		if t.Progress >= 100 {
			line = fmt.Sprintf("%s%s %s\n    %s  %s",
				cursor,
				doneIconStyle.Render(" "),
				torrentDoneStyle.Render(name),
				renderMiniProgress(float64(t.Progress), progressWidth),
				sizeStyle.Render(api.FormatSize(t.Size)))
		} else {
			dl := api.FormatSize(t.DownloadRate) + "/s"
			stats := helpStyle.Render(fmt.Sprintf("↓ %s  S:%d L:%d", dl, t.Seeders, t.Leechers))
			line = fmt.Sprintf("%s%s %s\n    %s  %s  %s",
				cursor,
				activeIconStyle.Render(" "),
				torrentActiveStyle.Render(name),
				renderMiniProgress(float64(t.Progress), progressWidth),
				sizeStyle.Render(api.FormatSize(t.Size)),
				stats)
		}

		if i == m.cursor {
			line = selectedStyle.Render(line)
		}

		b.WriteString(line)
		if i < len(m.torrents)-1 {
			b.WriteString("\n\n")
		}
	}

	return b.String()
}
