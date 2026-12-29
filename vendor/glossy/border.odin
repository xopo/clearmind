package glossy

Border :: enum u8 {
	None,
	Normal,
	Rounded,
	Thick,
	Double,
	Ascii,
}

Side :: enum u8 {
	Top,
	Right,
	Bottom,
	Left,
}

Sides :: bit_set[Side;u8]

ALL_SIDES :: Sides{.Top, .Right, .Bottom, .Left}


Border_Chars :: struct {
	h, v:   string,
	tl, tr: string,
	bl, br: string,
}

border_chars := [Border]Border_Chars {
	.None    = {},
	.Normal  = {"─", "│", "┌", "┐", "└", "┘"},
	.Rounded = {"─", "│", "╭", "╮", "╰", "╯"},
	.Thick   = {"━", "┃", "┏", "┓", "┗", "┛"},
	.Double  = {"═", "║", "╔", "╗", "╚", "╝"},
	.Ascii   = {"-", "|", "+", "+", "+", "+"},
}
