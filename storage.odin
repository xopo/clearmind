package clearmind
import "core:log"
import "core:mem"

Stage :: struct {
	id:    int,
	title: string,
}

Deck :: struct {
	id:    int,
	title: string,
}

Card :: struct {
	// deck_id = 0 Favorite, all the rest > 0
	deck_id: int `json:"cat_id"`,
	front:   string `json:"f"`,
	back:    string `json:"b"`,
}

Content :: struct {
	stage_id: int `json:"theme_id"`,
	decks:    []Deck `json:"categories"`,
	cards:    []Card,
}

Data :: struct {
	stages:  []Stage `json:"themes"`,
	content: []Content,
}

StoreContext :: struct {
	data:              Data,
	stage, deck, card: int, // what is selected: indices not pointers
	focus:             Pane,
	turn:              bool,
	favorite_view:     bool,
	card_idx:          int, // this is used to cycle cards since we can cycle deck_cards and fav_cards
	state:             History, // the stored state, as it will be saved to disk
	alloc:             mem.Allocator,
	heap_alloc:        mem.Allocator, // a dinamic bloc of mem, where we can allocate and clean
}

Pane :: enum {
	Card,
	Decks,
	Stages,
}

stage_content :: proc(s: ^StoreContext) -> Content {
	stage_id := s.data.stages[s.stage].id
	for content in s.data.content {
		if content.stage_id == stage_id {
			return content
		}
	}

	return {}
}

cycle :: proc(p: Pane, direction := 1) -> Pane {
	count := len(Pane)
	direction := direction > 0 ? direction : count + direction
	return Pane((int(p) + direction) % count)
}

toggle_favorite_view :: proc(s: ^StoreContext) {
	s.favorite_view = !s.favorite_view
	if s.favorite_view {
		s.card_idx =
			s.state.last_favorite < 0 || s.state.last_favorite >= len(s.state.favorite) ? 0 : s.state.last_favorite
	} else {
		s.card_idx = s.card
	}
}
