package clearmind

import "core:fmt"
import "core:log"
import "core:testing"

ExpectResult :: struct {
	min, max: int,
}

ListCase :: struct {
	info:                 string,
	total, active, limit: int,
	expecting:            ExpectResult,
}

Cases :: []ListCase


@(test)
test_get_limit :: proc(t: ^testing.T) {
	test_limits := Cases {
		{"1 total < count", 1, 0, 5, {0, 1}},
		{"2 total < count", 1, 0, 6, {0, 1}},
		{"3 count < total", 5, 1, 2, {0, 2}},
		{"4 total = limit", 5, 1, 5, {0, 5}},
		{"5 active in start low", 20, 0, 5, {0, 5}},
		{"6 active in start low", 20, 0, 6, {0, 6}},
		{"7 active in start low", 20, 2, 5, {0, 5}},
		{"8 active in start low", 20, 2, 5, {0, 5}},
		{"9 ctive in start upper", 20, 3, 5, {1, 6}},
		{"11 active in middle low", 20, 4, 5, {2, 7}},
		{"9a ctive in start upper", 20, 4, 6, {1, 7}},
		{"10 active in middle center", 20, 10, 5, {8, 13}},
		{"12 active in middle end ", 20, 17, 5, {15, 20}},
		{"13 active in upper low ", 20, 18, 5, {15, 20}},
		{"14 active in upper end ", 20, 19, 5, {15, 20}},
		{"16 active in middle end ", 20, 17, 6, {14, 20}},
		{"17 active in upper low ", 20, 18, 6, {14, 20}},
		{"18 active in upper end ", 20, 19, 6, {14, 20}},
	}

	for c in test_limits {
		min, max := get_limit(c.total, c.active, c.limit)
		if ok := testing.expect_value(t, c.expecting, {min, max}); !ok {
			log.infof("*--* %s", c.info)
		}
	}
}
