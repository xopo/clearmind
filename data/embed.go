// Package data - where the content is located
package data

import (
	"embed"
)

// CardsJSON holds the embedded flashcards
//
//go:embed cards.json
var CardsJSON []byte

// Sources - the html version of the Themes/Stages
//
//go:embed sources/*.html
var Sources embed.FS
