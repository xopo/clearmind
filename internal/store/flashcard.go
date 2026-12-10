// Package store - models used in the app
package store

// FocusPane will be 1-2-3…
type FocusPane int

const (
	PaneCards FocusPane = iota + 1
	PaneDecks
	PaneThemes
)

type Theme struct {
	ID    int8   `json:"id"`
	Title string `json:"title"`
	File  string `json:"file"`
}

func (t Theme) Extract() (int8, string) {
	return t.ID, t.Title
}

type Category struct {
	ID    int8   `json:"id"`
	Title string `json:"title"`
}

func (c Category) Extract() (int8, string) {
	return c.ID, c.Title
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

func (dd DeckData) GetContent(lastTheme int8) Content {
	themeID := dd.GetThemeID(lastTheme)

	var content Content
	for _, c := range dd.Content {
		if c.ThemeID == themeID {
			content = c
		}
	}

	return content
}

func (dd DeckData) GetThemeID(themeIdx int8) int8 {
	var theme Theme
	for idx, t := range dd.Themes {
		if idx == int(themeIdx) {
			theme = t
		}
	}

	return theme.ID
}

func (dd DeckData) GetCategoriesByThemeID(themeID int8) []Category {
	for _, cat := range dd.Content {
		if cat.ThemeID == themeID {
			return cat.Categories
		}
	}

	return nil
}
