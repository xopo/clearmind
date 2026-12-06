package app

import (
	"clearmind/internal/store"
	"clearmind/internal/ui"
)

// View is the place where things are displayed, nothing should be mutated at this stge
func (m Store) View() string {
	if m.viewFavorites {
		return m.displayFavoriteView()
	}

	return m.displayNormalView()
}

func (m Store) displayFavoriteView() string {
	card := store.NewCard()

	m.visibleCards = m.userData.SavedCards
	if len(m.visibleCards) > 0 && m.cardIdx < len(m.visibleCards) {
		card = m.visibleCards[m.cardIdx]
	}

	view := ui.ViewState{
		Card:       card,
		CardIdx:    m.cardIdx,
		TotalCards: len(m.visibleCards),
		ShowBack:   m.showBack,
		DeckIndex:  m.deckIdx,
		FocusPane:  m.focusPane,
		Width:      m.Width, Height: m.Height,
		FavoriteView: m.viewFavorites,
	}

	return ui.RenderSplitView(view)
}

// displayNormalView - all should be in place here
// I should not make here which is the
func (m Store) displayNormalView() string {
	card := store.NewCard()

	if len(m.visibleCards) > 0 && m.cardIdx < len(m.visibleCards) {
		card = m.visibleCards[m.cardIdx]
	}

	themeId := m.deck.GetThemeID(m.themeIdx)
	categories := m.deck.GetCategoriesByThemeID(themeId)

	view := ui.ViewState{
		Card:       card,
		CardIdx:    m.cardIdx,
		DeckIndex:  m.deckIdx,
		ThemeIndex: m.themeIdx,
		TotalCards: len(m.visibleCards),
		ShowBack:   m.showBack,
		Categories: categories,
		Themes:     m.deck.Themes,
		FocusPane:  m.focusPane,
		Width:      m.Width, Height: m.Height,
		FavoriteView: m.viewFavorites,
	}

	return ui.RenderSplitView(view)
}
