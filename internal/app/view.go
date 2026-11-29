package app

import (
	"awakening-flashcards/internal/model"
	"awakening-flashcards/internal/ui"
)

func (m Store) View() string {
	card := model.Card{
		Category: 0,
		Prompt:   "Empty card",
		Text:     "Category with no cards",
	}
	if len(m.visibleCards) > 0 {
		card = m.visibleCards[m.cardIdx]
	}

	view := ui.ViewState{
		Card:         card,
		CardIdx:      m.cardIdx,
		TotalCards:   len(m.visibleCards),
		ShowBack:     m.showBack,
		SelectedDeck: m.deckIdx,
		Categories:   m.deck.Categories,
		FocusPane:    m.focusPane,
		Width:        m.Width, Height: m.Height,
	}
	return ui.RednderSplitView(view)
}
