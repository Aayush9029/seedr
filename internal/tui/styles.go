package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	colorBlue    = lipgloss.Color("#5B9BD5")
	colorCyan    = lipgloss.Color("#4EC9B0")
	colorGreen   = lipgloss.Color("#6BCB77")
	colorYellow  = lipgloss.Color("#FFD93D")
	colorRed     = lipgloss.Color("#FF6B6B")
	colorWhite   = lipgloss.Color("#E0E0E0")
	colorDim     = lipgloss.Color("#666666")
	colorAccent  = lipgloss.Color("#C678DD")
	colorBg      = lipgloss.Color("#1E1E2E")
	colorBorder  = lipgloss.Color("#444466")

	// Tab styles
	activeTab = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent).
			Padding(0, 2)

	inactiveTab = lipgloss.NewStyle().
			Foreground(colorDim).
			Padding(0, 2)

	tabBar = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(colorBorder)

	// Item styles
	folderStyle = lipgloss.NewStyle().
			Foreground(colorCyan).
			Bold(true)

	fileStyle = lipgloss.NewStyle().
			Foreground(colorWhite)

	torrentActiveStyle = lipgloss.NewStyle().
				Foreground(colorYellow)

	torrentDoneStyle = lipgloss.NewStyle().
				Foreground(colorGreen)

	sizeStyle = lipgloss.NewStyle().
			Foreground(colorDim).
			Width(10).
			Align(lipgloss.Right)

	selectedStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#333355")).
			Bold(true)

	// Status bar
	statusBarStyle = lipgloss.NewStyle().
			Foreground(colorDim).
			Padding(0, 1)

	storageStyle = lipgloss.NewStyle().
			Foreground(colorBlue)

	// Panel
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1)

	// Error/info
	errorStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(colorGreen)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorDim)

	// Title
	titleStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			Padding(0, 1)

	// Progress bar
	progressFullStyle = lipgloss.NewStyle().
				Foreground(colorGreen)

	progressEmptyStyle = lipgloss.NewStyle().
				Foreground(colorDim)

	// Input
	inputPromptStyle = lipgloss.NewStyle().
				Foreground(colorAccent)
)
