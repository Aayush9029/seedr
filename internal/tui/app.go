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
	message   string
	spaceUsed int64
	spaceMax  int64
	width     int
	height    int
	quitting  bool

	// For delete confirmation
	pendingDelete *browseItem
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

	case searchResultsMsg:
		if msg.err != nil {
			m.message = fmt.Sprintf("Search failed: %v", msg.err)
		} else {
			m.browse.setSearchResults(msg.query, msg.folders, msg.files)
			m.message = fmt.Sprintf("Found %d results", len(msg.folders)+len(msg.files))
		}
		return m, nil

	case browseDeletedMsg:
		if msg.err != nil {
			m.message = fmt.Sprintf("Delete failed: %v", msg.err)
		} else {
			m.message = "✓ Deleted"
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
			m.message = msg.url
		}
		return m, nil

	case addTorrentMsg:
		if msg.err != nil {
			m.message = fmt.Sprintf("Add failed: %v", msg.err)
		} else {
			title := msg.title
			if title == "" {
				title = "torrent"
			}
			m.message = fmt.Sprintf("✓ Added: %s", title)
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

type searchResultsMsg struct {
	query   string
	folders []api.Folder
	files   []api.File
	err     error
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

func searchFiles(client *api.Client, query string) tea.Cmd {
	return func() tea.Msg {
		resp, err := client.SearchFiles(query)
		if err != nil {
			return searchResultsMsg{err: err}
		}
		if resp.Error != "" {
			return searchResultsMsg{err: fmt.Errorf("%s", resp.Error)}
		}
		return searchResultsMsg{
			query:   query,
			folders: resp.Folders,
			files:   resp.Files,
		}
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

	case "m", "a":
		m.inputMode = inputMagnet
		m.input.Placeholder = "Paste magnet link or URL..."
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
		m.pendingDelete = nil
		return m, nil

	case "enter":
		value := m.input.Value()
		// Save the mode BEFORE resetting it
		mode := m.inputMode
		m.inputMode = inputNone
		m.input.Blur()

		if value == "" {
			return m, nil
		}

		switch mode {
		case inputSearch:
			m.message = "Searching..."
			return m, searchFiles(m.client, value)
		case inputMagnet:
			m.message = "Adding torrent..."
			return m, addTorrent(m.client, value)
		}
		return m, nil

	case "y", "Y":
		if m.inputMode == inputConfirmDelete && m.pendingDelete != nil {
			item := *m.pendingDelete
			m.pendingDelete = nil
			m.inputMode = inputNone
			m.input.Blur()
			m.message = fmt.Sprintf("Deleting %s...", item.name)
			return m, deleteItem(m.client, item)
		}
		// Fall through to text input update

	case "n", "N":
		if m.inputMode == inputConfirmDelete {
			m.pendingDelete = nil
			m.inputMode = inputNone
			m.input.Blur()
			m.message = ""
			return m, nil
		}
		// Fall through to text input update
	}

	// Update text input for search/magnet modes
	if m.inputMode != inputConfirmDelete {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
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
				m.browse.searchMode = false
				return m, loadFolder(m.client, m.browse.currentID)
			}
		}
		return m, nil

	case "backspace", "left", "h":
		// If in search mode, exit search first
		if m.browse.searchMode {
			m.browse.searchMode = false
			m.browse.loading = true
			m.message = ""
			return m, loadFolder(m.client, m.browse.currentID)
		}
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
				m.message = "Fetching URL..."
				return m, fetchFileURL(m.client, fmt.Sprintf("%d", item.fileID))
			}
		}
		return m, nil

	case "x":
		if m.browse.cursor >= 0 && m.browse.cursor < len(m.browse.items) {
			item := m.browse.items[m.browse.cursor]
			m.pendingDelete = &item
			m.inputMode = inputConfirmDelete
			m.message = fmt.Sprintf("Delete %q? (y/n)", truncateName(item.name, 40))
			return m, nil
		}
		return m, nil

	case "r":
		m.browse.loading = true
		m.browse.searchMode = false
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
			m.pendingDelete = &browseItem{
				kind: "torrent",
				name: t.Name,
				id:   t.ID,
			}
			m.inputMode = inputConfirmDelete
			m.message = fmt.Sprintf("Delete %q? (y/n)", truncateName(t.Name, 40))
			return m, nil
		}
		return m, nil

	case "r":
		m.torrents.loading = true
		return m, loadTorrents(m.client)

	case "a", "m":
		m.inputMode = inputMagnet
		m.input.Placeholder = "Paste magnet link or URL..."
		m.input.SetValue("")
		m.input.Focus()
		return m, textinput.Blink
	}

	return m, nil
}

func truncateName(name string, maxLen int) string {
	runes := []rune(name)
	if len(runes) <= maxLen {
		return name
	}
	return string(runes[:maxLen-1]) + "…"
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
	tabs := tabBar.Width(m.width).Render(browseLabel + "  " + torrentsLabel)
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

	// Bottom bar
	var leftParts []string

	// Storage
	if m.spaceMax > 0 {
		pct := float64(m.spaceUsed) / float64(m.spaceMax) * 100
		storage := fmt.Sprintf("%s / %s (%.0f%%)",
			api.FormatSize(m.spaceUsed),
			api.FormatSize(m.spaceMax),
			pct)
		leftParts = append(leftParts, storageStyle.Render(storage))
	}

	// Input field or message
	if m.inputMode == inputConfirmDelete {
		leftParts = append(leftParts, confirmStyle.Render(m.message))
	} else if m.inputMode != inputNone {
		prompt := ""
		switch m.inputMode {
		case inputSearch:
			prompt = " "
		case inputMagnet:
			prompt = " "
		}
		inputView := inputPromptStyle.Render(prompt) + m.input.View()
		leftParts = append(leftParts, inputView)
	} else if m.message != "" {
		leftParts = append(leftParts, messageStyle.Render(m.message))
	}

	statusLeft := strings.Join(leftParts, "  ")

	var helpKeys string
	if m.browse.searchMode && m.activeTab == tabBrowse {
		helpKeys = "⌫:back  ⏎:open  d:dl  q:quit"
	} else {
		helpKeys = "↑↓:nav  ⏎:open  ⌫:back  d:dl  x:del  a:add  /:search  ⇥:tab  q:quit"
	}
	help := helpStyle.Render(helpKeys)

	status := lipgloss.JoinHorizontal(lipgloss.Top,
		statusBarStyle.Width(m.width/2).Render(statusLeft),
		statusBarStyle.Width(m.width/2).Align(lipgloss.Right).Render(help),
	)
	sections = append(sections, status)

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}
