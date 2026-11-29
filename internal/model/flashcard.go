// Package model - models used in the app
package model

// FocusPane will be 1-2-3...
type FocusPane int

const (
	PaneCards FocusPane = iota
	PaneDecks
)

type Category struct {
	ID    int8   `json:"id"`
	Title string `json:"title"`
}

type Card struct {
	Category int8   `json:"category"`
	Prompt   string `json:"prompt"`
	Text     string `json:"text"`
}

type DeckData struct {
	Categories []Category `json:"categories"`
	Cards      []Card     `json:"cards"`
}

func SampleDeckData() DeckData {
	return DeckData{}
}
