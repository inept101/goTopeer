package ui

import "github.com/charmbracelet/lipgloss"

var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#CDD6F4")).
			Background(lipgloss.Color("#313244"))

	peerNameStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#89DCEB")).
			Bold(true)

	youNameStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A6E3A1")).
			Bold(true)

	systemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6C7086")).
			Italic(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F38BA8"))

	timeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#45475A"))

	divStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#313244"))

	hintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#585B70"))

	promptStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CBA6F7")).
			Bold(true)
)
