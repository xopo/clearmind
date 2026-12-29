package clearmind

import "core:encoding/json"
import "core:fmt"
import "core:log"
import "core:mem"
import "core:mem/virtual"
import "core:os"
import g "vendor/glossy"

CARDS_JSON :: #load("./data/cards.json", string)
LOG_PATH :: "/tmp/clearmind.log"

main :: proc() {
	when ODIN_DEBUG {
		track: mem.Tracking_Allocator
		mem.tracking_allocator_init(&track, context.allocator)
		context.allocator = mem.tracking_allocator(&track)
		defer {
			fmt.eprintln(
				"leasks: ",
				len(track.allocation_map),
				"bad frees:",
				len(track.bad_free_array),
			)
			for _, v in track.allocation_map {
				fmt.eprintf("LEAK %d B@%v\n", v.size, v.location)
			}
			for b in track.bad_free_array {
				fmt.eprintf(" BAD FREE %p @ %v\n", b.memory, b.location)
			}
			mem.tracking_allocator_destroy(&track)
		}

		log_file, log_err := os.create(LOG_PATH)
		if log_err != nil {
			fmt.eprintln("cannot create the log file", LOG_PATH, log_err)
		}
		context.logger = log.create_file_logger(log_file)
		defer log.destroy_file_logger(context.logger)

		log.info("\n\n\n\n")
	}

	for arg in os.args[1:] {
		if is_help_arg(arg) {
			print_help()
			return
		}
	}

	app_arena: virtual.Arena
	if err := virtual.arena_init_growing(&app_arena); err != nil {
		log.errorf("cannot init arena: %q", err)
		return
	}
	defer virtual.arena_destroy(&app_arena)

	store_alloc := virtual.arena_allocator(&app_arena)


	h: Story
	disk_state := load(context.allocator)
	if len(disk_state.history) > 0 {
		h = disk_state.history[0]
	}

	ctx := StoreContext {
		stage      = h.stage,
		deck       = h.deck,
		card       = h.card,
		card_idx   = h.card,
		focus      = .Card,
		state      = disk_state,
		alloc      = store_alloc,
		heap_alloc = context.allocator,
	}
	defer destroy_history(&ctx.state, ctx.heap_alloc)


	if err := json.unmarshal_string(CARDS_JSON, &ctx.data, allocator = ctx.alloc); err != nil {
		fmt.eprintln("cards.json is mallformed:", err)
		return
	}

	cards := deck_cards(&ctx)
	if ctx.card_idx >= len(cards) {
		ctx.card_idx = 0
		if !ctx.favorite_view {
			ctx.card = 0
		}
	}

	if !g.run(&ctx, update, view) {
		fmt.eprintln("this program needs a terminal to run")
	}

}

destroy_history :: proc(h: ^History, allocator := context.allocator) {
	for f in h.favorite {
		delete(f.front, allocator)
		delete(f.back, allocator)
	}
	delete(h.favorite, allocator)
	delete(h.history, allocator)
	h^ = {}
}

update :: proc(s: ^StoreContext, event: g.Event, size: g.Size) -> g.Next {
	log.debugf("event: %w", event)
	#partial switch e in event {
	case g.Key_Event:
		return on_key(s, e)
	}
	return .Continue
}

view :: proc(s: ^StoreContext, size: g.Size) -> string {
	if size.width < MIN_SIZE.width || size.height < MIN_SIZE.height {
		msg := fmt.tprintf(
			"too small: %dx%d, need %dx%d",
			size.width,
			size.height,
			MIN_SIZE.width,
			MIN_SIZE.height,
		)
		style := pane_style(40, 10, true)
		style.align_h = .Center
		style.align_v = .Middle
		style.fg = .Yellow

		alert_box := g.render_box(style, msg)
		return g.place(size.width, size.height, .Center, .Middle, alert_box)
	}
	m := s
	pane := g.Style {
		border    = .Rounded,
		border_fg = .Gray,
		padding   = g.padding(1, 1),
		title     = "unset",
	}

	empty_block := g.render_empty(1)

	if m.favorite_view {
		return g.place(
			size.width,
			size.height,
			.Center,
			.Top,
			g.join_vertical(
				.Left,
				empty_block,
				cards_view(m, MIN_SIZE.width, MIN_SIZE.height - 2),
			),
		)

	}

	card_box := cards_view(m, CARD_W, BODY_H)
	deck_box := decks_view(m, SIDE_W, BODY_H - STAGE_H)
	stage_box := stages_view(m, SIDE_W, STAGE_H)

	right := g.join_vertical(.Left, deck_box, stage_box)
	app := g.join_horizontal(.Middle, card_box, right)

	width := g.block_width(app)

	page := g.join_vertical(.Left, empty_block, app)
	return g.place(size.width, size.height, .Center, .Top, page)
}
