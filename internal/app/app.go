// Package app - where the TUI app resides
package app

import (
	"clearmind/internal/disk"
	"clearmind/internal/store"

	tea "github.com/charmbracelet/bubbletea"
)

// Store holds the app state
type Store struct {
	Height int
	Width  int

	cardIdx      int
	deck         store.DeckData
	deckIdx      int8
	focusPane    store.FocusPane
	showBack     bool
	themeIdx     int8
	userData     disk.UserData
	visibleCards []store.Card
}

func New(deck store.DeckData) Store {
	userData := disk.GetUserData()

	var content store.Content
	if userData.LastTheme > -1 {
		content = deck.Content[userData.LastTheme]
	} else {
		content = deck.Content[0]
	}
	return Store{
		cardIdx:      userData.LastCardIndex,
		deck:         deck,
		deckIdx:      userData.LastDeck,
		focusPane:    store.PaneCards,
		visibleCards: content.Cards,
		userData:     userData,
	}
}

func (m Store) Init() tea.Cmd {
	return nil
}

func (m *Store) NextTheme() {
	if int(m.themeIdx) < len(m.deck.Themes)-1 {
		m.themeIdx += 1
	}
	m.themeIdx = 0
	m.deckIdx = 0
	m.cardIdx = 0
	m.userData.SetTheme(m.themeIdx)
}

func (m *Store) PrevTheme() {
	if int(m.themeIdx) > 0 {
		m.themeIdx -= 1
	}
	m.themeIdx = int8(len(m.deck.Themes) - 1)
	m.deckIdx = 0
	m.cardIdx = 0
	m.userData.SetTheme(m.themeIdx)
}

func (m Store) GetCategories() []store.Category {
	return m.deck.Content[m.themeIdx].Categories
}

func (m *Store) GetSelectedDeck() int8 {
	return m.deckIdx
}

func (m Store) IsDeckFocused(pane store.FocusPane) bool {
	return m.focusPane == pane
}

func (m *Store) setVisibleCards() {
	if m.deckIdx < 0 {
		m.visibleCards = m.deck.Content[m.themeIdx].Cards
		return
	} else if m.deckIdx == 0 {
		m.visibleCards = m.userData.SavedCards
		return
	}

	cards := make([]store.Card, 0)
	for _, card := range m.deck.Content[m.themeIdx].Cards {
		if card.Category == m.deckIdx {
			cards = append(cards, card)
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
	if int(m.deckIdx) < len(m.deck.Content[m.themeIdx].Categories)-1 {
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
		m.deckIdx = int8(len(m.deck.Content[m.themeIdx].Categories) - 1)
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
