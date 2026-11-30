// Package disk - will save to user profile
package disk

import (
	"encoding/json"
	"os"
	"path/filepath"

	"clearmind/internal/store"
)

const (
	appName      = "clearmind"
	CustomDeckID = 127
)

type UserData struct {
	LastDeck      int8         `json:"last_deck"`
	LastCardIndex int          `json:"last_card_index"`
	SavedCards    []store.Card `json:"saved_cards"`
}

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
		if c.Text == card.Text {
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
		if c.Text == card.Text {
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
		return UserData{LastDeck: -1, SavedCards: []store.Card{}}
	}

	return data
}
