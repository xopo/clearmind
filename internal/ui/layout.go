package ui

import (
	"fmt"
	"log"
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

func RenderCardPane(card store.Card, cardIdx, total int, showBack, focused bool, width, height int, favorites []store.Card, isFavView bool) string {
	favDisplay := ""
	cardIsFav := isFavoriteCard(card, favorites)

	if cardIsFav && !isFavView {
		favDisplay = lipgloss.NewStyle().Render("⭐️  ")
	}

	bodyText := card.Front
	sideLabel := "Front"
	borderColor := InactiveColor
	cardStyle := CardBodyStyle

	if showBack {
		bodyText = card.Back
		sideLabel = "Back"
		cardStyle = CardBodyStyle.Foreground(CardBackColor)
	}

	if total == 0 {
		bodyText = "No cards available"
	}

	displayNum := 0
	if total > 0 {
		displayNum = cardIdx + 1
	}

	headerStyle := HeaderStyle
	if focused {
		headerStyle = HeaderStyle.Foreground(ActiveHeaderColor)
	}

	boxWidth, boxHeight, innerWidth, innerHeight := getSizes(width, height)

	header := headerStyle.Render(fmt.Sprintf("[1] Card %d/%d - %s", displayNum, total, sideLabel))
	headerWidth := lipgloss.Width(header)
	savedBox := lipgloss.NewStyle().Width(boxWidth - headerWidth).Align(lipgloss.Right).Render(favDisplay)
	headerLine := lipgloss.JoinHorizontal(lipgloss.Top, header, savedBox)

	saveDelete := "s save"
	if isFavView || cardIsFav {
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
	switch focused {
	case true:
		if isFavView {
			favoriteText = "F - Back"
		} else if len(favorites) > 0 {
			favoriteText = "F - Favorites "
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

func RenderDeckPane(list []store.Category, selectedDeck int8, focused bool, width, height int) string {
	borderColor := InactiveColor

	deckInfo := ""
	if selectedDeck > -1 {
		deckInfo = fmt.Sprintf("%v/%d", selectedDeck, len(list))
	}

	headerStyle := HeaderStyle
	if focused {
		headerStyle = HeaderStyle.Foreground(ActiveHeaderColor)
	}

	normalStyle := lipgloss.NewStyle().Foreground(InactiveColor)
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(InactiveSelectedCatColor)
	if focused {
		normalStyle = normalStyle.Foreground(ActiveHeaderColor)
		selectedStyle = selectedStyle.Foreground(AccentColor)
	}

	minD, maxD := getListWindow(int(selectedDeck), len(list), 8)

	header := headerStyle.Render(fmt.Sprintf("[2] Decks %s", deckInfo))

	var rows []string
	if selectedDeck < 6 {
		if selectedDeck == 0 {
			rows = append(rows, selectedStyle.Render("> All Cards"))
		} else {
			rows = append(rows, normalStyle.Render("  All Cards"))
		}
	}

	for _, cat := range list {
		if cat.ID < int8(minD) || cat.ID > int8(maxD) {
			continue
		}
		if cat.ID == selectedDeck {
			rows = append(rows, selectedStyle.Render(fmt.Sprintf("> %s", cat.Title)))
		} else {
			rows = append(rows, normalStyle.Render(fmt.Sprintf("  %s", cat.Title)))
		}
	}

	boxWidth, boxHeight, innerWidth, _ := getSizes(width, height)

	body := strings.Join(rows, "\n")

	footerText := "↑ up · ↓ down"
	if !focused {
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

func RenderThemePane(list []store.Theme, selectedTheme int8, focused bool, width, height int) string {
	borderColor := InactiveColor

	deckInfo := ""
	if selectedTheme > -1 {
		deckInfo = fmt.Sprintf("%v/%d", selectedTheme+1, len(list))
	}

	headerStyle := HeaderStyle
	if focused {
		headerStyle = HeaderStyle.Foreground(ActiveHeaderColor)
	}
	header := headerStyle.Render(fmt.Sprintf("[3] Stage %s", deckInfo))

	normalStyle := lipgloss.NewStyle().Foreground(InactiveColor)
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(InactiveSelectedCatColor)
	if focused {
		normalStyle = normalStyle.Foreground(ActiveHeaderColor)
		selectedStyle = selectedStyle.Foreground(AccentColor)
	}

	var rows []string

	for _, t := range list {
		if t.ID == selectedTheme+1 {
			rows = append(rows, selectedStyle.Render(fmt.Sprintf("> %s", t.Title)))
		} else {
			rows = append(rows, normalStyle.Render(fmt.Sprintf("  %s", t.Title)))
		}
	}

	boxWidth, boxHeight, innerWidth, _ := getSizes(width, height)

	body := strings.Join(rows, "\n")

	footerText := "↑ / ↓ navigate · o open 🌐 "
	if !focused {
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

func renderView(view ViewState, cardWidth, deckWidth, height int, onlyCard bool) string {
	deckPane, themePane := "", ""
	if !onlyCard {
		deckPane = RenderDeckPane(
			view.Categories,
			view.DeckIndex,
			view.FocusPane == store.PaneDecks,
			deckWidth, 16,
		)

		themePane = RenderThemePane(
			view.Themes,
			view.ThemeIndex,
			view.FocusPane == store.PaneThemes,
			deckWidth, 8,
		)
	}

	cardPane := RenderCardPane(
		view.Card,
		view.CardIdx,
		view.TotalCards,
		view.ShowBack,
		view.FocusPane == store.PaneCards,
		cardWidth, height,
		view.Favorites,
		onlyCard,
	)

	rightLayout := lipgloss.JoinVertical(lipgloss.Left, deckPane, themePane)

	return lipgloss.JoinHorizontal(lipgloss.Left, cardPane, rightLayout)
}
