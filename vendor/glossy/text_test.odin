package glossy

import "core:log"
import "core:strings"
import "core:testing"
import "core:time"


@(test)
paint_reset_and_keeps_outer_color_after_inner_reset :: proc(t: ^testing.T) {
	testing.expect_value(t, paint("hi", .Red), "\e[31mhi\e[0m")
	testing.expect_value(t, paint("hi", .Red, attrs = {.Bold}), "\e[1;31mhi\e[0m")
	testing.expect_value(t, paint("hi", .Gray, .Blue), "\e[90;44mhi\e[0m")
	testing.expect_value(t, paint("hi", .None), "hi")

	inner := paint("b", .Green)
	outer := paint(strings.concatenate({"a", inner, "c"}, context.temp_allocator), .Red)
	testing.expect_value(t, outer, "\e[31ma\e[32mb\e[0m\e[31mc\e[0m")

}

@(test)
test_escape_token :: proc(t: ^testing.T) {
	// Guard against hanging if t.pos isn't updated after an escape token.
	testing.set_fail_timeout(t, 200 * time.Millisecond)

	// enrich word \e esc [31 - red + hi + \e + [0m end
	word := "\e[31mhi\e[0m\e[32bo\e[0m"
	iterator := tokenizer_make(word)
	tok, ok := next_token(&iterator)

	testing.expect(t, ok, "expected escape token")
	testing.expect_value(t, tok.escape, true)
	testing.expect_value(t, tok.text, "\e[31m")

	hi, next_ok := next_token(&iterator)
	testing.expect(t, next_ok, "expect another ok")
	testing.expect_value(t, hi.text, "h") // h not hi because it only returns a token, smallest visible thingy
}

@(test)
test_grapheme_run_finishes_and_continues :: proc(t: ^testing.T) {
	word := "ab\e[31mcd\e[33mlo\e[0mbibi"
	it := tokenizer_make(word)

	t1, ok1 := next_token(&it)
	t2, ok2 := next_token(&it)
	t3, ok3 := next_token(&it)
	t4, ok4 := next_token(&it)
	t5, ok5 := next_token(&it)

	testing.expect(t, ok1 && t1.text == "a", "exptected value to be 'a'")
	testing.expect(t, ok2 && t2.text == "b", "expected value to be 'b'")
	testing.expect(t, ok3 && t3.escape == true, "expected to be escape token")
	testing.expect(t, ok4 && t4.text == "c", "expected value to be 'c'")
	testing.expect(t, ok5 && t5.text == "d", "expected value to be 'd'")
}

@(test)
test_count_columns_not_bytes :: proc(t: ^testing.T) {
	testing.expect_value(t, display_width_of_string("abc"), 3)
	testing.expect_value(t, display_width_of_string("✅"), 2)
	testing.expect_value(t, display_width_of_string("日本"), 4)
	testing.expect_value(t, display_width_of_string(""), 0)
}

@(test)
test_count_width_ignores_escape_chars :: proc(t: ^testing.T) {
	testing.expect_value(t, display_width_of_string("ab\e[31mcd\e[33mlo\e[0mbibi"), 10)
	testing.expect_value(t, display_width_of_string("a\e[2Kb"), 2)
}

@(test)
test_truncate_string :: proc(t: ^testing.T) {
	testing.expect_value(t, truncate("\e[31mab\e[0mcd", 2), "\e[31mab\e[0m")
	testing.expect_value(t, truncate("\e[31mab\e[0mcd", 4), "\e[31mab\e[0mcd")
	testing.expect_value(t, truncate("\e[31mab\e[32mcd\e[0m", 4), "\e[31mab\e[32mcd\e[0m")
	testing.expect_value(t, truncate("\e[31mab\e[32mcd\e[0m", 2), "\e[31mab\e[32m\e[0m")
}

@(test)
test_wrap_string_to_size :: proc(t: ^testing.T) {
	testing.expect_value(t, wrap("ala bala", 3), "ala\nbal\na")
	testing.expect_value(t, wrap("ala bala", 2), "al\na\nba\nla")

	// test with large word
	testing.expect_value(t, wrap("longlongword", 2), "lo\nng\nlo\nng\nwo\nrd")
	testing.expect_value(
		t,
		wrap("\e[31m今\e[0m天是个好日子。", 2),
		"\e[31m今\e[0m\n天\n是\n个\n好\n日\n子\n。",
	)
	testing.expect_value(t, wrap("今天是个好日子。", 4), "今天\n是个\n好日\n子。")
	testing.expect_value(t, wrap("✅⭐️👀", 4), "✅⭐️\n👀")
}

@(test)
test_truncate :: proc(t: ^testing.T) {
	// truncate enothing
	testing.expect_value(t, truncate("sama", 4), "sama")
	testing.expect_value(t, truncate("samabrehani", 4), "sama")

	testing.expect_value(t, truncate("今天是个好日子。", 4), "今天")
	testing.expect_value(t, truncate("\e[31msama\e[0m", 4), "\e[31msama\e[0m")
}

@(test)
test_wrap :: proc(t: ^testing.T) {
	testing.expect_value(t, wrap("ala bala portocala", 6), "ala\nbala\nportoc\nala")
	// line that feets is not touched
	testing.expect_value(t, wrap("  a b  c     c  ", 20), "  a b  c     c  ")
}

@(test)
test_clip_and_measure :: proc(t: ^testing.T) {
	block := "ala\nbala\npotoc"
	testing.expect_value(t, clip(block, 3, 2), "ala\nbal")
	testing.expect_value(t, block_width(block), 5)
	testing.expect_value(t, block_height(block), 3)
}
