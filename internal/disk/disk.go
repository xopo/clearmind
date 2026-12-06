// Package disk - will save to user profile
package disk

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"clearmind/internal/store"
)

const (
	CustomDeckID = 0
	appName      = "clearmind"
)

type History struct {
	LastDeckIndex int8 `json:"last_deck"`
	LastCardIndex int  `json:"last_card_index"` // index based
	ThemeID       int8 `json:"theme_id"`
}

type UserData struct {
	LastTheme        int8         `json:"last_theme"` // index based
	LastDeck         int8         `json:"last_deck"`
	ShowFavorite     bool         `json:"show_favorites"`
	History          []History    `json:"history"`
	LastFavoriteCard int          `json:"last_favorite"`
	SavedCards       []store.Card `json:"saved_cards"`
}

func (ud UserData) LastHistory() (entry History, found bool) {
	for _, h := range ud.History {
		if h.ThemeID == ud.LastTheme && h.LastDeckIndex == ud.LastDeck {
			return h, true
		}
	}
	return
}

func (ud UserData) ShowFavoriteView() bool {
	return ud.ShowFavorite
}

func (ud *UserData) UpdateFavoriteCard(idx int) {
	ud.LastFavoriteCard = idx

	if err := Save(*ud); err != nil {
		fmt.Fprintln(os.Stderr, "Problem saving history", err)
	}
}

func (ud *UserData) PersistView(favoriteView bool) {
	ud.ShowFavorite = favoriteView
	if err := Save(*ud); err != nil {
		fmt.Fprintln(os.Stderr, "Problem saving history", err)
	}
}

// UpdateDeckHistory always save history to top
func (ud *UserData) UpdateDeckHistory(h History) {
	// find same history element
	existingIdx := slices.IndexFunc(ud.History, func(item History) bool {
		return item.ThemeID == h.ThemeID && item.LastDeckIndex == h.LastDeckIndex
	})

	if existingIdx > -1 {
		// delete from old slice
		ud.History = slices.Delete(ud.History, existingIdx, existingIdx+1)
	}

	// Append all other after this updated history element
	ud.History = append([]History{h}, ud.History...)

	ud.LastDeck = h.LastDeckIndex
	ud.LastTheme = h.ThemeID
	if err := Save(*ud); err != nil {
		fmt.Fprintln(os.Stderr, "Problem saving history", err)
	}
}

func (ud *UserData) GetDeckHistory(themeID, deckIdx int8) int {
	if deckIdx == 0 {
		// All Cards virtual deck has no history
		return 0
	}

	for _, h := range ud.History {
		if h.ThemeID == themeID && h.LastDeckIndex == deckIdx {
			return h.LastCardIndex
		}
	}

	return 0
}

// GetThemeState get first form history - is not accurate but it is what it is
func (ud *UserData) GetThemeState(themeIdx int8) (deckIdx int8, cardIdx int) {
	for _, h := range ud.History {
		if h.ThemeID == themeIdx {
			return h.LastDeckIndex, h.LastCardIndex
		}
	}
	return 0, 0
}

// AddCard to Favorites. It will always be the last in order to find it quickly
func (ud *UserData) AddCard(card store.Card) {
	for _, c := range ud.SavedCards {
		if c.Front == card.Front {
			return
		}
	}

	card.Category = CustomDeckID
	cards := []store.Card{card}

	cards = append(cards, ud.SavedCards...)

	ud.SavedCards = cards

	_ = Save(*ud)
}

func (ud *UserData) RemoveCard(card store.Card) {
	var keepCards []store.Card
	for _, c := range ud.SavedCards {
		if c.Front != card.Front {
			keepCards = append(keepCards, c)
		}
	}

	ud.SavedCards = keepCards

	_ = Save(*ud)
}

func dataPath() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	appDir := filepath.Join(config, appName)
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", err
	}

	return filepath.Join(appDir, appName+".json"), nil
}

func Load() (*UserData, error) {
	path, err := dataPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			userData := &UserData{
				SavedCards: []store.Card{},
			}

			if err := Save(*userData); err != nil {
				return nil, err
			}

			return userData, nil
		}

		return nil, err
	}

	var userData UserData

	if err := json.Unmarshal(data, &userData); err != nil {
		return nil, err
	}

	if userData.SavedCards == nil {
		userData.SavedCards = []store.Card{}
	}

	return &userData, nil
}

func Save(userData UserData) error {
	path, err := dataPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(userData, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}

func GetUserData() *UserData {
	data, err := Load()
	if err != nil {
		return &UserData{
			LastTheme:  -1,
			SavedCards: []store.Card{},
		}
	}

	return data
}
