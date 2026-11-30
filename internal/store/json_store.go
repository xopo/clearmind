package store

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ParseCards(raw []byte) (DeckData, error) {
	var deck DeckData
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

// validate entry is okay
func validateDeck(deck DeckData) error {
	if len(deck.Themes) == 0 || len(deck.Content) == 0 {
		return fmt.Errorf("data not found or corrupted")
	}

	for _, c := range deck.Content {
		fmt.Printf("\n\t Content %v\n ", c.ThemeID)

		if len(c.Cards) == 0 {
			return fmt.Errorf("no cards found")
		}

		knowCategories := make(map[int8]any, len(c.Categories))
		for _, cat := range c.Categories {
			knowCategories[cat.ID] = struct{}{}
		}

		for i, card := range c.Cards {
			if strings.TrimSpace(card.Back) == "" || strings.TrimSpace(card.Front) == "" {
				fmt.Printf("\n\n %#v\n", card)
				return fmt.Errorf("card at index %d missing text or prompt", i)
			}

			if len(knowCategories) > 0 {
				if _, ok := knowCategories[card.Category]; !ok {
					return fmt.Errorf("card %d reference unknown category_id ", card.Category)
				}
			}
		}

	}
	return nil
}
