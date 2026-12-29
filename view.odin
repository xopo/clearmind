package clearmind

import "core:fmt"
import g "vendor/glossy/"

CARD_W :: 71 // card pane, borders included
SIDE_W :: 42
BODY_H :: 17
STAGE_H :: 8
MIN_SIZE :: g.Size{CARD_W + SIDE_W, BODY_H + 2}

pane_style :: proc(width, height: int, focus: bool, title := "", idx := 0) -> g.Style {
	return g.Style {
		width       = width - 2,
		height      = height - 2,
		border      = .Normal,
		border_fg   = focus ? .White : .Gray,
		// Title
		title       = title,
		//[1]-Title
		title_index = idx,
	}

}

help_style :: proc(width: int, align_h: g.Align_H) -> g.Style {
	box_style := g.Style {
		align_h    = align_h,
		border     = .Normal,
		border_off = {.Left, .Right, .Bottom},
		width      = width,
		fg         = .Gray,
		border_fg  = .Gray,
	}

	return box_style
}

help_line :: proc(text: string, width: int, align_h := g.Align_H.Center) -> string {
	style := help_style(width, align_h)
	return g.render_box(style, text)
}

fav_menu :: proc(s: ^StoreContext, is_favorite: bool) -> string {
	if len(s.state.favorite) == 0 {
		return ""
	}

	fav := is_favorite ? "✨ Fav" : "f Fav"

	return fmt.tprintf("%s ~ %d", fav, len(s.state.favorite))
}

cards_view :: proc(s: ^StoreContext, width, height: int) -> string {
	cards: []Card
	if s.favorite_view {
		cards = s.state.favorite
	} else {
		cards = deck_cards(s)
	}

	if len(cards) == 0 || s.card_idx < 0 || s.card_idx >= len(cards) {
		return " no cards found"
	}

	card := cards[s.card_idx]
	is_favorite := s.favorite_view || is_favorite_card(s, card)

	title := fmt.tprintf(
		"Card %d/%d [%s]",
		s.card_idx + 1,
		len(cards),
		s.turn ? "Entry point" : "Investigation",
	)
	has_focus := s.focus == .Card

	content_box := g.render_box(
		{
			padding = {0, 1, 0, 2},
			width = width - 4,
			height = height - 3,
			align_v = .Middle,
			align_h = .Center,
			fg = s.turn ? .Blue : .Green,
		},
		s.turn ? cards[s.card_idx].back : cards[s.card_idx].front,
	)

	box_left := g.render_box(
		help_style(width - 20, .Left),
		fmt.tprintf(
			" ← · → · [space] flip · %s · q quit",
			is_favorite ? "d del" : "s save",
		),
	)
	box_right := g.render_box(help_style(18, .Right), fav_menu(s, is_favorite))
	helper_line := g.join_horizontal(.Top, box_left, box_right)

	return g.render_box(
		pane_style(width, height, has_focus, title),
		g.join_vertical(.Left, content_box, helper_line),
	)
}

// deck_cards - returns current deck based on m.stage and m.deck
deck_cards :: proc(s: ^StoreContext) -> []Card {
	content := stage_content(s)
	if s.deck > len(content.decks) || s.deck < 0 {
		return nil
	}

	deck_id := content.decks[s.deck].id
	cards := make([dynamic]Card, allocator = context.temp_allocator)
	for c in content.cards {
		if c.deck_id == deck_id {
			append(&cards, c)
		}
	}

	return cards[:]
}
