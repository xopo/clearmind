// Package disk - will save to user profile
package disk

import (
	"encoding/json"
	"os"
	"path/filepath"

	"clearmind/internal/store"
)

const (
	CustomDeckID = 0
	appName      = "clearmind"
)

type UserData struct {
	LastCardIndex int          `json:"last_card_index"`
	LastDeck      int8         `json:"last_deck"`  // index based
	LastTheme     int8         `json:"last_theme"` // index based
	SavedCards    []store.Card `json:"saved_cards"`
}

// SetTheme and reset LastDeck and last card index
func (ud *UserData) SetTheme(idx int8) {
	ud.LastTheme = idx
	ud.LastDeck = 0
	ud.LastCardIndex = 0
}

// SetDeck and reset last card index
func (ud *UserData) SetDeck(idx int8) {
	ud.LastDeck = idx
	ud.LastCardIndex = 0
	_ = Save(*ud)
}

func (ud *UserData) SetCard(idx int) {
	ud.LastCardIndex = idx
	_ = Save(*ud)
}

func (ud *UserData) AddCard(card store.Card) {
	for _, c := range ud.SavedCards {
		if c.Front == card.Front {
			return
		}
	}

	card.Category = CustomDeckID
	ud.SavedCards = append(ud.SavedCards, card)

	_ = Save(*ud)
}

func (ud *UserData) RemoveCard(card store.Card) {
	var keepCards []store.Card
	for _, c := range ud.SavedCards {
		if c.Front == card.Front {
			continue
		} else {
			keepCards = append(keepCards, card)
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

func Load() (UserData, error) {
	path, err := dataPath()
	if err != nil {
		return UserData{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			userData := UserData{
				LastDeck:   -1,
				SavedCards: []store.Card{},
			}

			if err := Save(userData); err != nil {
				return UserData{}, err
			}

			return userData, nil
		}
		return UserData{}, err
	}

	var userData UserData

	if err := json.Unmarshal(data, &userData); err != nil {
		return UserData{}, err
	}

	if userData.SavedCards == nil {
		userData.SavedCards = []store.Card{}
	}

	return userData, nil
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

func GetUserData() UserData {
	data, err := Load()
	if err != nil {
		return UserData{LastDeck: -1, LastTheme: -1, SavedCards: []store.Card{}}
	}

	return data
}
