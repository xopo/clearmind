package app

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Store) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "1":
			m.setPane("1")
			return m, nil
		case "2":
			m.setPane("2")
			return m, nil
		case "l":
			m.nextCard()
			return m, nil
		case "h":
			m.prevCard()
			return m, nil
		case "f":
			m.flipCard()
			return m, nil
		case "j":
			m.nextCategory()
			return m, nil
		case "k":
			m.prevCategory()
			return m, nil
		case "tab":
			m.nextPane()
			return m, nil
		}

	}

	return m, nil
}
