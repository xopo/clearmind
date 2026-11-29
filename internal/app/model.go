// Package app - where the tui app resides
package app

import (
	"awakening-flashcards/internal/model"

	tea "github.com/charmbracelet/bubbletea"
)

// Store holds the app state
type Store struct {
	cardIdx      int
	deck         model.DeckData
	deckIdx      int8
	Width        int
	Height       int
	showBack     bool
	focusPane    model.FocusPane
	visibleCards []model.Card
}

func New(deck model.DeckData) Store {
	return Store{
		deck:         deck,
		deckIdx:      -1,
		focusPane:    model.PaneCards,
		visibleCards: deck.Cards,
	}
}

func (m Store) Init() tea.Cmd {
	return nil
}

func (m Store) GetCategories() []model.Category {
	return m.deck.Categories
}

func (m *Store) GetSelectedDeck() int8 {
	return m.deckIdx
}

func (m Store) IsDeckFocused(pane model.FocusPane) bool {
	return m.focusPane == pane
}

func (m *Store) setVisibleCards() {
	if m.deckIdx < 0 {
		m.visibleCards = m.deck.Cards
		return
	}

	var cnt int8
	for _, card := range m.deck.Cards {
		if card.Category == m.deckIdx+1 {
			cnt += 1
		}
	}

	idx := 0
	cards := make([]model.Card, cnt)
	for _, card := range m.deck.Cards {
		if card.Category == m.deckIdx+1 {
			cards[idx] = card
			idx++
		}
	}

	m.visibleCards = cards
}

func (m Store) CurrentCard() (card model.Card) {
	return m.visibleCards[m.cardIdx]
}

func (m *Store) nextCard() {
	if m.cardIdx < len(m.visibleCards)-1 {
		m.cardIdx += 1
	} else {
		m.cardIdx = 0
	}
}

func (m *Store) prevCard() {
	if m.cardIdx > 0 {
		m.cardIdx = m.cardIdx - 1
	} else {
		m.cardIdx = len(m.visibleCards) - 1
	}
}

func (m *Store) flipCard() {
	m.showBack = !m.showBack
}

func (m *Store) nextCategory() {
	if int(m.deckIdx) < len(m.deck.Categories)-1 {
		m.deckIdx += 1
	} else {
		m.deckIdx = -1
	}
	m.cardIdx = 0
	m.setVisibleCards()
}

func (m *Store) prevCategory() {
	if m.deckIdx > -1 {
		m.deckIdx -= 1
	} else {
		m.deckIdx = int8(len(m.deck.Categories) - 1)
	}
	m.cardIdx = 0
	m.setVisibleCards()
}

func (m *Store) setPane(val string) {
	switch val {
	case "1":
		m.focusPane = model.PaneCards
	case "2":
		m.focusPane = model.PaneDecks
	}
}

func (m *Store) nextPane() {
	switch m.focusPane {
	case model.PaneCards:
		m.focusPane = model.PaneDecks
	case model.PaneDecks:
		m.focusPane = model.PaneCards
	}
}
