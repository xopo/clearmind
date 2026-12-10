package ui

import (
	"fmt"
	"strings"

	"clearmind/internal/store"

	"github.com/charmbracelet/lipgloss"
)

type ViewState struct {
	Card         store.Card
	CardIdx      int
	Categories   []store.Category
	DeckIndex    int8
	Favorites    []store.Card
	FavoriteView bool
	FocusPane    store.FocusPane
	Height       int
	ShowBack     bool
	ThemeIndex   int8
	Themes       []store.Theme
	TotalCards   int
	Width        int
}

type PaneView struct {
	Card                         store.Card
	CardIDX, Total               int
	ShowBack, Focused, IsFavView bool
	Width, Height                int
	Favorites                    []store.Card
}

func getSizes(width, height int) (boxWidth, boxHeight, innerWidth, innerHeight int) {
	boxWidth = max(width-1, 24)
	boxHeight = height
	innerWidth = max(boxWidth-2, 1)
	innerHeight = max(boxHeight-4, 1)

	return
}

func isFavoriteCard(card store.Card, fav []store.Card) bool {
	for _, c := range fav {
		if c.Front == card.Front && c.Back == card.Back {
			return true
		}
	}

	return false
}

func (pv PaneView) RenderCardPane() string {
	favDisplay := ""
	cardIsFav := isFavoriteCard(pv.Card, pv.Favorites)

	if cardIsFav && !pv.IsFavView {
		favDisplay = lipgloss.NewStyle().Render("⭐️  ")
	}

	bodyText := pv.Card.Front
	sideLabel := "Front"
	borderColor := InactiveColor
	cardStyle := CardBodyStyle

	if pv.ShowBack {
		bodyText = pv.Card.Back
		sideLabel = "Back"
		cardStyle = CardBodyStyle.Foreground(CardBackColor)
	}

	if pv.Total == 0 {
		bodyText = "No cards available"
	}

	displayNum := 0
	if pv.Total > 0 {
		displayNum = pv.CardIDX + 1
	}

	headerStyle := HeaderStyle
	if pv.Focused {
		headerStyle = HeaderStyle.Foreground(ActiveHeaderColor)
	}

	boxWidth, boxHeight, innerWidth, innerHeight := getSizes(pv.Width, pv.Height)

	header := headerStyle.Render(fmt.Sprintf("[1] Card %d/%d - %s", displayNum, pv.Total, sideLabel))
	headerWidth := lipgloss.Width(header)
	savedBox := lipgloss.NewStyle().Width(boxWidth - headerWidth).Align(lipgloss.Right).Render(favDisplay)
	headerLine := lipgloss.JoinHorizontal(lipgloss.Top, header, savedBox)

	saveDelete := "s save"
	if pv.IsFavView || cardIsFav {
		saveDelete = "d delete"
	}

	footerText := fmt.Sprintf(" ← prev ·  → next · [space] flip · %s · q quit", saveDelete)
	footer := FooterStyle.Width(boxWidth - 13).Render(footerText)

	bodyArea := lipgloss.NewStyle().
		Width(innerWidth).
		Height(innerHeight).
		Align(lipgloss.Center, lipgloss.Center).
		Render(cardStyle.Render(bodyText))

	favoriteText := ""
	switch pv.Focused {
	case true:
		if pv.IsFavView {
			favoriteText = "f - Back"
		} else if len(pv.Favorites) > 0 {
			favoriteText = "f - Favorites "
		}
	}

	favoritesBox := FooterStyle.Width(13).Align(lipgloss.Right).Render(favoriteText)

	footerLine := lipgloss.JoinHorizontal(lipgloss.Bottom, footer, favoritesBox)
	content := lipgloss.JoinVertical(lipgloss.Left, headerLine, "", bodyArea, "", footerLine)

	return CardBoxStyle.BorderForeground(borderColor).
		Width(boxWidth).
		Height(boxHeight).
		Render(content)
}

// getListWindow - get the margins of interval to display
// min - lower margin
// max - upper margin
// - it will only display what is visible
func getListWindow(selected, total, size int) (min, max int) {
	if total < size-1 {
		return 0, total
	}

	extra := 0
	if selected > 4 {
		extra += 1
	}

	start := selected - size/2 - extra

	// Clamp the start
	if start < 0 {
		start = 0
	}

	// Clamp the end
	if start+size > total {
		start = total - (size + extra)
	}

	return start, start + size + extra
}

func RenderSplitView(view ViewState) string {
	totalW := max(view.Width, 50)
	totalW = min(totalW, 150)
	deckW := 40
	cardW := max(totalW-deckW-2, 26)

	// @TO-DO this magic should be carefully checked
	paneH := 25
	minHeight := 24

	if view.Height < minHeight {
		return lipgloss.NewStyle().
			Width(view.Width).
			Height(view.Height).
			Align(lipgloss.Center, lipgloss.Center).
			Render("⚠️ Terminall it too small\nPlease increase your pane height")
	}

	if view.FavoriteView {
		cardW = totalW
	}
	return lipgloss.Place(
		view.Width,
		view.Height,
		lipgloss.Center,
		lipgloss.Top,
		renderView(view, cardW, deckW, paneH, view.FavoriteView),
	)
}

type Extractor interface {
	Extract() (int8, string)
}

type SideView[T Extractor] struct {
	Items         []T
	Index         int8
	Width, Height int
	Focus         bool
}

func (sv SideView[T]) RenderThemePane() string {
	borderColor := InactiveColor

	deckInfo := ""
	if sv.Index > -1 {
		deckInfo = fmt.Sprintf("%v/%d", sv.Index+1, len(sv.Items))
	}

	headerStyle := HeaderStyle
	if sv.Focus {
		headerStyle = HeaderStyle.Foreground(ActiveHeaderColor)
	}
	header := headerStyle.Render(fmt.Sprintf("[3] Stage %s", deckInfo))

	normalStyle := lipgloss.NewStyle().Foreground(InactiveColor)
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(InactiveSelectedCatColor)
	if sv.Focus {
		normalStyle = normalStyle.Foreground(ActiveHeaderColor)
		selectedStyle = selectedStyle.Foreground(AccentColor)
	}

	var rows []string

	for _, theme := range sv.Items {
		ID, title := theme.Extract()
		if ID == sv.Index+1 {
			rows = append(rows, selectedStyle.Render(fmt.Sprintf("> %s", title)))
		} else {
			rows = append(rows, normalStyle.Render(fmt.Sprintf("  %s", title)))
		}
	}

	boxWidth, boxHeight, innerWidth, _ := getSizes(sv.Width, sv.Height)

	body := strings.Join(rows, "\n")

	footerText := "↑ / ↓ navigate · o open 🌐 "
	if !sv.Focus {
		footerText = ""
	}
	footer := FooterStyle.Width(boxWidth).Align(lipgloss.Center).Render(footerText)

	bodyArea := lipgloss.NewStyle().
		Width(innerWidth).
		Align(lipgloss.Left, lipgloss.Top).
		Render(body)

	content := lipgloss.JoinVertical(lipgloss.Left, header, "", bodyArea, "", footer)

	return CardBoxStyle.BorderForeground(borderColor).
		Width(boxWidth).
		Height(boxHeight - 2).
		Render(content)
}

func (sv SideView[T]) RenderDeckPane() string {
	borderColor := InactiveColor

	deckInfo := ""
	if sv.Index > -1 {
		deckInfo = fmt.Sprintf("%v/%d", sv.Index, len(sv.Items))
	}

	headerStyle := HeaderStyle
	if sv.Focus {
		headerStyle = HeaderStyle.Foreground(ActiveHeaderColor)
	}

	normalStyle := lipgloss.NewStyle().Foreground(InactiveColor)
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(InactiveSelectedCatColor)
	if sv.Focus {
		normalStyle = normalStyle.Foreground(ActiveHeaderColor)
		selectedStyle = selectedStyle.Foreground(AccentColor)
	}

	minD, maxD := getListWindow(int(sv.Index), len(sv.Items), 8)

	header := headerStyle.Render(fmt.Sprintf("[2] Decks %s", deckInfo))

	var rows []string
	if sv.Index < 6 {
		if sv.Index == 0 {
			rows = append(rows, selectedStyle.Render("> All Cards"))
		} else {
			rows = append(rows, normalStyle.Render("  All Cards"))
		}
	}

	for _, cat := range sv.Items {
		id, title := cat.Extract()
		if id < int8(minD) || id > int8(maxD) {
			continue
		}
		if id == sv.Index {
			rows = append(rows, selectedStyle.Render(fmt.Sprintf("> %s", title)))
		} else {
			rows = append(rows, normalStyle.Render(fmt.Sprintf("  %s", title)))
		}
	}

	boxWidth, boxHeight, innerWidth, _ := getSizes(sv.Width, sv.Height)

	body := strings.Join(rows, "\n")

	footerText := "↑ up · ↓ down"
	if !sv.Focus {
		footerText = ""
	}
	footer := FooterStyle.Width(boxWidth).Align(lipgloss.Center).Render(footerText)

	bodyArea := lipgloss.NewStyle().
		Width(innerWidth).
		Align(lipgloss.Left, lipgloss.Top).
		Render(body)

	bodyAreaHeight := lipgloss.Height(bodyArea)
	space := lipgloss.NewStyle().Height(11 - bodyAreaHeight).Render("")

	content := lipgloss.JoinVertical(lipgloss.Left, header, "", bodyArea, space, footer)

	return CardBoxStyle.BorderForeground(borderColor).
		Width(boxWidth).
		Height(boxHeight).
		Render(content)
}

func renderView(view ViewState, cardWidth, deckWidth, height int, onlyCard bool) string {
	deckPane, themePane := "", ""
	if !onlyCard {
		deckPane = SideView[store.Category]{
			Items: view.Categories,
			Index: view.DeckIndex,
			Width: deckWidth, Height: 16,
			Focus: view.FocusPane == store.PaneDecks,
		}.RenderDeckPane()

		themePane = SideView[store.Theme]{
			Items: view.Themes,
			Index: view.ThemeIndex,
			Focus: view.FocusPane == store.PaneThemes,
			Width: deckWidth, Height: 8,
		}.RenderThemePane()
	}

	cardPane := PaneView{
		Card:     view.Card,
		CardIDX:  view.CardIdx,
		Total:    view.TotalCards,
		ShowBack: view.ShowBack,
		Focused:  view.FocusPane == store.PaneCards,
		Width:    cardWidth, Height: height,
		Favorites: view.Favorites,
		IsFavView: onlyCard,
	}.RenderCardPane()

	rightLayout := lipgloss.JoinVertical(lipgloss.Left, deckPane, themePane)

	return lipgloss.JoinHorizontal(lipgloss.Left, cardPane, rightLayout)
}
