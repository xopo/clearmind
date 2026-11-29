// Package ui - UI related stuff
package ui

import "github.com/charmbracelet/lipgloss"

var (
	ActiveBorderColor   = lipgloss.Color("63")
	InactiveBorderColor = lipgloss.Color("240")
	AccentColor         = lipgloss.Color("212")
	MutedColor          = lipgloss.Color("244")

	CardBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ActiveBorderColor).
			Padding(1, 2)

	HeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(AccentColor)

	CardBodyStyle = lipgloss.NewStyle().Bold(true)

	FooterStyle = lipgloss.NewStyle().Foreground(MutedColor)
)
