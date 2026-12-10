// Package app - where the TUI app resides
package app

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"clearmind/data"
	"clearmind/internal/disk"
	"clearmind/internal/store"

	tea "github.com/charmbracelet/bubbletea"
)

// Store holds the app state
type Store struct {
	Height int
	Width  int

	cardIdx       int
	deck          store.DeckData
	deckIdx       int8
	focusPane     store.FocusPane
	showBack      bool
	themeIdx      int8
	userData      *disk.UserData
	visibleCards  []store.Card
	viewFavorites bool
}

func New(deck store.DeckData) *Store {
	userData := disk.GetUserData()
	lastHistory, _ := userData.LastHistory()

	s := Store{
		cardIdx:       lastHistory.LastCardIndex,
		deck:          deck,
		deckIdx:       lastHistory.LastDeckIndex,
		themeIdx:      lastHistory.ThemeID,
		focusPane:     store.PaneCards,
		userData:      userData,
		viewFavorites: userData.ShowFavorite,
	}

	s.setVisibleCards()

	return &s
}

func (m Store) Init() tea.Cmd {
	return nil
}

func (m *Store) nextTheme() {
	if int(m.themeIdx) < len(m.deck.Themes)-1 {
		m.themeIdx += 1
	} else {
		m.themeIdx = 0
	}

	m.afterThemeChange()
}

func (m *Store) prevTheme() {
	if int(m.themeIdx) > 0 {
		m.themeIdx -= 1
	} else {
		m.themeIdx = int8(len(m.deck.Themes) - 1)
	}

	m.afterThemeChange()
}

func (m *Store) afterThemeChange() {
	deckIdx, cardIdx := m.userData.GetThemeState(m.themeIdx)
	m.cardIdx = cardIdx
	m.deckIdx = deckIdx
	m.setVisibleCards()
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

func (m *Store) persistView() {
	m.userData.PersistView(m.viewFavorites)
}

// setVisibleCards - will set favorites from userData or
// based on context get cards from deck
func (m *Store) setVisibleCards() {
	if m.viewFavorites {
		log.Printf("set visible cards as fav")
		m.visibleCards = m.userData.SavedCards
		m.cardIdx = m.userData.LastFavoriteCard
		return
	}
	log.Printf("set visible cards as others")

	var cards []store.Card
	for _, c := range m.deck.GetContent(m.themeIdx).Cards {
		if m.deckIdx == 0 || c.Category == m.deckIdx {
			cards = append(cards, c)
		}
	}
	m.visibleCards = cards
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
}

func (m *Store) flipCard() {
	m.showBack = !m.showBack
}

func (m *Store) saveCard() {
	card, found := m.currentCard()

	if found {
		m.userData.AddCard(card)
	}
}

func (m Store) currentCard() (card store.Card, found bool) {
	var cards []store.Card
	switch m.viewFavorites {
	case true:
		cards = m.userData.SavedCards
	default:
		cards = m.visibleCards
	}
	if m.cardIdx < 0 || cards == nil || m.cardIdx > len(cards) {
		return store.NewCard(), false
	}

	return cards[m.cardIdx], true
}

func (m *Store) removeCard() {
	card, found := m.currentCard()

	if found {
		m.userData.RemoveCard(card)
		m.setVisibleCards()
		if m.viewFavorites && len(m.userData.SavedCards) > 0 {
			m.cardIdx = max(m.cardIdx-1, 0)
		}
	}
}

func (m Store) updateHistory() {
	// Skip saving history for all cards or on viewFavorites
	if m.viewFavorites {
		m.userData.UpdateFavoriteCard(m.cardIdx)
		return
	}
	if m.deckIdx == 0 {
		return
	}

	m.userData.UpdateDeckHistory(disk.History{
		LastDeckIndex: m.deckIdx,
		LastCardIndex: m.cardIdx,
		ThemeID:       m.themeIdx,
	})
}

func (m *Store) nextCategory() {
	themeID := m.deck.GetThemeID(m.themeIdx)
	categories := m.deck.GetCategoriesByThemeID(themeID)

	catLength := 0
	if categories != nil {
		catLength = len(categories)
	}

	if int(m.deckIdx) < catLength {
		m.deckIdx += 1
	} else {
		m.deckIdx = 0
	}

	m.afterCategoryChange()
}

// afterCategoryChange - move card, update history, set visible
func (m *Store) afterCategoryChange() {
	cardIdx := m.userData.GetDeckHistory(m.themeIdx, m.deckIdx)
	m.cardIdx = cardIdx
	m.setVisibleCards()
}

func (m *Store) prevCategory() {
	if m.deckIdx > 0 {
		m.deckIdx -= 1
	} else {
		themeID := m.deck.GetThemeID(m.themeIdx)
		categories := m.deck.GetCategoriesByThemeID(themeID)

		catLength := 0
		if categories != nil {
			catLength = len(categories)
		}
		m.deckIdx = int8(catLength)
	}

	m.afterCategoryChange()
}

func (m *Store) nextPane() {
	switch m.focusPane {
	case store.PaneCards:
		m.focusPane = store.PaneDecks
	case store.PaneDecks:
		m.focusPane = store.PaneThemes
	case store.PaneThemes:
		m.focusPane = store.PaneCards
	}
}

func (m *Store) openThemeInBrowser() {
	if int(m.themeIdx) > len(m.deck.Themes) {
		return
	}

	page := m.deck.Themes[m.themeIdx].File

	if strings.TrimSpace(page) == "" {
		return
	}

	raw, err := data.Sources.ReadFile("sources/" + page)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading the page %q, err:%q\n", page, err)
		return
	}

	var base string
	base, err = os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}

	sourcePath := filepath.Join(base, "sources")
	if err := os.MkdirAll(sourcePath, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "cannot create path %q, err: %q\n", sourcePath, err)
	}

	fullContentPath := filepath.Join(sourcePath, page)

	if err := os.WriteFile(fullContentPath, raw, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "error writing content to %s, err: %q\n", fullContentPath, err)
		return
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", fullContentPath)
	case "linux":
		cmd = exec.Command("xdg-open", fullContentPath)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", fullContentPath)
	default:
		fmt.Fprintf(os.Stderr, "open: unsupported OS")
	}

	if err := cmd.Start(); err != nil {
		// Skip displaying err. it content
		return
	}
	go func() {
		_ = cmd.Wait()
	}()
}

func (m *Store) swapFavoriteView() {
	if !m.viewFavorites && len(m.userData.SavedCards) == 0 {
		return
	}

	m.viewFavorites = !m.viewFavorites
	m.showBack = false

	if m.viewFavorites {
		lastFav := max(m.userData.LastFavoriteCard, 0)
		lastSaved := max(len(m.userData.SavedCards)-1, 0)
		m.cardIdx = min(lastFav, lastSaved)
		m.visibleCards = m.userData.SavedCards
	} else {
	searchLoop:
		for _, h := range m.userData.History {
			if h.ThemeID == m.themeIdx {
				m.cardIdx = h.LastCardIndex
				m.deckIdx = h.LastDeckIndex
				break searchLoop
			}
		}
		m.setVisibleCards()
	}
	m.persistView()
}
