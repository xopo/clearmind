package app

import (
	"awakening-flashcards/internal/ui"
)

func (m Store) View() string {
	card := m.visibleCards[m.cardIdx]
	view := ui.ViewState{
		Card:       card,
		CardIdx:    m.cardIdx,
		TotalCards: len(m.visibleCards),
		ShowBack:   m.showBack,
		Categories: m.deck.Categories,
		FocusPane:  m.focusPane,
		Width:      m.Width, Height: m.Height,
	}
	return ui.RednderSplitView(view)
}
