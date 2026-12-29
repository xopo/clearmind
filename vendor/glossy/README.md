# Glossy

`glossy` is a small terminal UI library for Odin (`package glossy`). 

It provides two things:

- **ANSI-aware rendering/layout**: build styled text blocks as plain strings.
- **A minimal TUI runtime**: run an alternate-screen app loop with keyboard/mouse/resize events and diff-based redraw.

## What it does

- **Styled boxes and text**: borders, padding, alignment, fixed width/height, foreground/background colors, and text attributes.
- **Layout composition**: join blocks horizontally/vertically, add blank space, or place a block inside a larger area.
- **ANSI + Unicode-aware text helpers**: measure display width, wrap/truncate by visible width, strip escapes, and handle grapheme clusters.
- **Terminal app loop**: enters raw mode + alternate screen, decodes input events, renders with frame diffs, and restores the terminal on exit.

## Rendering

```odin
package main

import "core:fmt"
import g "vendor/glossy"

main :: proc() {
	box := g.render_box(
		g.Style{
			width     = 30,
			padding   = g.padding(1, 2), // vertical, horizontal
			border    = .Rounded,
			border_fg = .Green,
			fg        = .White,
			align_h   = .Center,
			title     = "Glossy",
		},
		"Hello from glossy",
	)

	fmt.println(box)
}
```

Useful pieces:

- Boxes: `render_box(style, text)`, `box(text, border, color, title)`, `render_empty(height)`
- Style: `Style{fg, bg, attrs, width, height, align_h, align_v, padding, border, border_off, border_fg, border_bg, title}`
- Colors/attrs: `Color` (`.None`, `.Red`, `.Green`, ...), `Attrs` (`.Bold`, `.Dim`, `.Italic`, `.Underline`, `.Reverse`)
- Text styling: `paint(text, fg, bg, attrs)`, `bold(text)`
- Layout: `join_horizontal(align_v, ..blocks)`, `join_vertical(align_h, ..blocks)`, `blank(width, height)`, `place(width, height, h_align, v_align, block)`
- Text helpers: `wrap`, `truncate`, `clip`, `display_width_of_string`, `strip_escapes`, `block_width`, `block_height`

## Interactive app

```odin
package main

import g "vendor/glossy"

Model :: struct {
	count: int,
}

update :: proc(m: ^Model, e: g.Event, size: g.Size) -> g.Next {
	#partial switch ev in e {
	case g.Key_Event:
		if g.is_rune(ev, 'q') || g.is_rune(ev, 'c', ctrl = true) {
			return .Quit
		}
		if g.is_rune(ev, ' ') {
			m.count += 1
		}
	}
	return .Continue
}

view :: proc(m: ^Model, size: g.Size) -> string {
	body := g.render_box(
		g.Style{border = .Rounded, padding = g.padding(1, 2), title = "Counter"},
		"Space: increment\nq / Ctrl+C: quit",
	)
	return g.place(size.width, size.height, .Center, .Middle, body)
}

main :: proc() {
	m := Model{}
	g.run(&m, update, view) // options: g.Options{mouse = true, tick_ms = 250}
}
```

`run` signature:

```odin
run(model: ^$M,
    update: proc(model: ^M, event: Event, size: Size) -> Next,
    view: proc(model: ^M, size: Size) -> string,
    options := Options{}) -> bool
```

- `Next`: `.Continue` or `.Quit`
- `Options`: `mouse` enables mouse reporting, `tick_ms` emits `Tick_Event` on idle
- Events: `Key_Event`, `Mouse_Event`, `Resize_Event`, `Quit_Event`, `Tick_Event`
- Key helpers: `g.is_rune(event, 'x')`, `g.is_rune(event, 'c', ctrl = true)`

## Notes

- `run` is for real terminals (raw mode + alternate screen). It restores terminal state on normal exit.
- Rendering/layout functions are pure string composition and can be used without `run`.
- From this repo root, tests can be run with:

```sh
odin test vendor/glossy
```
