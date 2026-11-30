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
	TotalCards   int
	ShowBack     bool
	Categories   []store.Category
	SelectedDeck int8
	FocusPane    store.FocusPane
	Width        int
	Height       int
}

func getSizes(width, height int) (boxWidth, boxHeight, innerWidth, innerHeight int) {
	boxWidth = max(width-1, 24)
	boxHeight = height
	innerWidth = max(boxWidth-2, 1)
	innerHeight = max(boxHeight-4, 1)

	return
}

func RenderCardPane(card store.Card, cardIdx, total int, showBack, focused bool, width, height int) string {
	bodyText := card.Text
	sideLabel := "Front"
	borderColor := InactiveColor
	cardStyle := CardBodyStyle

	if showBack {
		bodyText = card.Prompt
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

	focusTag := ""
	if focused {
		focusTag = " *"
		borderColor = ActiveColor
	}

	headerStyle := HeaderStyle
	if focused {
		headerStyle = HeaderStyle.Foreground(ActiveHeaderColor)
	}

	boxWidth, boxHeight, innerWidth, innerHeight := getSizes(width, height)

	header := headerStyle.Render(fmt.Sprintf("[1]%s Card %d/%d - %s", focusTag, displayNum, total, sideLabel))
	footer := FooterStyle.Width(boxWidth).Render("← prev ·  → next · f flip · s save · q quit")

	bodyArea := lipgloss.NewStyle().
		Width(innerWidth).
		Height(innerHeight).
		Align(lipgloss.Center, lipgloss.Center).
		Render(cardStyle.Render(bodyText))

	content := lipgloss.JoinVertical(lipgloss.Left, header, "", bodyArea, "", footer)

	return CardBoxStyle.BorderForeground(borderColor).
		Width(boxWidth).
		Height(boxHeight).
		Render(content)
}

func RenderDeckPane(list []store.Category, selectedDeck int8, focused bool, width, height int) string {
	focusTag := ""
	borderColor := InactiveColor

	if focused {
		focusTag = " *"
		borderColor = ActiveColor
	}

	deckInfo := ""
	if selectedDeck > -1 {
		deckInfo = fmt.Sprintf("%v/%d", selectedDeck+1, len(list))
	}

	headerStyle := HeaderStyle
	if focused {
		headerStyle = HeaderStyle.Foreground(ActiveHeaderColor)
	}
	header := headerStyle.Render(fmt.Sprintf("[2]%s Decks %s", focusTag, deckInfo))

	normalStyle := lipgloss.NewStyle().Foreground(InactiveColor)
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(InactiveSelectedCatColor)
	if focused {
		normalStyle = normalStyle.Foreground(ActiveHeaderColor)
		selectedStyle = selectedStyle.Foreground(AccentColor)
	}

	var rows []string
	if selectedDeck == -1 {
		rows = append(rows, selectedStyle.Render("> All Cards"))
	} else {
		rows = append(rows, normalStyle.Render("  All Cards"))
	}

	for _, cat := range list {
		if cat.ID == selectedDeck+1 {
			rows = append(rows, selectedStyle.Render(fmt.Sprintf("> %s", cat.Title)))
		} else {
			rows = append(rows, normalStyle.Render(fmt.Sprintf("  %s", cat.Title)))
		}
	}

	boxWidth, boxHeight, innerWidth, innerHeight := getSizes(width, height)

	body := strings.Join(rows, "\n")
	footer := FooterStyle.Width(boxWidth).Render("↑ up · ↓ down")
	bodyArea := lipgloss.NewStyle().
		Width(innerWidth).
		Height(innerHeight).
		Align(lipgloss.Left, lipgloss.Top).
		Render(body)

	content := lipgloss.JoinVertical(lipgloss.Left, header, "", bodyArea, "", footer)

	return CardBoxStyle.BorderForeground(borderColor).
		Width(boxWidth).
		Height(boxHeight).
		Render(content)
}

func RednderSplitView(view ViewState) string {
	totalW := max(view.Width, 50)
	totalW = min(totalW, 150)
	deckW := max(totalW/3, 40)
	deckW = min(deckW, 40)
	cardW := max(totalW-deckW-2, 26)
	paneH := len(view.Categories) + 5

	deckPane := RenderDeckPane(
		view.Categories,
		view.SelectedDeck,
		view.FocusPane == store.PaneDecks,
		deckW, paneH,
	)

	cardPane := RenderCardPane(
		view.Card,
		view.CardIdx,
		view.TotalCards,
		view.ShowBack,
		view.FocusPane == store.PaneCards,
		cardW, paneH)

	content := lipgloss.JoinHorizontal(lipgloss.Left, cardPane, deckPane)
	return lipgloss.Place(view.Width, view.Height, lipgloss.Center, lipgloss.Top, content)
}
