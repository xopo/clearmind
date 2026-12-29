package glossy

import "core:fmt"
import "core:mem"
import "core:strings"

// truncate cut text to index and also includes ending esc in order to preserve color/style
truncate :: proc(s: string, max_width: int, allocator := context.temp_allocator) -> string {
	if display_width_of_string(s) <= max_width {
		return s
	}

	builder := strings.builder_make(allocator)
	cols := 0
	cut := false

	iterator := tokenizer_make(s)
	for tok in next_token(&iterator) {
		switch {
		case tok.escape:
			strings.write_string(&builder, tok.text)
		case !cut && cols + tok.width <= max_width:
			strings.write_string(&builder, tok.text)
			cols += tok.width
		case:
			// too large
			cut = true
		}
	}

	return strings.to_string(builder)
}

// Wrapper is the state shared since there is no closure in Odin
Wrapper :: struct {
	out:   strings.Builder,
	limit: int,
	col:   int,
}

// wrap =add new lines on segments when the line is largen than the limit
// wrap("blabla", 3) = "bla\nbla"
wrap :: proc(s: string, limit: int, allocator := context.temp_allocator) -> string {
	if display_width_of_string(s) <= limit {
		return s
	}

	w := Wrapper {
		out   = strings.builder_make(allocator),
		limit = limit,
	}

	rest := s
	first := true

	for paragraph in strings.split_iterator(&rest, "\n") {
		format, found_format := incomplete_style(paragraph, allocator)
		if !first {
			if found_format {
				strings.write_string(&w.out, "\e[0m")
			}
			strings.write_byte(&w.out, '\n')
		}
		if found_format {
			strings.write_string(&w.out, format)
		}

		first = false
		w.col = 0

		if display_width_of_string(paragraph) <= limit {
			strings.write_string(&w.out, paragraph)
			continue
		}

		words := paragraph
		for word in strings.split_iterator(&words, " ") {
			if word != "" {
				wrap_word(&w, word)
			}
		}
	}

	return strings.to_string(w.out)
}

// parse a string, and keep a start /end pair
// assume end is \e[0m
incomplete_style :: proc(s: string, allocator: mem.Allocator) -> (format: string, found: bool) {
	start := make([dynamic]string, 0, allocator)
	end := make([dynamic]string, 0, allocator)

	itr := tokenizer_make(s)

	for tok in next_token(&itr) {

		if tok.escape {
			if tok_is_end(tok) {
				append(&end, tok.text)
				continue
			}
			append(&start, tok.text)
		}
	}

	if len(start) == 0 || len(start) == len(end) {
		return "", false
	}

	return strings.join(start[:len(end)], "", allocator), true
}


wrap_word :: proc(w: ^Wrapper, word: string) {
	width := display_width_of_string(word)

	if width > w.limit {
		wrap_long_word(w, word)
		return
	}

	switch {
	case w.col == 0:
	// start of a line: no space before the word
	case w.col + 1 + width <= w.limit:
		strings.write_byte(&w.out, ' '); w.col += 1
		w.col += 1
	case:
		strings.write_byte(&w.out, '\n')
		w.col = 0
	}

	strings.write_string(&w.out, word)
	w.col += width
}

// lonw word, should split part of it based on prev possition, add \n and write the rest
wrap_long_word :: proc(w: ^Wrapper, word: string) {
	// if accumulated cols > 0 and since the world is big, just go to next line and restart count col
	if w.col > 0 {
		strings.write_byte(&w.out, '\n')
		w.col = 0
	}

	// split the word in tokens and put them in the line
	it := tokenizer_make(word)
	for tok in next_token(&it) {
		if !tok.escape && w.col + tok.width > w.limit && w.col > 0 {
			strings.write_byte(&w.out, '\n')
			w.col = 0
		}
		strings.write_string(&w.out, tok.text)
		w.col += tok.width
	}
}

// clip - force text inside box constraints, extra lines are dropped
clip :: proc(block: string, width, height: int, allocator := context.temp_allocator) -> string {
	lines := strings.split(block, "\n", allocator)
	if height > 0 && len(lines) > height {
		lines = lines[:height]
	}

	if width > 0 {
		for &line in lines {
			line = truncate(line, width, allocator)
		}
	}

	return strings.join(lines, "\n", allocator)
}

// line_format will return line and []format to be applied for subsequent lines
line_format :: proc(l: string, c: ^LnContext, allocator: mem.Allocator) {
	bld := strings.builder_make(allocator)
	if len(c.prev_format) > 0 {
		// write previous formats
		for f in c.prev_format {
			strings.write_string(&bld, f)
		}
	}
	strings.write_string(&bld, l)
	itr := tokenizer_make(l)
	for tok in next_token(&itr) {
		if tok.escape {
			end_token := tok_is_end(tok)
			if end_token {if len(c.prev_format) > 0 {
					pop(&c.prev_format)
				}
			} else if (!end_token) {
				append(&c.prev_format, tok.text)
			}
		}
	}
	if len(c.prev_format) > 0 {
		strings.write_string(&bld, "\e[0m")
	}
	c.line = strings.to_string(bld)
}

LnContext :: struct {
	line:        string,
	prev_format: [dynamic]string,
}

// block_lines - split the block into line and measures the widest
block_lines :: proc(block: string, allocator: mem.Allocator) -> (lines: []string, widest: int) {
	lines = strings.split(block, "\n", allocator)
	ctx := LnContext {
		prev_format = make([dynamic]string, 0, allocator),
	}
	for &line in lines {
		line_format(line, &ctx, allocator)

		line = ctx.line
		widest = max(widest, display_width_of_string(ctx.line))
	}

	return lines, widest
}

// block height - number of lines in the block
block_height :: proc(block: string) -> int {
	return strings.count(block, "\n") + 1
}

block_width :: proc(block: string) -> int {
	// shaddow param, since split_operator needs to move inside
	block := block
	widest := 0
	for line in strings.split_iterator(&block, "\n") {
		widest = max(widest, display_width_of_string(line))
	}

	return widest
}
