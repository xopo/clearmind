package app

import (
	"clearmind/internal/store"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Store) handleFavoriteskeys(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "l", "right":
			m.nextCard()
			return m, nil
		case "h", "left":
			m.prevCard()
			return m, nil
		case "f", " ":
			m.flipCard()
			return m, nil
		case "r":
			m.removeCard()
			return m, nil
		case "esc":
			m.swapFavoriteView()
			return m, nil
		}
	}
	return m, nil
}

func (m Store) handleCardKeys(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "l", "right":
			m.nextCard()
			return m, nil
		case "h", "left":
			m.prevCard()
			return m, nil
		case "f", " ":
			m.flipCard()
			return m, nil
		case "s", "S":
			m.saveCard()
			return m, nil
		case "r":
			m.removeCard()
			return m, nil
		case "F", "4":
			m.swapFavoriteView()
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
	inFavMode := m.focusPane == store.PaneFavorites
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
			if !inFavMode {
				m.setPane("1")
			}
			return m, nil
		case "2":
			if !inFavMode {
				m.setPane("2")
			}
			return m, nil
		case "3":
			if !inFavMode {
				m.setPane("3")
			}
			return m, nil
		case "tab":
			m.nextPane()
			return m, nil
		}
	}

	switch m.focusPane {
	case store.PaneCards:
		return m.handleCardKeys(msg)
	case store.PaneDecks:
		return m.handleDeckKeys(msg)
	case store.PaneThemes:
		return m.handleThemeKeys(msg)
	case store.PaneFavorites:
		return m.handleFavoriteskeys(msg)
	}

	return m, nil
}
