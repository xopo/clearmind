package clearmind

import g "vendor/glossy"

on_key :: proc(s: ^StoreContext, e: g.Key_Event) -> g.Next {
	switch {
	case g.is_rune(e, 'q'), g.is_rune(e, 'c', ctrl = true):
		save(s, true)
		return .Quit
	case e.key == .Tab:
		set_focus(s, cycle(s.focus))
	case e.key == .Backtab:
		set_focus(s, cycle(s.focus, -1))
	case g.is_rune(e, ' '):
		s.turn = !s.turn

	case g.is_rune(e, '1'):
		set_focus(s, .Card)
	case g.is_rune(e, '2'):
		set_focus(s, .Decks)
	case g.is_rune(e, '3'):
		set_focus(s, .Stages)

	case e.key == .Down, g.is_rune(e, 'j'):
		if s.favorite_view {
			return .Continue
		}

		s.turn = false
		if s.focus == .Stages {
			cycle_stages(s)
		} else {
			cycle_decks(s)
		}
		save(s)
	case e.key == .Up, g.is_rune(e, 'k'):
		if s.favorite_view {
			return .Continue
		}

		if s.focus == .Stages {
			cycle_stages(s, -1)
		} else {
			cycle_decks(s, -1)
		}
		save(s)
	case e.key == .Left, g.is_rune(e, 'h'):
		s.turn = false
		cycle_cards(s, -1)
		save(s)
	case e.key == .Right, g.is_rune(e, 'l'):
		s.turn = false
		cycle_cards(s)
		save(s)
	case g.is_rune(e, 's'):
		save_favorite(s)
	case g.is_rune(e, 'd'):
		empty := delete_favorite(s)
		if s.favorite_view && empty {
			toggle_favorite_view(s)
		}

	case g.is_rune(e, 'f'):
		if !s.favorite_view && len(s.state.favorite) == 0 {
			return .Continue
		}
		toggle_favorite_view(s)
	}
	return .Continue
}

set_focus :: proc(s: ^StoreContext, target: Pane) {
	if !s.favorite_view {
		s.focus = target
	}
}


cycle_cards :: proc(s: ^StoreContext, direction := 1) {
	cards := s.favorite_view ? s.state.favorite : deck_cards(s)
	switch {
	case s.card_idx + direction < 0:
		s.card_idx = len(cards) - 1
	case s.card_idx + direction > len(cards) - 1:
		s.card_idx = 0
	case:
		s.card_idx += direction
	}

}

// cycle_decks and update cards to history or 0
cycle_decks :: proc(s: ^StoreContext, direction := 1) {
	decks := stage_content(s).decks
	switch {
	case s.deck + direction < 0:
		s.deck = len(decks) - 1
	case s.deck + direction > len(decks) - 1:
		s.deck = 0
	case:
		s.deck += direction
	}
	h := get_history_deck(s)
	s.card = h.card
	s.card_idx = h.card
}

// cycle_stages and update deck/card to history value or 0
cycle_stages :: proc(s: ^StoreContext, direction := 1) {
	switch {
	case s.stage + direction < 0:
		s.stage = len(s.data.stages) - 1
	case s.stage + direction > len(s.data.stages) - 1:
		s.stage = 0
	case:
		s.stage += direction
	}

	history := get_history_stage(s)

	s.deck = history.deck
	s.card = history.card
	s.card_idx = history.card
}
