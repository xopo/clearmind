package ui

import (
	"fmt"
	"os"
	"strings"

	"clearmind/internal/store"

	"github.com/charmbracelet/lipgloss"
)

type ViewState struct {
	Card          store.Card
	CardIdx       int
	TotalCards    int
	ShowBack      bool
	Categories    []store.Category
	SelectedDeck  int8
	SelectedTheme int8
	FocusPane     store.FocusPane
	Themes        []store.Theme
	Width         int
	Height        int
	FavoriteView  bool
}

func getSizes(width, height int) (boxWidth, boxHeight, innerWidth, innerHeight int) {
	boxWidth = max(width-1, 24)
	boxHeight = height
	innerWidth = max(boxWidth-2, 1)
	innerHeight = max(boxHeight-4, 1)

	return
}

func RenderFavorites(card store.Card, cardIdx, total int, showBack bool, width, height int) string {
	bodyText := card.Front
	sideLabel := "Front"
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

	header := HeaderStyle.
		Foreground(ActiveHeaderColor).
		Render(fmt.Sprintf("[4] Favorite Cards %d/%d - %s", displayNum, total, sideLabel))

	footer := FooterStyle.Width(width - 13).Render(" ← prev ·  → next · f flip · r remove · q quit")

	_, boxHeight, _, innerHeight := getSizes(width, height)

	bodyArea := lipgloss.NewStyle().
		Width(width).
		Height(innerHeight).
		Align(lipgloss.Center, lipgloss.Center).
		Render(cardStyle.Render(bodyText))

	favorites := FooterStyle.Width(13).Align(lipgloss.Right).Render("ESC - back")
	footerLine := lipgloss.JoinHorizontal(lipgloss.Bottom, footer, favorites)
	content := lipgloss.JoinVertical(lipgloss.Left, header, "", bodyArea, "", footerLine)

	return CardBoxStyle.BorderForeground(InactiveColor).
		Width(width).
		Height(boxHeight).
		Render(content)
}

func RenderCardPane(card store.Card, cardIdx, total int, showBack, focused bool, width, height int) string {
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

	footerText := " ← prev ·  → next · f flip · s save · q quit"
	if !focused {
		footerText = ""
	}
	footer := FooterStyle.Width(boxWidth - 13).Render(footerText)

	bodyArea := lipgloss.NewStyle().
		Width(innerWidth).
		Height(innerHeight).
		Align(lipgloss.Center, lipgloss.Center).
		Render(cardStyle.Render(bodyText))

	favoriteText := "[4] Favorites "
	if !focused {
		favoriteText = ""
	}
	favorites := FooterStyle.Width(13).Align(lipgloss.Right).Render(favoriteText)

	footerLine := lipgloss.JoinHorizontal(lipgloss.Bottom, footer, favorites)
	content := lipgloss.JoinVertical(lipgloss.Left, header, "", bodyArea, "", footerLine)

	return CardBoxStyle.BorderForeground(borderColor).
		Width(boxWidth).
		Height(boxHeight).
		Render(content)
}

func RenderDeckPane(list []store.Category, selectedDeck int8, focused bool, width, height int) string {
	borderColor := InactiveColor

	deckInfo := ""
	if selectedDeck > -1 {
		deckInfo = fmt.Sprintf("%v/%d", selectedDeck+1, len(list))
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

	minD, maxD := getListWindow(int(selectedDeck), len(list)-1, 8)

	header := headerStyle.Render(fmt.Sprintf("[2] Decks %s", deckInfo))

	var rows []string
	if selectedDeck < 5 {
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

func getListWindow(selected, total, size int) (min, max int) {
	if total < size {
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

	var content string
	if view.FavoriteView {
		fmt.Fprintf(os.Stderr, "[Fav] with card:%d - %s\n", view.CardIdx, view.Card.Front)
		content = getFavoriteView(view, cardW+deckW, paneH)
	} else {
		fmt.Fprintf(os.Stderr, "[Norm] with card: %d - %s\n", view.CardIdx, view.Card.Front)
		content = getNormalView(view, cardW, deckW, paneH)
	}
	return lipgloss.Place(view.Width, view.Height, lipgloss.Center, lipgloss.Top, content)
}

func getFavoriteView(view ViewState, width, height int) string {
	return RenderFavorites(
		view.Card,
		view.CardIdx,
		view.TotalCards,
		view.ShowBack,
		width, height)
}

func getNormalView(view ViewState, cardWidth, deckWidth, height int) string {
	deckPane := RenderDeckPane(
		view.Categories,
		view.SelectedDeck,
		view.FocusPane == store.PaneDecks,
		deckWidth, 16,
	)

	themePane := RenderThemePane(
		view.Themes,
		view.SelectedTheme,
		view.FocusPane == store.PaneThemes,
		deckWidth, 8,
	)

	cardPane := RenderCardPane(
		view.Card,
		view.CardIdx,
		view.TotalCards,
		view.ShowBack,
		view.FocusPane == store.PaneCards,
		cardWidth, height)

	rightLayout := lipgloss.JoinVertical(lipgloss.Left, deckPane, themePane)

	return lipgloss.JoinHorizontal(lipgloss.Left, cardPane, rightLayout)
}
