package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Aayush9029/seedr/internal/api"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// browseItem represents a single item in the file browser.
type browseItem struct {
	kind     string // "folder", "file", "torrent"
	name     string
	size     int64
	id       int
	fileID   int // folder_file_id for files
	progress float64
}

// browseModel handles the file/folder browsing view.
type browseModel struct {
	items       []browseItem
	cursor      int
	folderStack []string // stack of folder IDs for navigation
	currentID   string
	currentName string
	loading     bool
	err         error
	width       int
	height      int
	scrollOff   int

	// Search state
	searchMode  bool
	searchQuery string
}

func newBrowseModel() browseModel {
	return browseModel{
		currentID:   "0",
		currentName: "My Files",
		folderStack: []string{},
	}
}

// browseLoadedMsg is sent when folder contents are loaded.
type browseLoadedMsg struct {
	contents *api.FolderContents
	err      error
}

// browseDeletedMsg is sent after a delete operation.
type browseDeletedMsg struct {
	err error
}

// loadFolder creates a command that fetches folder contents.
func loadFolder(client *api.Client, folderID string) tea.Cmd {
	return func() tea.Msg {
		contents, err := client.ListContents(folderID)
		return browseLoadedMsg{contents: contents, err: err}
	}
}

// deleteItem creates a command that deletes an item.
func deleteItem(client *api.Client, item browseItem) tea.Cmd {
	return func() tea.Msg {
		var err error
		id := strconv.Itoa(item.id)
		switch item.kind {
		case "folder":
			err = client.DeleteFolder(id)
		case "file":
			err = client.DeleteFile(id)
		case "torrent":
			err = client.DeleteTorrent(id)
		}
		return browseDeletedMsg{err: err}
	}
}

func (m *browseModel) setContents(contents *api.FolderContents) {
	m.items = nil
	m.currentName = contents.Name
	if m.currentName == "" {
		m.currentName = "My Files"
	}
	m.searchMode = false

	for _, f := range contents.Folders {
		m.items = append(m.items, browseItem{
			kind: "folder",
			name: f.Name,
			size: f.Size,
			id:   f.ID,
		})
	}
	for _, f := range contents.Files {
		m.items = append(m.items, browseItem{
			kind:   "file",
			name:   f.Name,
			size:   f.Size,
			id:     f.FileID,
			fileID: f.FolderFileID,
		})
	}
	for _, t := range contents.Torrents {
		m.items = append(m.items, browseItem{
			kind:     "torrent",
			name:     t.Name,
			size:     t.Size,
			id:       t.ID,
			progress: float64(t.Progress),
		})
	}

	m.cursor = 0
	m.scrollOff = 0
	m.loading = false
	m.err = nil
}

func (m *browseModel) setSearchResults(query string, folders []api.Folder, files []api.File) {
	m.items = nil
	m.searchMode = true
	m.searchQuery = query

	for _, f := range folders {
		m.items = append(m.items, browseItem{
			kind: "folder",
			name: f.Name,
			size: f.Size,
			id:   f.ID,
		})
	}
	for _, f := range files {
		m.items = append(m.items, browseItem{
			kind:   "file",
			name:   f.Name,
			size:   f.Size,
			id:     f.FileID,
			fileID: f.FolderFileID,
		})
	}

	m.cursor = 0
	m.scrollOff = 0
	m.loading = false
	m.err = nil
}

func (m *browseModel) visibleHeight() int {
	h := m.height - 6
	if h < 3 {
		h = 3
	}
	return h
}

func (m *browseModel) ensureVisible() {
	vh := m.visibleHeight()
	if m.cursor < m.scrollOff {
		m.scrollOff = m.cursor
	}
	if m.cursor >= m.scrollOff+vh {
		m.scrollOff = m.cursor - vh + 1
	}
}

func (m browseModel) view(width int) string {
	var b strings.Builder

	// Title / breadcrumb
	if m.searchMode {
		header := titleStyle.Render(fmt.Sprintf("  Search: %s", m.searchQuery))
		b.WriteString(header)
		b.WriteString("  ")
		b.WriteString(helpStyle.Render("(⌫ to go back)"))
	} else {
		path := m.currentName
		if len(m.folderStack) > 0 {
			path = "‹ " + path
		}
		header := titleStyle.Render(fmt.Sprintf("  %s", path))
		b.WriteString(header)
	}
	b.WriteString("\n")

	if m.loading {
		b.WriteString(helpStyle.Render("  Loading..."))
		return b.String()
	}

	if m.err != nil {
		b.WriteString(errorStyle.Render(fmt.Sprintf("  Error: %v", m.err)))
		return b.String()
	}

	if len(m.items) == 0 {
		if m.searchMode {
			b.WriteString(helpStyle.Render("  No results"))
		} else {
			b.WriteString(helpStyle.Render("  Empty folder"))
		}
		return b.String()
	}

	vh := m.visibleHeight()
	end := m.scrollOff + vh
	if end > len(m.items) {
		end = len(m.items)
	}

	contentWidth := width - 4
	if contentWidth < 20 {
		contentWidth = 20
	}

	for i := m.scrollOff; i < end; i++ {
		item := m.items[i]
		cursor := "  "
		if i == m.cursor {
			cursor = cursorStyle.Render("▸ ")
		}

		var icon, name string
		switch item.kind {
		case "folder":
			icon = folderIconStyle.Render(" ")
			name = folderStyle.Render(item.name)
		case "file":
			icon = fileIconStyle.Render(" ")
			name = fileStyle.Render(item.name)
		case "torrent":
			if item.progress >= 100 {
				icon = doneIconStyle.Render(" ")
				name = torrentDoneStyle.Render(item.name)
			} else {
				icon = activeIconStyle.Render(" ")
				prog := renderMiniProgress(item.progress, 10)
				name = torrentActiveStyle.Render(item.name) + " " + prog
			}
		}

		size := sizeStyle.Render(api.FormatSize(item.size))

		// Calculate available name width
		nameMaxWidth := contentWidth - lipgloss.Width(cursor) - lipgloss.Width(icon) - lipgloss.Width(size) - 2
		if nameMaxWidth < 10 {
			nameMaxWidth = 10
		}

		// Truncate name if needed
		renderedName := name
		if lipgloss.Width(renderedName) > nameMaxWidth {
			runes := []rune(item.name)
			if len(runes) > nameMaxWidth-3 {
				truncated := string(runes[:nameMaxWidth-3]) + "…"
				switch item.kind {
				case "folder":
					renderedName = folderStyle.Render(truncated)
				case "file":
					renderedName = fileStyle.Render(truncated)
				case "torrent":
					renderedName = torrentActiveStyle.Render(truncated)
				}
			}
		}

		line := fmt.Sprintf("%s%s%s  %s", cursor, icon, renderedName, size)

		if i == m.cursor {
			line = selectedStyle.Render(line)
		}

		b.WriteString(line)
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	// Scroll indicator
	if len(m.items) > vh {
		pct := float64(m.scrollOff) / float64(len(m.items)-vh) * 100
		indicator := helpStyle.Render(fmt.Sprintf("  %d/%d — %.0f%%", m.cursor+1, len(m.items), pct))
		b.WriteString("\n")
		b.WriteString(indicator)
	}

	return b.String()
}

func renderMiniProgress(pct float64, width int) string {
	filled := int(pct / 100 * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled

	bar := progressFullStyle.Render(strings.Repeat("█", filled)) +
		progressEmptyStyle.Render(strings.Repeat("░", empty))

	return fmt.Sprintf("%s %2.0f%%", bar, pct)
}
