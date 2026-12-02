// Package ui - UI related stuff
package ui

import "github.com/charmbracelet/lipgloss"

var (
	ActiveColor              = lipgloss.Color("255")
	InactiveColor            = lipgloss.Color("240")
	AccentColor              = lipgloss.Color("226")
	InactiveSelectedCatColor = lipgloss.Color("136")
	InnerBorderColor         = lipgloss.Color("237")
	MutedColor               = lipgloss.Color("244")
	ActiveHeaderColor        = lipgloss.Color("252")
	CardFrontColor           = lipgloss.Color("78")
	CardBackColor            = lipgloss.Color("75")
	BlackColor               = lipgloss.Color("16")

	CardBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(ActiveColor)

	CardBodyStyle = lipgloss.NewStyle().Foreground(CardFrontColor)

	HeaderStyle = lipgloss.NewStyle().Foreground(MutedColor).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(InnerBorderColor)

	FooterStyle = lipgloss.NewStyle().
			Align(lipgloss.Left).
			Foreground(MutedColor).
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(InnerBorderColor)
)
