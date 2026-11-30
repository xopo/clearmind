package app

import (
	"clearmind/internal/store"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Store) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	isDeckPane := m.focusPane == store.PaneDecks
	isCardPane := m.focusPane == store.PaneCards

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
		case "l", "right":
			if isCardPane {
				m.nextCard()
			}
			return m, nil
		case "h", "left":
			if isCardPane {
				m.prevCard()
			}
			return m, nil
		case "f", " ":
			if isCardPane {
				m.flipCard()
			}
			return m, nil
		case "s", "S":
			if isCardPane {
				m.saveCard()
			}
			return m, nil
		case "r":
			if isCardPane{
				m.removeCard()
			}
		case "j", "down":
			if isDeckPane {
				m.nextCategory()
			}
			return m, nil
		case "k", "up":
			if isDeckPane {
				m.prevCategory()
			}
			return m, nil
		case "tab":
			m.nextPane()
			return m, nil
		}

	}

	return m, nil
}
