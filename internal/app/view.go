package app

import (
	"fmt"
	"os"

	"clearmind/internal/store"
	"clearmind/internal/ui"
)

func (m Store) View() string {
	if m.viewFavorites {
		return m.makeFavoriteView()
	}

	return m.makeNormalView()
}

func (m Store) makeFavoriteView() string {
	card := store.Card{
		Category: 0,
		Back:     "Empty card",
		Front:    "Category with no cards",
	}

	cards := m.userData.SavedCards
	if len(cards) > 0 && m.cardIdx < len(cards) {
		card = cards[m.cardIdx]
	} else if len(cards) > 0 {
		card = cards[0]
	}

	view := ui.ViewState{
		Card:         card,
		CardIdx:      m.userData.LastFavoriteCard,
		TotalCards:   len(cards),
		ShowBack:     m.showBack,
		SelectedDeck: m.deckIdx,
		FocusPane:    m.focusPane,
		Width:        m.Width, Height: m.Height,
		FavoriteView: m.viewFavorites,
	}

	return ui.RenderSplitView(view)
}

func (m Store) makeNormalView() string {
	card := store.Card{
		Category: 0,
		Back:     "Empty card",
		Front:    "Category with no cards",
	}

	if len(m.visibleCards) > 0 && m.cardIdx < len(m.visibleCards) {
		card = m.visibleCards[m.cardIdx]
	} else {
		fmt.Fprintf(os.Stderr, "cards len: %d, card idx: %d", len(m.visibleCards), m.cardIdx)
	}

	if m.deckIdx == -1 && len(m.userData.SavedCards) > 0 {
		m.cardIdx = 0
	}

	view := ui.ViewState{
		Card:          card,
		CardIdx:       m.cardIdx,
		TotalCards:    len(m.visibleCards),
		ShowBack:      m.showBack,
		SelectedDeck:  m.deckIdx,
		SelectedTheme: m.themeIdx,
		Categories:    m.deck.Content[max(m.themeIdx, 0)].Categories,
		Themes:        m.deck.Themes,
		FocusPane:     m.focusPane,
		Width:         m.Width, Height: m.Height,
		FavoriteView: m.viewFavorites,
	}
	return ui.RenderSplitView(view)
}
