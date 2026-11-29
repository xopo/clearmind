package store

import (
	"encoding/json"
	"fmt"
	"strings"

	"awakening-flashcards/internal/model"
)

func ParseCards(raw []byte) (model.DeckData, error) {
	var deck model.DeckData
	if len(strings.TrimSpace(string(raw))) == 0 {
		return deck, fmt.Errorf("parse cards: empty JSON")
	}

	if marshalErr := json.Unmarshal(raw, &deck); marshalErr != nil {
		return deck, fmt.Errorf("parse cards json: %q", marshalErr)
	}

	if validErr := validateDeck(deck); validErr != nil {
		return deck, fmt.Errorf("validate deck: %q", validErr)
	}

	return deck, nil
}

func validateDeck(deck model.DeckData) error {
	if len(deck.Cards) == 0 {
		return fmt.Errorf("no cards found")
	}

	knowCategories := make(map[int8]any, len(deck.Categories))
	for _, cat := range deck.Categories {
		knowCategories[cat.ID] = struct{}{}
	}

	for i, card := range deck.Cards {
		if strings.TrimSpace(card.Prompt) == "" || strings.TrimSpace(card.Text) == "" {
			return fmt.Errorf("card at index %d missing text or prompt", i)
		}

		if len(knowCategories) > 0 {
			if _, ok := knowCategories[card.Category]; !ok {
				return fmt.Errorf("card %d reference unknown category_id ", card.Category)
			}
		}
	}
	return nil
}
