// Package store - models used in the app
package store

// FocusPane will be 1-2-3…
type FocusPane int

const (
	PaneCards FocusPane = iota
	PaneDecks
	PaneThemes
	PaneFavorites
)

type Theme struct {
	ID    int8   `json:"id"`
	Title string `json:"title"`
	File  string `json:"file"`
}

type Category struct {
	ID    int8   `json:"id"`
	Title string `json:"title"`
}

type Card struct {
	Category int8   `json:"cat_id"`
	Back     string `json:"b"`
	Front    string `json:"f"`
}

func NewCard() Card {
	return Card{
		Category: 0,
		Back:     "Empty card",
		Front:    "Category with no cards",
	}
}

type Content struct {
	ThemeID    int8       `json:"theme_id"`
	Categories []Category `json:"categories"`
	Cards      []Card     `json:"cards"`
}

type DeckData struct {
	Themes  []Theme `json:"themes"`
	Content []Content
}

func SampleDeckData() DeckData {
	return DeckData{}
}
