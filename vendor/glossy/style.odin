package glossy

import "base:intrinsics"
import "core:fmt"
import "core:log"
import "core:mem"
import "core:strings"
Align_H :: enum u8 {
	Left,
	Center,
	Right,
}

Align_V :: enum u8 {
	Top,
	Middle,
	Bottom,
}

// this is to be sure alignment order do not change
#assert(int(Align_H.Left) == int(Align_V.Top))
#assert(int(Align_H.Center) == int(Align_V.Middle))
#assert(int(Align_H.Right) == int(Align_V.Bottom))

// if there is a gap , it will split in before and after, so that text can be arranged
// $E make sthis a polymorphic proc, it works for any enum
split_gap_before_and_after :: proc(
	gap: int,
	align: $E,
) -> (
	before, after: int,
) where intrinsics.type_is_enum(E) {
	switch int(align) {
	case 0:
		return 0, gap
	case 1:
		return gap / 2, gap - gap / 2
	case:
		return gap, 0
	}
}

Padding :: struct {
	top, right, bottom, left: int,
}

padding_horizontal_vertical :: proc(vertical, horizontal: int) -> Padding {
	return {vertical, horizontal, vertical, horizontal}
}

padding_uniform :: proc(padding: int) -> Padding {
	return {padding, padding, padding, padding}
}

padding :: proc {
	padding_horizontal_vertical,
	padding_uniform,
}

// Default Style
// all is set to 0
Style :: struct {
	fg, bg:        Color,
	attrs:         Attrs,
	width, height: int,
	align_h:       Align_H,
	align_v:       Align_V,
	padding:       Padding,
	border:        Border,
	border_off:    Sides,
	border_fg:     Color,
	border_bg:     Color,
	title:         string,
	title_index:   int,
}

// render = lays out text accoding to style
render_box :: proc(style: Style, text: string, allocator := context.temp_allocator) -> string {
	text := text // shaddow text so we can mutate if needed
	if strings.contains_rune(text, '\t') {
		text, _ = strings.replace_all(text, "\t", "    ", allocator)
	}

	pad := style.padding
	content_w := max(style.width - pad.left - pad.right, 0) if style.width > 0 else 0
	if content_w > 0 {
		text = wrap(text, content_w, allocator)
	}

	lines, widest := block_lines(text, allocator)
	// take into account the title
	widest = max(widest, display_width_of_string(style.title))
	content_w = max(content_w, widest)
	row_w := pad.left + content_w + pad.right

	extra := max(style.height - pad.top - pad.bottom - len(lines), 0)
	fill_top, fill_bottom := split_gap_before_and_after(extra, style.align_v)

	open := build_open(style.fg, style.bg, style.attrs, allocator)
	blank := apply_open(spaces(row_w, allocator), open, allocator)

	rows := make([dynamic]string, 0, len(lines) + pad.top + pad.bottom + extra, allocator)
	for _ in 0 ..< pad.top + fill_top {
		append(&rows, blank)
	}

	for line in lines {
		fitted := fit_line(line, content_w, style.align_h, pad.left, pad.right, allocator)
		append(&rows, apply_open(fitted, open, allocator))
	}

	for _ in 0 ..< fill_bottom + pad.bottom {
		append(&rows, blank)
	}

	if style.border != .None && style.border_off != ALL_SIDES {
		add_border(&rows, style, row_w, allocator)
	}

	return strings.join(rows[:], "\n", allocator)
}

render_empty :: proc(height: int) -> string {
	return render_box({height = height}, "")
}

// a string of n spaces
spaces :: proc(n: int, allocator := context.temp_allocator) -> string {
	return strings.repeat(" ", n, allocator)
}

// fit_line pads one line to `width` accoding to the alignment
fit_line :: proc(
	line: string,
	width: int,
	align: Align_H,
	pad_left, pad_right: int,
	allocator: mem.Allocator,
) -> string {
	gap := width - display_width_of_string(line)
	left, right := split_gap_before_and_after(gap, align)

	b := strings.builder_make(allocator)
	write_space(&b, pad_left + left)
	strings.write_string(&b, line)
	write_space(&b, pad_right + right)

	return strings.to_string(b)
}

regular_edge := proc(
	left, h, right: string,
	w: int,
	open: string,
	allocator: mem.Allocator,
) -> string {
	b := strings.builder_make(allocator)

	strings.write_string(&b, left)
	for _ in 0 ..< w {
		strings.write_string(&b, h)
	}

	strings.write_string(&b, right)

	return apply_open(strings.to_string(b), open, allocator)
}

title_edge := proc(
	left, horizontal_line, right: string,
	edge_width: int,
	open, title: string,
	title_index := 0,
	allocator: mem.Allocator,
) -> string {
	b := strings.builder_make(allocator)
	text_width := display_width_of_string(title)

	edge_width := edge_width
	pre := ""
	pre_width := 0

	if title_index > 0 {
		pre = fmt.tprintf("[%d]%s", title_index, horizontal_line)
		pre_width = display_width_of_string(pre)
	}

	it := tokenizer_make(title)
	strings.write_string(&b, left)
	strings.write_string(&b, horizontal_line)

	if pre_width > 0 {
		strings.write_string(&b, pre)
	}
	remaining := edge_width - pre_width - 1
	vis_used := 0
	last_tok: Token
	for idx in 0 ..< remaining {
		char := horizontal_line
		if idx < text_width + 1 {
			tok, ok := next_token(&it)
			if ok {
				char = tok.text
			}

			for ok && tok.escape {
				vis_used = 1
				strings.write_string(&b, char)
				tok, ok = next_token(&it)
				last_tok = tok
				if ok {
					char = tok.text
				}
			}
		}
		strings.write_string(&b, char)
	}

	if vis_used > 0 {
		if last_tok.width == 0 {
			strings.write_string(&b, horizontal_line)
		}
		strings.write_string(&b, "\e[0m")
	}

	strings.write_string(&b, right)

	return apply_open(strings.to_string(b), open, allocator)
}

edge :: proc {
	regular_edge,
	title_edge,
}


// add_border - surround `rows` with borders
add_border :: proc(rows: ^[dynamic]string, style: Style, inner_w: int, allocator: mem.Allocator) {
	chars := border_chars[style.border]
	sides := ALL_SIDES - style.border_off
	open := build_open(style.border_fg, style.border_bg, {}, allocator)


	left_glyph := apply_open(chars.v, open, allocator) if .Left in sides else ""
	right_glyph := apply_open(chars.v, open, allocator) if .Right in sides else ""

	if left_glyph != "" || right_glyph != "" {
		for &row in rows {
			row = strings.concatenate({left_glyph, row, right_glyph}, allocator)
		}
	}

	if .Top in sides {
		tl := chars.tl if .Left in sides else ""
		tr := chars.tr if .Right in sides else ""
		inject_at(
			rows,
			0,
			edge(tl, chars.h, tr, inner_w, open, style.title, style.title_index, allocator),
		)
	}
	if .Bottom in sides {
		bl := chars.bl if .Left in sides else ""
		br := chars.br if .Right in sides else ""
		append(rows, edge(bl, chars.h, br, inner_w, open, allocator))
	}
}

box :: proc(
	text: string,
	border := Border.Normal,
	color := Color.None,
	title := "",
	allocator := context.temp_allocator,
) -> string {
	style := Style {
		border    = border,
		border_fg = color,
		padding   = padding(0, 1),
		title     = title,
	}

	return render_box(style, text, allocator)

}
