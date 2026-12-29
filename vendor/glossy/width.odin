// glossy/width.odin
package glossy

import "core:strings"
import "core:unicode/utf8"
// CSI Command seqction introducer  starts with \e[ or \x1b[
// OSC OS system comand \e] or \x1b]


// skip_escape returns the index just past the esc sequence
// CSI ESC [ <params><final byte 0x40..0x7e> colors, curosr moves
// OSC ESC ] ...BEL or ESC] ... e\ titles, hyperlinks
// anything else is e\+ one byte
// usefull to get the index without artefacts
skip_escape_index :: proc(s: string, i: int) -> int {
	j := i + 1
	if j >= len(s) {
		return j
	}

	switch s[j] {
	case '[':
		j += 1
		for j < len(s) {
			c := s[j]
			j += 1

			// check char is none of @, [, \, ], ^, _, `, {, |, }, ~).
			// 0x40 = @ and 0x7e = ~
			if c >= 0x40 && c <= 0x7e {
				break
			}
		}
		return j
	case ']':
		j += 1
		for j < len(s) {
			if s[j] == 0x07 {
				return j + 1
			}
			if s[j] == ESC {
				if j + 1 < len(s) && s[j + 1] == '\\' {
					return j + 2
				}
				return j + 1
			}
			j += 1
		}
		return j
	}
	if j + 1 > len(s) {
		return len(s)
	}
	return j + 1
}


// A token is the smaller char we can style - a user visible char and it's width
// A cluster is what one could call a character e+accent or emoji
Token :: struct {
	text:   string,
	width:  int,
	escape: bool,
}

tok_is_end :: proc(t: Token) -> bool {
	if !t.escape {
		return false
	}
	switch t.text {
	case "\e[0m":
		return true
	case "\e[m":
		return true
	case:
		return false
	}
}

Tokenizer :: struct {
	src:    string,
	pos:    int, // actual position, next run starts here
	run:    utf8.Grapheme_Iterator, // walks the plain text run we are inside
	in_run: bool,
}

tokenizer_make :: proc(s: string) -> Tokenizer {
	return Tokenizer{src = s}
}

// next_token - iterator over a tokenizer, so one can walk an ansi string to get data and bool if esc
next_token :: proc(t: ^Tokenizer) -> (tok: Token, ok: bool) {
	for {
		if t.in_run {
			g: utf8.Grapheme
			_, g, ok = utf8.decode_grapheme_iterate(&t.run)
			if !ok { 	// error iterate grapheme, time to exit
				t.in_run = false
				continue
			}
			w := g.width
			// 0xFE0F - emoji presentation
			// if rune + end of emoji = toghether = emoji
			if w == 1 && strings.contains_rune(g.text, 0xFE0F) {
				w = 2
			}
			// this is an escaped token
			return Token{text = g.text, width = w}, true
		}

		// walked to the end ?
		if t.pos >= len(t.src) {
			return {}, false
		}

		// this is a token, min visible thing, so if there is ESC must be last
		if t.src[t.pos] == ESC {
			end := skip_escape_index(t.src, t.pos)
			tok = Token {
				text   = t.src[t.pos:end],
				escape = true,
			}
			t.pos = end
			return tok, true
		}

		// no end, no esc, plain text up to the next ESC or end (len(string))
		stop := strings.index_byte(t.src[t.pos:], ESC)
		stop = len(t.src) if stop < 0 else t.pos + stop
		t.run = utf8.decode_grapheme_iterator_make(t.src[t.pos:stop])
		t.in_run = true
		t.pos = stop
	}
}

display_width_of_string :: proc(s: string) -> int {
	total := 0
	itr := tokenizer_make(s)
	for tok in next_token(&itr) {
		total += tok.width
	}

	return total
}

// strip_escapes returns the text without any esc sequences
strip_escapes :: proc(s: string, allocator := context.temp_allocator) -> string {
	if strings.index_byte(s, ESC) < 0 {
		return s
	}

	b := strings.builder_make(allocator)
	it := tokenizer_make(s)
	for tok in next_token(&it) {
		if !tok.escape {
			strings.write_string(&b, tok.text)
		}
	}

	return strings.to_string(b)
}

// when there are empty spaces in a block, or need to arange text, need to feel with spaces
write_space :: proc(b: ^strings.Builder, n: int) {
	for _ in 0 ..< n {
		strings.write_byte(b, ' ')
	}
}
