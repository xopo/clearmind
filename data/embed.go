// Package data - where the content is located
package data

import _ "embed"

// CardsJSON holds the embedded flashcards
//
//go:embed cards.json
var CardsJSON []byte
