// Package app - where the TUI app resides
package app

import (
	"clearmind/internal/disk"
	"clearmind/internal/store"

	tea "github.com/charmbracelet/bubbletea"
)

// Store holds the app state
type Store struct {
	cardIdx      int
	deck         store.DeckData
	deckIdx      int8
	Width        int
	Height       int
	showBack     bool
	focusPane    store.FocusPane
	visibleCards []store.Card
	userData     disk.UserData
}

func New(deck store.DeckData) Store {
	userData := disk.GetUserData()
	return Store{
		cardIdx:      userData.LastCardIndex,
		deck:         deck,
		deckIdx:      userData.LastDeck,
		focusPane:    store.PaneCards,
		visibleCards: deck.Cards,
		userData:     userData,
	}
}

func (m Store) Init() tea.Cmd {
	return nil
}

func (m Store) GetCategories() []store.Category {
	return m.deck.Categories
}

func (m *Store) GetSelectedDeck() int8 {
	return m.deckIdx
}

func (m Store) IsDeckFocused(pane store.FocusPane) bool {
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
	cards := make([]store.Card, cnt)
	for _, card := range m.deck.Cards {
		if card.Category == m.deckIdx+1 {
			cards[idx] = card
			idx++
		}
	}

	m.visibleCards = cards
}

func (m Store) CurrentCard() (card store.Card) {
	return m.visibleCards[m.cardIdx]
}

func (m *Store) nextCard() {
	if m.cardIdx < len(m.visibleCards)-1 {
		m.cardIdx += 1
	} else {
		m.cardIdx = 0
	}

	if m.showBack {
		m.flipCard()
	}
	m.userData.SetCard(m.cardIdx)
}

func (m *Store) prevCard() {
	if m.cardIdx > 0 {
		m.cardIdx = m.cardIdx - 1
	} else {
		m.cardIdx = len(m.visibleCards) - 1
	}

	if m.showBack {
		m.flipCard()
	}
	m.userData.SetCard(m.cardIdx)
}

func (m *Store) flipCard() {
	m.showBack = !m.showBack
}

func (m *Store) saveCard() {
	card := m.visibleCards[m.cardIdx]
	m.userData.AddCard(card)
}

func (m *Store) removeCard() {
	card := m.visibleCards[m.cardIdx]
	m.userData.RemoveCard(card)
}

func (m *Store) nextCategory() {
	if int(m.deckIdx) < len(m.deck.Categories)-1 {
		m.deckIdx += 1
	} else {
		m.deckIdx = -1
	}
	m.cardIdx = 0
	m.setVisibleCards()
	m.userData.SetDeck(m.deckIdx)
}

func (m *Store) prevCategory() {
	if m.deckIdx > -1 {
		m.deckIdx -= 1
	} else {
		m.deckIdx = int8(len(m.deck.Categories) - 1)
	}
	m.cardIdx = 0
	m.setVisibleCards()
	m.userData.SetDeck(m.deckIdx)
}

func (m *Store) setPane(val string) {
	switch val {
	case "1":
		m.focusPane = store.PaneCards
	case "2":
		m.focusPane = store.PaneDecks
	}
}

func (m *Store) nextPane() {
	switch m.focusPane {
	case store.PaneCards:
		m.focusPane = store.PaneDecks
	case store.PaneDecks:
		m.focusPane = store.PaneCards
	}
}
