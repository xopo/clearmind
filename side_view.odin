package clearmind

import "core:fmt"
import g "vendor/glossy"

Inf :: struct {
	t, a, c, h, d: int,
}

//get_limit
//@total = total number of entries
//@active = index of active entry in the list
//@count = total number of visible entries
get_limit :: proc(total, active: int, count := 5) -> (min_limit, max_limit: int) {
	// max_limit is excluseive
	if total <= 0 || count <= 0 {
		return 0, 0
	}

	visible := min(count, total)
	min_limit = max(0, min(active - count / 2, total - visible))
	return min_limit, min_limit + visible
}

list_view :: proc(entries: []$T, active_entry, height: int, focus: bool) -> string {
	lines := make([dynamic]string, context.temp_allocator)
	min, max := get_limit(len(entries), active_entry)
	for entry, i in entries {
		if i < min || i >= max {
			continue
		}
		if i == active_entry {
			append(
				&lines,
				g.paint(
					fmt.tprintf("> %s", entry.title),
					focus ? .Yellow : .Brown,
					attrs = {focus ? .Bold : .Dim},
				),
			)
		} else {
			append(&lines, g.paint(fmt.tprintf("  %s", entry.title), focus ? .White : .Gray))
		}
	}
	return g.render_box({height = height}, g.join_vertical(.Left, ..lines[:]))
}

decks_view :: proc(s: ^StoreContext, width, height: int) -> string {
	decks := stage_content(s).decks
	title := fmt.tprintf("Deck %d/%d", s.deck + 1, len(decks))
	has_focus := s.focus == .Decks

	deck_style := pane_style(width, height, has_focus, title, 2)
	deck_style.padding = {1, 0, 0, 0}

	helper := has_focus ? help_line("↑ up · ↓ down", width - 2) : g.render_empty(2)
	content_box := list_view(decks, s.deck, 5, has_focus)

	return g.render_box(deck_style, g.join_vertical(.Left, content_box, helper))
}

stages_view :: proc(s: ^StoreContext, width, height: int) -> string {
	title := fmt.tprintf("Stage %d/%d", s.stage + 1, len(s.data.stages))
	has_focus := s.focus == .Stages

	stage_style := pane_style(width, height, has_focus, title, 3)
	stage_style.padding = {1, 0, 0, 0}

	helper := has_focus ? help_line("↑ up · ↓ down", width - 2) : g.render_empty(2)
	content_box := list_view(s.data.stages, s.stage, height - 5, has_focus)

	return g.render_box(stage_style, g.join_vertical(.Left, content_box, helper))
}
