package main

import (
	"fmt"
	"io"
	"log"
	"os"

	"clearmind/data"
	"clearmind/internal/app"
	"clearmind/internal/store"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if len(os.Getenv("DEBUG")) > 0 {
		f, err := tea.LogToFile("/tmp/debug.log", "debug")
		if err != nil {
			fmt.Println("fatal:", err)
			os.Exit(1)
		}

		defer func() {
			if err := f.Close(); err != nil {
				log.Printf("error closing file, err: %q", err)
			}
		}()
	} else {
		log.SetOutput(io.Discard)
	}

	deck, parseErr := store.ParseCards(data.CardsJSON)
	if parseErr != nil {
		fmt.Fprintf(os.Stderr, "error parsing cards %q", parseErr)
	}

	p := tea.NewProgram(app.New(deck), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running TUI: %v\n", err)
		os.Exit(1)
	}
}
