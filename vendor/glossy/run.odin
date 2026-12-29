package glossy

import "base:runtime"

Next :: enum {
	Continue,
	Quit,
}

Options :: struct {
	mouse:   bool,
	tick_ms: int,
}

// run the whole event loop: draw, wait for an event, update, repeat
run :: proc(
	model: ^$M,
	update: proc(model: ^M, event: Event, size: Size) -> Next,
	view: proc(model: ^M, size: Size) -> string,
	options := Options{},
) -> bool {
	t: Terminal
	if !terminal_enter(&t, options.mouse) {
		return false
	}
	defer terminal_leave(&t)

	size := terminal_size()
	r: Renderer

	if !renderer_init(&r, size) {
		return false
	}
	defer renderer_destroy(&r)

	active_terminal := &t
	defer active_terminal = nil
	context.assertion_failure_proc = restore_then_fail

	timeout := options.tick_ms if options.tick_ms > 0 else -1

	for {
		{
			context.temp_allocator = renderer_begin(&r)
			renderer_end(&r, view(model, size))
		}

		event := pool_event(&t, timeout)
		if event == nil {
			if options.tick_ms <= 0 {
				continue
			}
			event = Tick_Event{}
		}

		#partial switch e in event {
		case Resize_Event:
			size = e.size
			renderer_resize(&r, size)
		case Quit_Event:
			_ = update(model, event, size)
			return true
		}

		if update(model, event, size) == .Quit {
			return true
		}
		free_all(context.temp_allocator)
	}

}

@(private = "file")
active_terminal: ^Terminal

@(private = "file")
restore_then_fail :: proc(prefix, message: string, loc: runtime.Source_Code_Location) -> ! {
	if active_terminal != nil {
		terminal_leave(active_terminal)
	}
	runtime.default_assertion_failure_proc(prefix, message, loc)
}
