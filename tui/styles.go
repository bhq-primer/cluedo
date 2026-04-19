package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	colorRed      = lipgloss.Color("#FF6B6B")
	colorYellow   = lipgloss.Color("#FFE66D")
	colorGreen    = lipgloss.Color("#4ECDC4")
	colorBlue     = lipgloss.Color("#45B7D1")
	colorPurple   = lipgloss.Color("#A66CFF")
	colorOrange   = lipgloss.Color("#FF9F43")
	colorWhite    = lipgloss.Color("#FAFAFA")
	colorGray     = lipgloss.Color("#888888")
	colorDarkGray = lipgloss.Color("#444444")
	colorBg       = lipgloss.Color("#1A1A2E")

	// Title style
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorRed).
			MarginBottom(1)

	// Subtitle
	subtitleStyle = lipgloss.NewStyle().
			Foreground(colorYellow).
			Bold(true)

	// Box style for framed content
	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPurple).
			Padding(1, 3).
			MarginBottom(1)

	// Handoff box (big and prominent)
	handoffBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorYellow).
			Padding(2, 6).
			Align(lipgloss.Center)

	// Menu item style
	menuItemStyle = lipgloss.NewStyle().
			Foreground(colorWhite).
			PaddingLeft(2)

	// Selected menu item
	menuSelectedStyle = lipgloss.NewStyle().
				Foreground(colorYellow).
				Bold(true).
				PaddingLeft(2)

	// Card styles
	cardCharacterStyle = lipgloss.NewStyle().Foreground(colorRed)
	cardWeaponStyle    = lipgloss.NewStyle().Foreground(colorBlue)
	cardRoomStyle      = lipgloss.NewStyle().Foreground(colorGreen)

	// Info text
	infoStyle = lipgloss.NewStyle().
			Foreground(colorGray).
			Italic(true)

	// Highlight
	highlightStyle = lipgloss.NewStyle().
			Foreground(colorYellow).
			Bold(true)

	// Error / important
	errorStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	// Success
	successStyle = lipgloss.NewStyle().
			Foreground(colorGreen).
			Bold(true)

	// Dim text
	dimStyle = lipgloss.NewStyle().
			Foreground(colorDarkGray)

	// Notes table header
	noteHeaderStyle = lipgloss.NewStyle().
			Foreground(colorPurple).
			Bold(true)

	// Notes cell styles
	noteHasStyle     = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	noteNotHasStyle  = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	noteUnknownStyle = lipgloss.NewStyle().Foreground(colorGray)
	noteCursorStyle  = lipgloss.NewStyle().Background(colorDarkGray).Bold(true)

	// Card deduction status styles
	cardRuledOutStyle = lipgloss.NewStyle().Foreground(colorDarkGray).Strikethrough(true)
	cardSuspectStyle  = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
)
