package glossy

import "core:strings"
import "core:terminal/ansi"

// \e
ESC :: 0x1b

// ESC [ 0 m: - will clear all colors and attributes (underline, italic, bold)
RESET :: ansi.CSI + ansi.RESET + ansi.SGR

Color :: enum u8 {
	None,
	Black,
	Red,
	Green,
	Yellow,
	Blue,
	Magenta,
	Cyan,
	White,
	Gray,
	Orange,
	Brown,
}

Attr :: enum u8 {
	Dim,
	Italic,
	Underline,
	Bold,
	Reverse,
}

// Something cheap that can hold any/all of the attributes. to test .Dim in attrs
Attrs :: bit_set[Attr;u8]

Color_Codes :: struct {
	fg, bg: string,
}

// rodata - save as read only memory
@(rodata)
color_codes := [Color]Color_Codes {
	.None    = {"", ""},
	.Black   = {ansi.FG_BLACK, ansi.BG_BLACK},
	.Brown   = {ansi.FG_COLOR_8_BIT + ";94", ansi.FG_COLOR_8_BIT + ";94"},
	.Red     = {ansi.FG_RED, ansi.BG_RED},
	.Green   = {ansi.FG_GREEN, ansi.BG_GREEN},
	.Yellow  = {ansi.FG_YELLOW, ansi.BG_YELLOW},
	.Blue    = {ansi.FG_BLUE, ansi.BG_BLUE},
	.Magenta = {ansi.FG_MAGENTA, ansi.BG_MAGENTA},
	.Cyan    = {ansi.FG_CYAN, ansi.BG_CYAN},
	.White   = {ansi.FG_WHITE, ansi.FG_WHITE},
	.Gray    = {"90", "100"},
	.Orange  = {ansi.FG_COLOR_8_BIT + ";208", ansi.FG_COLOR_8_BIT + ";208"},
}

@(rodata)
attr_codes := [Attr]string {
	.Bold      = ansi.BOLD,
	.Dim       = ansi.FAINT,
	.Italic    = ansi.ITALIC,
	.Underline = ansi.UNDERLINE,
	.Reverse   = ansi.INVERT,
}

// sgr_open will add escape string colors /attrs to format the string boldred=\e[1;31m
build_open :: proc(fg, bg: Color, attrs: Attrs, allocator := context.temp_allocator) -> string {
	if fg == .None && bg == .None && attrs == {} {
		return ""
	}

	b := strings.builder_make(allocator)
	strings.write_string(&b, ansi.CSI)

	// procedure inside procedure
	add :: proc(b: ^strings.Builder, code: string) {
		if code == "" {
			return
		}

		// check if there is already added some attr, in which case for each atr it needs an ;
		if strings.builder_len(b^) > len(ansi.CSI) {
			strings.write_byte(b, ';')
		}
		strings.write_string(b, code)
	}

	for attr in attrs {
		add(&b, attr_codes[attr])
	}
	add(&b, color_codes[fg].fg)
	add(&b, color_codes[bg].bg)

	strings.write_string(&b, ansi.SGR)

	return strings.to_string(b)
}

// paint - apply color to a single line of text
paint :: proc(
	text: string,
	fg: Color,
	bg := Color.None,
	attrs := Attrs{},
	allocator := context.temp_allocator,
) -> string {
	open := build_open(fg, bg, attrs, allocator)
	return apply_open(text, open, allocator)
}

bold :: proc(text: string, allocator := context.temp_allocator) -> string {
	return paint(text, .None, attrs = {.Bold}, allocator = allocator)
}

// apply to a line an opening and a reset
apply_open :: proc(line, open: string, allocator := context.temp_allocator) -> string {
	if open == "" {
		return line
	}

	b := strings.builder_make(allocator)
	strings.write_string(&b, open)

	if strings.contains(line, RESET) {
		again := strings.concatenate({RESET, open}, allocator)
		fixed, _ := strings.replace_all(line, RESET, again, allocator)
		strings.write_string(&b, fixed)
	} else {
		strings.write_string(&b, line)
	}

	strings.write_string(&b, RESET)

	return strings.to_string(b)
}
