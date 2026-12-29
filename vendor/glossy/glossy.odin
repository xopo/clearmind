package glossy

import "core:fmt"

Color_Set :: bit_set[Color]

main :: proc() {
	clear_screen()

	// title: Style = {
	// 	padding    = padding(3),
	// 	align_h    = .Center,
	// 	attrs      = {.Bold},
	// 	fg         = .Orange,
	// 	border     = .Normal,
	// 	border_off = {.Top, .Left, .Right},
	// 	border_fg  = .Gray,
	// }
	//
	// text := "1Boxes wrap \e[32;1mtheir text to the width you\e[0m \e[31mgave them\e[0m"
	// left_box := box(text, .Normal, .Green, title = "a\e[34;4mbc\e[0md")
	// right_box := box("some content", .Normal, .Green, title = "\e[31mabd\e[0m")
	// fmt.println(join_horizontal(.Top, left_box, right_box))
	// left_box1 := box("some content", .Normal, .Green, title = "abcd")
	// right_box1 := box("some content", .Normal, .Green, title = "a\e[31mb\e[0mc\e[34;4me\e[0md")

	text := "2Boxes wrap \e[32;1mtheir text to the width you\e[0m \e[31mgave them\e[0m"
	base := Style {
		width     = 34,
		padding   = padding(1, 8),
		border    = .Rounded,
		border_fg = .Gray,
		title     = "Deck 1/19 [Front]",
	}


	left_s := base
	left_s.bg = .Gray
	left_s.fg = .Black
	left_box := render_box(left_s, text)
	fmt.printfln(join_horizontal(.Top, left_box, ""))


}

main_ :: proc() {
	defer free_all(context.temp_allocator)
	clear_screen()

	dark_colors := Color_Set{.Red, .Black, .Blue}
	fmt.println(paint("\n\nColors\n", .None, attrs = {.Bold}))
	colors := [?]Color {
		.Black,
		.Red,
		.Green,
		.Yellow,
		.Blue,
		.Magenta,
		.Cyan,
		.White,
		.Gray,
		.Orange,
	}

	for c in colors {
		label := fmt.tprintf(" %-8v ", c)
		fmt.print(paint(label, c not_in dark_colors ? .Black : .White, c), "")
	}

	fmt.println()
	fmt.println(
		paint("bold", .Red, attrs = {.Bold}),
		paint("dim", .Green, attrs = {.Dim}),
		paint("italic", .Yellow, attrs = {.Italic}),
		paint("underline", .Cyan, attrs = {.Underline}),
		paint("reverse", .Magenta, attrs = {.Reverse}),
	)
	fmt.println()

	borders := [?]Border{.Normal, .Rounded, .Thick, .Double, .Ascii}
	boxes: [len(borders)]string
	for b, i in borders {
		boxes[i] = box(fmt.tprint(b), b, .Cyan)
	}
	fmt.println(join_horizontal(.Top, ..boxes[:]))
	fmt.println()

	fmt.println(
		join_horizontal(
			.Top,
			box("bibi", .Normal, .Green),
			blank(3, 1),
			box("bobo", .Rounded, .Red),
		),
	)

	base := Style {
		width     = 34,
		padding   = padding(1, 8),
		border    = .Rounded,
		border_fg = .Gray,
	}

	fmt.println(render_box(base, "text without join other boxes"))

	left, center, right := base, base, base
	left.align_h = .Left
	left.bg = .Gray
	left.fg = .Black
	left.title = " Left align "
	center.align_h = .Center
	center.border = .Thick
	center.border_fg = .Blue
	center.fg = .Orange
	center.title = " Center align "
	right.align_h = .Right
	right.fg = .Yellow
	right.bg = .Blue
	right.title = " Right align "

	text := "Boxes wrap \e[32;1mtheir text to the width you\e[0m \e[31mgave them\e[0m"

	fmt.printfln(text)
	fmt.println(
		join_horizontal(
			.Top,
			render_box(left, text),
			render_box(center, text),
			render_box(right, text),
		),
	)

	title: Style = {
		padding    = padding(0, 3),
		align_h    = .Center,
		attrs      = {.Bold},
		fg         = .Orange,
		border     = .Normal,
		border_off = {.Top, .Left, .Right},
		border_fg  = .Gray,
	}
	fmt.println(render_box(title, "glossy"))


	left_box := box("some content", .Normal, .Green, title = "Deck 1/19 [Front]")
	right_box := box("some content", .Normal, .Green, title = "\e[31mDeck 1/19 [Front]\e[0m")
	fmt.println(join_vertical(.Left, left_box, right_box))


	left_box1 := box("some content", .Normal, .Green, title = "abcd")
	right_box1 := box("some content", .Normal, .Green, title = "a\e[31mb\e[0mc\e[34;4me\e[0md")
	fmt.println(join_vertical(.Left, left_box1, right_box1))

	fmt.println(render_box({border = .Normal}, "hi"))

	fmt.printfln("%q", render_box({height = 3}, "[a]"))
}


clear_screen :: proc() {
	// Clear screen and move cursor to top-left
	fmt.print("\e[2J\e[H")
}
