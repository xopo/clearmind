package app

import (
	"log"

	"clearmind/internal/store"
	"clearmind/internal/ui"
)

// View is the place where things are displayed, nothing should be mutated at this stage
func (m Store) View() string {
	if m.viewFavorites && len(m.userData.SavedCards) > 0 {
		return m.displayFavoriteView()
	}

	return m.displayNormalView()
}

func (m Store) displayFavoriteView() string {
	log.Printf("[fav view]")
	card := store.NewCard()

	cards := m.userData.SavedCards
	if len(cards) > 0 && m.cardIdx < len(cards) {
		card = cards[m.cardIdx]
	}

	view := ui.ViewState{
		Card:         card,
		CardIdx:      m.cardIdx,
		DeckIndex:    m.deckIdx,
		FavoriteView: m.viewFavorites,
		Favorites:    m.userData.SavedCards,
		FocusPane:    m.focusPane,
		Height:       m.Height,
		ShowBack:     m.showBack,
		TotalCards:   len(m.userData.SavedCards),
		Width:        m.Width,
	}

	return ui.RenderSplitView(view)
}

// displayNormalView - all should be in place here
// I should not make here which is the
func (m Store) displayNormalView() string {
	log.Printf("[normal view]")
	card := store.NewCard()

	if len(m.visibleCards) > 0 && m.cardIdx < len(m.visibleCards) {
		card = m.visibleCards[m.cardIdx]
	}

	themeId := m.deck.GetThemeID(m.themeIdx)
	categories := m.deck.GetCategoriesByThemeID(themeId)

	view := ui.ViewState{
		Card:         card,
		CardIdx:      m.cardIdx,
		Categories:   categories,
		DeckIndex:    m.deckIdx,
		Favorites:    m.userData.SavedCards,
		FavoriteView: m.viewFavorites,
		FocusPane:    m.focusPane,
		Height:       m.Height,
		ShowBack:     m.showBack,
		ThemeIndex:   m.themeIdx,
		Themes:       m.deck.Themes,
		TotalCards:   len(m.visibleCards),
		Width:        m.Width,
	}

	return ui.RenderSplitView(view)
}
