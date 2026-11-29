// Package storage - will save to user profile
package storage

import (
	"encoding/json"
	"os"
	"path/filepath"

	"cleramind/internal/store"
)

const appName = "clearmind"

type UserData struct {
	LastDeck      int8         `json:"last_deck"`
	LastCardIndex int          `json:"last_card_index"`
	SavedCards    []store.Card `json:"saved_cards"`
}

func dataPath() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	appDir := filepath.Join(config, appName)
	if err := os.Mkdir(appDir, 0o755); err != nil {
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

	data, err := json.MarshalIndent(userData, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
