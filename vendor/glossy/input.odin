package glossy

import "core:strconv"
import "core:unicode/utf8"
Resize_Event :: struct {
	size: Size,
}

MouseAction :: enum {
	Press,
	Release,
}

Mouse_Button :: enum u8 {
	None,
	Left,
	Middle,
	Right,
	Wheel_Up,
	Wheel_Down,
}

Mouse_Event :: struct {
	x, y:   int,
	action: MouseAction,
	mods:   Mods,
	button: Mouse_Button,
}

Key :: enum u8 {
	Rune,
	Enter,
	Tab,
	Backtab, // Shift+tab
	Backspace,
	Delete,
	Esc,
	Up,
	Down,
	Left,
	Right,
}

Mod :: enum u8 {
	Shift,
	Alt,
	Ctrl,
}

Mods :: bit_set[Mod;u8]

Key_Event :: struct {
	key:  Key,
	char: rune,
	mods: Mods,
}
// event when ctrl-c is sent SIGTERM, SIGHUP
Quit_Event :: struct {}

// what run sends when nothing happens
Tick_Event :: struct {}

Event :: union {
	Key_Event,
	Mouse_Event,
	Resize_Event,
	Quit_Event,
	Tick_Event,
}

// decode event - turns first event of the start of `b`
decode :: proc(b: []u8, final := false) -> (ev: Event, used: int, complete: bool) {
	assert(len(b) > 0)

	switch c := b[0]; c {
	case ESC:
		return decode_escape(b, final)
	case '\r', '\n':
		return Key_Event{key = .Enter}, 1, true
	case '\t':
		return Key_Event{key = .Tab}, 1, true
	case 0x7f, 0x08:
		return Key_Event{key = .Backspace}, 1, true
	case 0x00:
		return Key_Event{key = .Rune, char = ' ', mods = {.Ctrl}}, 1, true
	case 0x01 ..= 0x1a:
		return Key_Event{key = .Rune, char = rune('a' + c - 1), mods = {.Ctrl}}, 1, true
	case 0x1c ..= 0x1f:
		return nil, 1, true
	}

	if !utf8.full_rune_in_bytes(b) {
		if final {
			return nil, len(b), true
		}
		return nil, 0, false
	}

	r, n := utf8.decode_rune_in_bytes(b)
	if r == utf8.RUNE_ERROR && n == 1 {
		return nil, 1, true
	}

	return Key_Event{key = .Rune, char = r}, n, true
}

decode_escape :: proc(b: []u8, final: bool) -> (ev: Event, used: int, complete: bool) {
	if len(b) == 1 {
		if final {
			return Key_Event{key = .Esc}, 1, true
		}
		return nil, 0, false
	}

	switch b[1] {
	case '[':
		return decode_csi(b, final)
	case '0':
		// application mode arrows
		if len(b) < 3 {
			if final {
				return nil, len(b), true
			}
			return nil, 0, false
		}
		return key_from_final(b[2], 0, {}), 3, true
	case ESC:
		return Key_Event{key = .Esc}, 1, true
	}

	inner, n, ok := decode(b[1:], final)
	if !ok {
		return nil, 0, false
	}

	if key, is_key := inner.(Key_Event); is_key {
		key.mods += {.Alt}
		return key, 1 + n, true
	}

	return nil, 1 + n, true
}

decode_csi :: proc(b: []u8, final: bool) -> (ev: Event, used: int, complete: bool) {
	end := 2

	for end < len(b) && !(b[end] >= 0x40 && b[end] <= 0x73) {
		end += 1
	}

	if end >= len(b) {
		if final {
			return nil, len(b), true
		}
		return nil, 0, false
	}

	used = end + 1
	params := b[2:end]
	last := b[end]

	if len(params) > 0 && params[0] == '<' {
		if last == 'M' || last == 'm' {
			nums, count := parse_params(params[1:])
			if count == 3 {
				return mouse_event(nums[0], nums[1], nums[2], last == 'm'), used, true
			}
		}
		return nil, used, true
	}

	nums, count := parse_params(params)
	mods: Mods
	if count >= 2 && nums[1] > 1 {
		mods = transmute(Mods)(u8(nums[1] - 1) & 0b111)
	}

	return key_from_final(last, nums[0], mods), used, true
}

//parse_params reads 1;5 -> [1, 5]
parse_params :: proc(p: []u8) -> (nums: [4]int, count: int) {
	if len(p) == 0 {
		return
	}

	start := 0
	for i in 0 ..= len(p) {
		if i < len(p) && p[i] != ';' {
			continue
		}

		if count < len(nums) {
			nums[count], _ = strconv.parse_int(string(p[start:i]))
			count += 1
		}

		start = i + 1
	}
	return
}

key_from_final :: proc(final: u8, first_param: int, mods: Mods) -> Event {
	k: Key
	switch final {
	case 'A':
		k = .Up
	case 'B':
		k = .Down
	case 'C':
		k = .Right
	case 'D':
		k = .Left
	case 'Z':
		return Key_Event{key = .Backtab, mods = mods + {.Shift}}
	case '~':
		switch first_param {
		case 3:
			k = .Delete
		case:
			return nil
		}
	case:
		return nil
	}
	return Key_Event{key = k, mods = mods}
}

mouse_event :: proc(code, x, y: int, released: bool) -> Event {
	if code & 32 != 0 {
		return nil
	}

	ev := Mouse_Event {
		x      = x - 1,
		y      = y - 1,
		action = .Release if released else .Press,
	}

	if code & 4 != 0 {
		ev.mods += {.Shift}
	}

	if code & 8 != 0 {
		ev.mods += {.Alt}
	}

	if code & 16 != 0 {
		ev.mods += {.Ctrl}
	}

	if code & 64 != 0 {
		switch code & 3 {
		case 0:
			ev.button = .Wheel_Up
		case 1:
			ev.button = .Wheel_Down
		case:
			return nil
		}
		return ev
	}

	switch code & 3 {
	case 0:
		ev.button = .Left
	case 1:
		ev.button = .Middle
	case 2:
		ev.button = .Right
	}

	return ev
}

is_rune :: proc(k: Key_Event, r: rune, ctrl := false) -> bool {
	return k.key == .Rune && k.char == r && (.Ctrl in k.mods) == ctrl && .Alt not_in k.mods
}
