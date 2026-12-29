package glossy

import "core:fmt"
import "core:testing"

@(test)
test_render_plain_text_is_unchanged :: proc(t: ^testing.T) {
	testing.expect_value(t, render_box({}, "hello"), "hello")
	testing.expect_value(t, render_box({}, "\e[31mWorld\e[0m"), "\e[31mWorld\e[0m")
}

@(test)
test_render_borders :: proc(t: ^testing.T) {
	testing.expect_value(
		t,
		render_box({border = .Normal}, "hi"),
		"┌──┐\n│hi│\n└──┘",
	)
	{
		testing.expect_value(
			t,
			render_box({border = .Rounded}, "hi"),
			"╭──╮\n│hi│\n╰──╯",
		)

	}

}

@(test)
test_render_border_top_with_text :: proc(t: ^testing.T) {
	clear_screen()
	left_box := box("some content", .Normal, .Green, title = "Deck 1/19 [Front]")
	testing.expect_value(
		t,
		left_box,
		"\e[32m┌─Deck 1/19 [Front]─┐\e[0m\n\e[32m│\e[0m some content      \e[32m│\e[0m\n\e[32m└───────────────────┘\e[0m",
	)
	right_box := box("some content", .Normal, .Green, title = "\e[31mDeck 2/19 [Front]\e[0m")
	testing.expect_value(
		t,
		right_box,
		"\e[32m┌─\e[31mDeck 2/19 [Front]\e[0m\e[32m\e[0m\e[32m─\e[0m\e[32m┐\e[0m\n\e[32m│\e[0m some content      \e[32m│\e[0m\n\e[32m└───────────────────┘\e[0m",
	)


	left_box1 := box("some content", .Normal, .Green, title = "abcd")
	testing.expect_value(
		t,
		left_box1,
		"\e[32m┌─abcd─────────┐\e[0m\n\e[32m│\e[0m some content \e[32m│\e[0m\n\e[32m└──────────────┘\e[0m",
	)
	right_box1 := box("some content", .Normal, .Green, title = "a\e[31mb\e[0mc\e[34;4me\e[0md")
	testing.expect_value(
		t,
		right_box1,
		"\e[32m┌─a\e[31mb\e[0m\e[32mc\e[34;4me\e[0m\e[32md────────\e[0m\e[32m┐\e[0m\n\e[32m│\e[0m some content \e[32m│\e[0m\n\e[32m└──────────────┘\e[0m",
	)
}

@(test)
render_partial_border_drop_corners :: proc(t: ^testing.T) {
	testing.expect_value(
		t,
		render_box({border = .Normal, border_off = {.Left, .Right}}, "hi"),
		"──\nhi\n──",
	)
	testing.expect_value(
		t,
		render_box({border = .Normal, border_off = ALL_SIDES}, "hello"),
		"hello",
	)
}

@(test)
render_alignment_inside_a_width :: proc(t: ^testing.T) {
	testing.expect_value(t, render_box({width = 6, align_h = .Left}, "ab"), "ab    ")
	testing.expect_value(t, render_box({width = 6, align_h = .Center}, "ab"), "  ab  ")
	testing.expect_value(t, render_box({width = 6, align_h = .Right}, "ab"), "    ab")
}

@(test)
render_wraps_to_width :: proc(t: ^testing.T) {
	testing.expect_value(t, render_box({width = 5}, "aa bb cc"), "aa bb\ncc   ")
}

@(test)
render_pads_to_height :: proc(t: ^testing.T) {
	testing.expect_value(t, render_box({height = 2}, "a"), "a\n ")
}

@(test)
test_join_horizontal :: proc(t: ^testing.T) {
	testing.expect_value(t, join_horizontal(.Top, "a\nb\nc", "x"), "ax\nb \nc ")
}
