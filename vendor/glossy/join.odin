package glossy

import "core:strings"
// blank returns a block of spaces
// can be used as spaces between bloks
blank :: proc(width, height: int, allocator := context.temp_allocator) -> string {
	line := spaces(width, allocator)
	lines := make([]string, max(height, 1), allocator)
	for &l in lines {
		l = line
	}

	return strings.join(lines, "\n", allocator)
}

// join_horizontal - join for blocks
join_horizontal :: proc(
	align: Align_V,
	blocks: ..string,
	allocator := context.temp_allocator,
) -> string {
	if len(blocks) == 0 {
		return ""
	}

	cols := make([][]string, len(blocks), allocator)
	widths := make([]int, len(blocks), allocator)

	tallest := 0

	for blk, i in blocks {
		cols[i], widths[i] = block_lines(blk, allocator)
		tallest = max(tallest, len(cols[i]))
	}

	for &col in cols {
		if len(col) == tallest {
			continue
		}

		top, _ := split_gap_before_and_after(tallest - len(col), align)
		padded := make([]string, tallest, allocator)
		copy(padded[top:], col)
		col = padded
	}

	b := strings.builder_make(allocator)

	for row in 0 ..< tallest {
		for col, i in cols {
			strings.write_string(&b, col[row])
			write_space(&b, widths[i] - display_width_of_string(col[row]))
		}
		if row < tallest - 1 {
			strings.write_byte(&b, '\n')
		}
	}

	return strings.to_string(b)
}


// join vertical - stac on top of eachother
join_vertical :: proc(
	align: Align_H,
	blocks: ..string,
	allocator := context.temp_allocator,
) -> string {
	// prevent allocating
	if len(blocks) == 0 {
		return ""
	}

	all_lines := make([dynamic]string, 0, len(blocks) * 4, allocator)
	widest := 0

	for blk in blocks {
		lines, width := block_lines(blk, allocator)
		append(&all_lines, ..lines)
		widest = max(widest, width)
	}

	b := strings.builder_make(allocator)

	for line, i in all_lines {
		left, right := split_gap_before_and_after(widest - display_width_of_string(line), align)
		write_space(&b, left)
		strings.write_string(&b, line)
		write_space(&b, right)
		if i < len(all_lines) - 1 {
			strings.write_rune(&b, '\n')
		}
	}

	return strings.to_string(b)
}

// place - put a block in a space of width and height
place :: proc(
	width, height: int,
	horizontal_align_type: Align_H,
	vertical_align_type: Align_V,
	block: string,
	allocator := context.temp_allocator,
) -> string {
	lines, w := block_lines(block, allocator)
	full_w := max(width, w)
	top, bottom := split_gap_before_and_after(max(height - len(lines), 0), vertical_align_type)

	b := strings.builder_make(allocator)
	empty_line := spaces(full_w, allocator)

	for _ in 0 ..< top {
		strings.write_string(&b, empty_line)
		strings.write_byte(&b, '\n')
	}

	for line, i in lines {
		left_gap, right_gap := split_gap_before_and_after(
			full_w - display_width_of_string(line),
			horizontal_align_type,
		)
		write_space(&b, left_gap)
		strings.write_string(&b, line)
		write_space(&b, right_gap)
		if i < len(lines) {
			strings.write_byte(&b, '\n')
		}
	}

	for i in 0 ..< bottom {
		strings.write_string(&b, empty_line)
		if i < bottom - 1 {
			strings.write_byte(&b, '\n')
		}
	}

	return strings.to_string(b)
}
