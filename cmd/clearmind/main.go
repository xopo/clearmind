package main

import (
	"fmt"
	"log"
	"os"

	"clearmind/data"
	"clearmind/internal/app"
	"clearmind/internal/store"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	deck, parseErr := store.ParseCards(data.CardsJSON)
	if parseErr != nil {
		log.Fatal(parseErr)
	}

	p := tea.NewProgram(app.New(deck), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running TUI: %v\n", err)
		os.Exit(1)
	}
}
