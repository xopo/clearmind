package ui

import (
	"fmt"
	"strings"

	"awakening-flashcards/internal/model"

	"github.com/charmbracelet/lipgloss"
)

type ViewState struct {
	Card         model.Card
	CardIdx      int
	TotalCards   int
	ShowBack     bool
	Categories   []model.Category
	SelectedDeck int8
	FocusPane    model.FocusPane
	Width        int
	Height       int
}

func getSizes(width, height int) (int, int, int, int) {
	boxW := max(width-4, 24)
	boxH := max(height-4, 8)
	innerW := max(boxW-6, 12)
	innerH := max(boxH-6, 1)

	return boxW, boxH, innerW, innerH
}

func RenderCardPane(card model.Card, cardIdx, total int, showBack, focused bool, width, height int) string {
	bodyText := card.Text
	sideLabel := "Front"
	borderColor := InactiveBorderColor

	if showBack {
		bodyText = card.Prompt
		sideLabel = "Back"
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
		borderColor = ActiveBorderColor
	}

	header := HeaderStyle.Render(fmt.Sprintf("[1]%s Card %d/%d - %s", focusTag, displayNum, total, sideLabel))
	footer := FooterStyle.Render("← prev ·  → next · q / ctrl+c: quit")

	boxWidth, boxHeight, innerWidth, innerHeight := getSizes(width, height)

	centeredBody := lipgloss.NewStyle().
		Width(innerWidth).
		Height(innerHeight).
		Align(lipgloss.Center, lipgloss.Center).
		Render(CardBodyStyle.Render(bodyText))

	content := lipgloss.JoinVertical(lipgloss.Left, header, centeredBody, footer)

	return CardBoxStyle.BorderForeground(borderColor).
		Width(boxWidth).
		Height(boxHeight).
		Render(content)
}

func RenderDeckPane(list []model.Category, selectedDeck int8, focused bool, width, height int) string {
	focusTag := ""
	borderColor := InactiveBorderColor

	if focused {
		focusTag = " *"
		borderColor = ActiveBorderColor
	}

	boxWidth, boxHeight, _, _ := getSizes(width, height)

	deckInfo := ""
	if selectedDeck > -1 {
		deckInfo = fmt.Sprintf("%v/%d", selectedDeck+1, len(list))
	}
	header := HeaderStyle.Render(fmt.Sprintf("[2]%s Decks %s", focusTag, deckInfo))

	normalStyle := lipgloss.NewStyle()
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(AccentColor)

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

	body := strings.Join(rows, "\n")
	footer := FooterStyle.Render("↑ up · ↓ down")

	content := lipgloss.JoinVertical(lipgloss.Left, header, "", body, "", footer)

	return CardBoxStyle.BorderForeground(borderColor).
		Width(boxWidth).
		Height(boxHeight).
		Render(content)
}

func RednderSplitView(view ViewState) string {
	totalW := max(view.Width, 50)
	totalH := max(view.Height, 10)
	deckW := max(totalW/3, 22)
	deckW = min(deckW, 36)
	cardW := max(totalW-deckW-2, 26)
	paneH := max(totalH-2, 8)

	deckPane := RenderDeckPane(
		view.Categories,
		view.SelectedDeck,
		view.FocusPane == model.PaneDecks,
		deckW, paneH,
	)

	cardPane := RenderCardPane(
		view.Card,
		view.CardIdx,
		view.TotalCards,
		view.ShowBack,
		view.FocusPane == model.PaneCards,
		cardW, paneH)

	return lipgloss.JoinHorizontal(lipgloss.Left, cardPane, deckPane)
}
