package app

import (
	"clearmind/internal/store"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Store) handleCardKeys(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "s":
			if m.viewFavorites {
				return m, nil
			}
			m.saveCard()
			return m, nil
		case "d":
			m.removeCard()
			return m, nil
		}
	}
	return m, nil
}

func (m Store) handleDeckKeys(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			m.nextCategory()
			return m, nil
		case "k", "up":
			m.prevCategory()
			return m, nil
		}
	}

	return m, nil
}

func (m Store) handleThemeKeys(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			m.nextTheme()
			return m, nil
		case "k", "up":
			m.prevTheme()
			return m, nil
		case "o":
			m.openThemeInBrowser()
			return m, nil
		}
	}

	return m, nil
}

func (m Store) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "l", "right":
			m.nextCard()
			return m, nil
		case "h", "left":
			m.prevCard()
			return m, nil
		case " ":
			m.flipCard()
			return m, nil
		case "q", "ctrl+c":
			m.updateHistory()
			return m, tea.Quit
		case "f":
			m.swapFavoriteView()
			return m, nil
		case "s":
			if m.viewFavorites {
				return m, nil
			}
			m.saveCard()
			return m, nil
		case "d":
			m.removeCard()
			return m, nil
		case "1", "2", "3", "tab":
			if m.viewFavorites {
				return m, nil
			}
			switch msg.String() {
			case "1":
				m.focusPane = store.PaneCards
			case "2":
				m.focusPane = store.PaneDecks
			case "3":
				m.focusPane = store.PaneThemes
			case "tab":
				m.nextPane()
			}
		}
	}

	switch m.focusPane {
	case store.PaneCards:
		return m.handleCardKeys(msg)
	case store.PaneDecks:
		return m.handleDeckKeys(msg)
	case store.PaneThemes:
		return m.handleThemeKeys(msg)
	}

	return m, nil
}
