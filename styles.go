package main

import "github.com/charmbracelet/lipgloss"

// Color palette
var (
	colAccent  = lipgloss.Color("39")  // cyan/blue
	colAccent2 = lipgloss.Color("213") // pink
	colMuted   = lipgloss.Color("241") // gray
	colGood    = lipgloss.Color("42")  // green
	colBad     = lipgloss.Color("203") // red
	colWarn    = lipgloss.Color("214") // orange
	colFg      = lipgloss.Color("252")
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("231")).
			Background(colAccent).
			Padding(0, 1)

	labelStyle = lipgloss.NewStyle().
			Foreground(colMuted).
			Bold(true)

	labelFocusStyle = lipgloss.NewStyle().
			Foreground(colAccent).
			Bold(true)

	methodStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("231")).
			Padding(0, 1)

	// Pane borders
	paneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colMuted)

	paneFocusStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colAccent)

	footerStyle = lipgloss.NewStyle().
			Foreground(colMuted)

	keyStyle = lipgloss.NewStyle().
			Foreground(colAccent2).
			Bold(true)

	statusOKStyle   = lipgloss.NewStyle().Foreground(colGood).Bold(true)
	statusBadStyle  = lipgloss.NewStyle().Foreground(colBad).Bold(true)
	statusWarnStyle = lipgloss.NewStyle().Foreground(colWarn).Bold(true)
	infoStyle       = lipgloss.NewStyle().Foreground(colFg)
	dimStyle        = lipgloss.NewStyle().Foreground(colMuted)
)

// methodColor returns a background color appropriate for an HTTP method.
func methodColor(method string) lipgloss.Color {
	switch method {
	case "GET":
		return colGood
	case "POST":
		return colWarn
	case "PUT", "PATCH":
		return colAccent
	case "DELETE":
		return colBad
	default:
		return colAccent2
	}
}
