package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors — Catppuccin Mocha inspired
	colorBlue    = lipgloss.Color("#89B4FA")
	colorCyan    = lipgloss.Color("#94E2D5")
	colorGreen   = lipgloss.Color("#A6E3A1")
	colorYellow  = lipgloss.Color("#F9E2AF")
	colorRed     = lipgloss.Color("#F38BA8")
	colorPeach   = lipgloss.Color("#FAB387")
	colorWhite   = lipgloss.Color("#CDD6F4")
	colorDim     = lipgloss.Color("#6C7086")
	colorAccent  = lipgloss.Color("#CBA6F7")
	colorBorder  = lipgloss.Color("#45475A")
	colorSurface = lipgloss.Color("#313244")

	// Cursor
	cursorStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	// Tab styles
	activeTab = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent).
			Padding(0, 1)

	inactiveTab = lipgloss.NewStyle().
			Foreground(colorDim).
			Padding(0, 1)

	tabBar = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(colorBorder)

	// Icon styles
	folderIconStyle = lipgloss.NewStyle().
			Foreground(colorCyan)

	fileIconStyle = lipgloss.NewStyle().
			Foreground(colorWhite)

	activeIconStyle = lipgloss.NewStyle().
			Foreground(colorYellow)

	doneIconStyle = lipgloss.NewStyle().
			Foreground(colorGreen)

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
			Background(colorSurface)

	// Status bar
	statusBarStyle = lipgloss.NewStyle().
			Foreground(colorDim).
			Padding(0, 1)

	storageStyle = lipgloss.NewStyle().
			Foreground(colorBlue)

	messageStyle = lipgloss.NewStyle().
			Foreground(colorPeach)

	confirmStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	// Panel
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1)

	// Error/info
	errorStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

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
