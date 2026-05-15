package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	primary   = lipgloss.Color("#7D56F4")
	secondary = lipgloss.Color("#FAFAFA")
	accent    = lipgloss.Color("#F25D94")
	dimColor  = lipgloss.Color("#626262")
	green     = lipgloss.Color("#04B575")
	red       = lipgloss.Color("#FF4444")
	yellow    = lipgloss.Color("#FFD700")

	// Title bar
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(secondary).
			Background(primary).
			Padding(0, 1)

	// Search input
	searchStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFA500"))

	// List items
	itemStyle = lipgloss.NewStyle().
			Padding(0, 1)

	selectedItemStyle = lipgloss.NewStyle().
				Padding(0, 1).
				Foreground(primary).
				Bold(true)

	// Item details
	detailStyle = lipgloss.NewStyle().
			Foreground(dimColor)

	// Status bar
	statusBarStyle = lipgloss.NewStyle().
			Foreground(secondary).
			Background(lipgloss.Color("#3C3C3C")).
			Padding(0, 1)

	keyStyle = lipgloss.NewStyle().
			Foreground(yellow).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(dimColor)

	// Form styles
	labelStyle = lipgloss.NewStyle().
			Foreground(primary).
			Bold(true).
			Width(16)

	inputStyle = lipgloss.NewStyle().
			Foreground(secondary)

	focusedInputStyle = lipgloss.NewStyle().
				Foreground(primary).
				Bold(true)

	formTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primary).
			MarginBottom(1)

	// Radio button styles
	radioStyle = lipgloss.NewStyle().
			Foreground(dimColor)

	radioSelectedStyle = lipgloss.NewStyle().
				Foreground(primary).
				Bold(true)

	// Progress/status
	successStyle = lipgloss.NewStyle().
			Foreground(green)

	errorStyle = lipgloss.NewStyle().
			Foreground(red)

	warningStyle = lipgloss.NewStyle().
			Foreground(yellow)

	// Confirm dialog
	confirmStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(yellow).
			Padding(1, 2)

	// Keygen progress
	progressStyle = lipgloss.NewStyle().
			Padding(1, 2)

	stepDoneStyle = lipgloss.NewStyle().
			Foreground(green)

	stepActiveStyle = lipgloss.NewStyle().
			Foreground(yellow)

	stepErrorStyle = lipgloss.NewStyle().
			Foreground(red)
)
