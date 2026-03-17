package tui

import (
	"fmt"
	"strings"

	"github.com/Aayush9029/seedr/internal/api"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tab int

const (
	tabBrowse tab = iota
	tabTorrents
)

type inputMode int

const (
	inputNone inputMode = iota
	inputSearch
	inputMagnet
	inputConfirmDelete
)

// Model is the top-level bubbletea model.
type Model struct {
	client    *api.Client
	browse    browseModel
	torrents  torrentsModel
	activeTab tab
	input     textinput.Model
	inputMode inputMode
	message   string // ephemeral status message
	spaceUsed int64
	spaceMax  int64
	width     int
	height    int
	quitting  bool
}

// NewModel creates the initial TUI model.
func NewModel(client *api.Client) Model {
	ti := textinput.New()
	ti.CharLimit = 512
	ti.Width = 60

	return Model{
		client:   client,
		browse:   newBrowseModel(),
		torrents: newTorrentsModel(),
		input:    ti,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		loadFolder(m.client, "0"),
		loadTorrents(m.client),
		torrentsTickCmd(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.browse.width = msg.Width
		m.browse.height = msg.Height
		m.torrents.width = msg.Width
		m.torrents.height = msg.Height
		return m, nil

	case browseLoadedMsg:
		if msg.err != nil {
			m.browse.err = msg.err
			m.browse.loading = false
		} else {
			m.browse.setContents(msg.contents)
			m.spaceUsed = msg.contents.SpaceUsed
			m.spaceMax = msg.contents.SpaceMax
		}
		return m, nil

	case browseDeletedMsg:
		if msg.err != nil {
			m.message = fmt.Sprintf("Delete failed: %v", msg.err)
		} else {
			m.message = "Deleted successfully"
		}
		return m, loadFolder(m.client, m.browse.currentID)

	case torrentsLoadedMsg:
		if msg.err != nil {
			m.torrents.err = msg.err
			m.torrents.loading = false
		} else {
			m.torrents.setTorrents(msg.torrents)
		}
		return m, nil

	case torrentsTickMsg:
		if m.activeTab == tabTorrents {
			cmds = append(cmds, loadTorrents(m.client))
		}
		cmds = append(cmds, torrentsTickCmd())
		return m, tea.Batch(cmds...)

	case fetchURLMsg:
		if msg.err != nil {
			m.message = fmt.Sprintf("Fetch failed: %v", msg.err)
		} else {
			m.message = fmt.Sprintf("URL: %s", msg.url)
		}
		return m, nil

	case addTorrentMsg:
		if msg.err != nil {
			m.message = fmt.Sprintf("Add failed: %v", msg.err)
		} else {
			m.message = fmt.Sprintf("Added: %s", msg.title)
		}
		return m, tea.Batch(
			loadFolder(m.client, m.browse.currentID),
			loadTorrents(m.client),
		)
	}

	return m, nil
}

type fetchURLMsg struct {
	url string
	err error
}

type addTorrentMsg struct {
	title string
	err   error
}

func fetchFileURL(client *api.Client, folderFileID string) tea.Cmd {
	return func() tea.Msg {
		resp, err := client.FetchFile(folderFileID)
		if err != nil {
			return fetchURLMsg{err: err}
		}
		if resp.Error != "" {
			return fetchURLMsg{err: fmt.Errorf("%s", resp.Error)}
		}
		return fetchURLMsg{url: resp.URL}
	}
}

func addTorrent(client *api.Client, magnet string) tea.Cmd {
	return func() tea.Msg {
		resp, err := client.AddTorrent(magnet, "-1")
		if err != nil {
			return addTorrentMsg{err: err}
		}
		if resp.Error != "" {
			return addTorrentMsg{err: fmt.Errorf("%s", resp.Error)}
		}
		return addTorrentMsg{title: resp.Title}
	}
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// If in input mode, handle input first
	if m.inputMode != inputNone {
		return m.handleInputKey(msg)
	}

	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit

	case "tab":
		if m.activeTab == tabBrowse {
			m.activeTab = tabTorrents
		} else {
			m.activeTab = tabBrowse
		}
		m.message = ""
		return m, nil

	case "/":
		m.inputMode = inputSearch
		m.input.Placeholder = "Search files..."
		m.input.SetValue("")
		m.input.Focus()
		return m, textinput.Blink

	case "m":
		m.inputMode = inputMagnet
		m.input.Placeholder = "Paste magnet link or torrent URL..."
		m.input.SetValue("")
		m.input.Focus()
		return m, textinput.Blink
	}

	if m.activeTab == tabBrowse {
		return m.handleBrowseKey(msg)
	}
	return m.handleTorrentsKey(msg)
}

func (m Model) handleInputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.inputMode = inputNone
		m.input.Blur()
		return m, nil

	case "enter":
		value := m.input.Value()
		m.inputMode = inputNone
		m.input.Blur()

		if value == "" {
			return m, nil
		}

		switch m.inputMode {
		case inputSearch:
			// Handled below since inputMode was already reset
		case inputMagnet:
			// Handled below
		}

		// Check what mode we were in (we already reset it, so check placeholder)
		if m.input.Placeholder == "Search files..." {
			m.message = fmt.Sprintf("Searching: %s", value)
			return m, nil // TODO: integrate search results into browse view
		}
		// Must be magnet
		m.message = fmt.Sprintf("Adding torrent...")
		return m, addTorrent(m.client, value)
	}

	// Update text input
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) handleBrowseKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.browse.cursor > 0 {
			m.browse.cursor--
			m.browse.ensureVisible()
		}
		return m, nil

	case "down", "j":
		if m.browse.cursor < len(m.browse.items)-1 {
			m.browse.cursor++
			m.browse.ensureVisible()
		}
		return m, nil

	case "enter", "right", "l":
		if m.browse.cursor >= 0 && m.browse.cursor < len(m.browse.items) {
			item := m.browse.items[m.browse.cursor]
			if item.kind == "folder" {
				m.browse.folderStack = append(m.browse.folderStack, m.browse.currentID)
				m.browse.currentID = fmt.Sprintf("%d", item.id)
				m.browse.loading = true
				return m, loadFolder(m.client, m.browse.currentID)
			}
		}
		return m, nil

	case "backspace", "left", "h":
		if len(m.browse.folderStack) > 0 {
			n := len(m.browse.folderStack)
			m.browse.currentID = m.browse.folderStack[n-1]
			m.browse.folderStack = m.browse.folderStack[:n-1]
			m.browse.loading = true
			return m, loadFolder(m.client, m.browse.currentID)
		}
		return m, nil

	case "d":
		if m.browse.cursor >= 0 && m.browse.cursor < len(m.browse.items) {
			item := m.browse.items[m.browse.cursor]
			if item.kind == "file" {
				m.message = "Fetching download URL..."
				return m, fetchFileURL(m.client, fmt.Sprintf("%d", item.fileID))
			}
		}
		return m, nil

	case "x":
		if m.browse.cursor >= 0 && m.browse.cursor < len(m.browse.items) {
			item := m.browse.items[m.browse.cursor]
			m.message = fmt.Sprintf("Deleting %s...", item.name)
			return m, deleteItem(m.client, item)
		}
		return m, nil

	case "a":
		m.inputMode = inputMagnet
		m.input.Placeholder = "Paste magnet link or torrent URL..."
		m.input.SetValue("")
		m.input.Focus()
		return m, textinput.Blink

	case "r":
		m.browse.loading = true
		return m, loadFolder(m.client, m.browse.currentID)

	case "g":
		m.browse.cursor = 0
		m.browse.ensureVisible()
		return m, nil

	case "G":
		if len(m.browse.items) > 0 {
			m.browse.cursor = len(m.browse.items) - 1
			m.browse.ensureVisible()
		}
		return m, nil
	}

	return m, nil
}

func (m Model) handleTorrentsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.torrents.cursor > 0 {
			m.torrents.cursor--
		}
		return m, nil

	case "down", "j":
		if m.torrents.cursor < len(m.torrents.torrents)-1 {
			m.torrents.cursor++
		}
		return m, nil

	case "x":
		if m.torrents.cursor >= 0 && m.torrents.cursor < len(m.torrents.torrents) {
			t := m.torrents.torrents[m.torrents.cursor]
			m.message = fmt.Sprintf("Deleting torrent %s...", t.Name)
			return m, func() tea.Msg {
				err := m.client.DeleteTorrent(fmt.Sprintf("%d", t.ID))
				return browseDeletedMsg{err: err}
			}
		}
		return m, nil

	case "r":
		m.torrents.loading = true
		return m, loadTorrents(m.client)

	case "a":
		m.inputMode = inputMagnet
		m.input.Placeholder = "Paste magnet link or torrent URL..."
		m.input.SetValue("")
		m.input.Focus()
		return m, textinput.Blink
	}

	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	if m.width == 0 {
		return "Loading..."
	}

	var sections []string

	// Tab bar
	browseLabel := "Browse"
	torrentsLabel := "Torrents"
	if m.activeTab == tabBrowse {
		browseLabel = activeTab.Render("● " + browseLabel)
		torrentsLabel = inactiveTab.Render("○ " + torrentsLabel)
	} else {
		browseLabel = inactiveTab.Render("○ " + browseLabel)
		torrentsLabel = activeTab.Render("● " + torrentsLabel)
	}
	tabs := tabBar.Width(m.width).Render(browseLabel + torrentsLabel)
	sections = append(sections, tabs)

	// Main content
	contentWidth := m.width - 4
	if contentWidth < 20 {
		contentWidth = 20
	}

	var content string
	if m.activeTab == tabBrowse {
		content = m.browse.view(contentWidth)
	} else {
		content = m.torrents.view(contentWidth)
	}

	contentHeight := m.height - 5
	if contentHeight < 5 {
		contentHeight = 5
	}
	panel := panelStyle.
		Width(m.width - 2).
		Height(contentHeight).
		Render(content)
	sections = append(sections, panel)

	// Status bar
	var statusParts []string

	if m.spaceMax > 0 {
		pct := float64(m.spaceUsed) / float64(m.spaceMax) * 100
		storage := fmt.Sprintf("Storage: %s / %s (%.0f%%)",
			api.FormatSize(m.spaceUsed),
			api.FormatSize(m.spaceMax),
			pct)
		statusParts = append(statusParts, storageStyle.Render(storage))
	}

	if m.message != "" {
		statusParts = append(statusParts, m.message)
	}

	// Input field
	if m.inputMode != inputNone {
		prompt := ""
		switch m.inputMode {
		case inputSearch:
			prompt = "Search: "
		case inputMagnet:
			prompt = "Magnet: "
		}
		inputView := inputPromptStyle.Render(prompt) + m.input.View()
		statusParts = append(statusParts, inputView)
	}

	statusLeft := strings.Join(statusParts, "  ")
	help := helpStyle.Render("↑↓/jk:nav  ⏎:open  ⌫:back  d:download  x:delete  a/m:add  /:search  tab:switch  q:quit")

	status := lipgloss.JoinHorizontal(lipgloss.Top,
		statusBarStyle.Width(m.width/2).Render(statusLeft),
		statusBarStyle.Width(m.width/2).Align(lipgloss.Right).Render(help),
	)
	sections = append(sections, status)

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}
