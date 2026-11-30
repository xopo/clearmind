package app

import (
	"clearmind/internal/store"
	"clearmind/internal/ui"
)

func (m Store) View() string {
	card := store.Card{
		Category: 0,
		Back:     "Empty card",
		Front:    "Category with no cards",
	}
	if len(m.visibleCards) > 0 {
		card = m.visibleCards[m.cardIdx]
	}

	if m.deckIdx == -1 && len(m.userData.SavedCards) > 0 {
		m.cardIdx = 0
	}

	view := ui.ViewState{
		Card:         card,
		CardIdx:      m.cardIdx,
		TotalCards:   len(m.visibleCards),
		ShowBack:     m.showBack,
		SelectedDeck: m.deckIdx,
		Categories:   m.deck.Content[max(m.themeIdx, 0)].Categories,
		FocusPane:    m.focusPane,
		Width:        m.Width, Height: m.Height,
	}
	return ui.RednderSplitView(view)
}
