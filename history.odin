package clearmind
import "core:encoding/json"
import "core:log"
import "core:os"
import "core:strings"

Story :: struct {
	stage, deck, card: int,
}

History :: struct {
	history:       []Story,
	favorite:      []Card,
	// keep last favorite index so it is remembered on start
	last_favorite: int,
}


File_History :: "history.json"

Config :: struct {
	dir:  string,
	file: string,
}

get_config :: proc(allocator := context.temp_allocator) -> (file: string, err: os.Error) {
	user_dir, conf_err := os.user_config_dir(allocator)
	if conf_err != nil {
		return "", conf_err
	}
	dir, join_err := os.join_path({user_dir, "clearmind"}, allocator)
	if join_err != nil {
		return "", join_err
	}

	mkdir_err := os.make_directory_all(dir)
	if mkdir_err != .Exist && mkdir_err != nil {
		log.errorf("error creating home dir: %q", mkdir_err)
		return
	}

	return os.join_path({dir, File_History}, context.temp_allocator)
}

load :: proc(allocator := context.allocator) -> History {
	file, config_err := get_config()
	if config_err != nil {
		log.errorf("error loading config: %q", config_err)
	}

	data, err := os.read_entire_file(file, allocator = context.temp_allocator)
	if err != nil && err != .Not_Exist {
		log.errorf("read file err: %q", err)
		return {}
	}

	history: History
	if err := json.unmarshal(data, &history, allocator = allocator); err != nil {
		log.errorf("unmarshal error: %q", err)
		return {}
	}

	return history
}

save :: proc(s: ^StoreContext, to_file := false) -> (success: bool) {
	step: Story = {
		stage = s.stage,
		deck  = s.deck,
		card  = s.card_idx,
	}
	new_story := make([dynamic]Story, 0, allocator = s.heap_alloc)
	append(&new_story, step)
	for hs in s.state.history {
		// only keep one register for each deck
		if hs.stage == step.stage && hs.deck == step.deck {
			continue
		}
		append(&new_story, hs)
	}

	if s.favorite_view {
		s.state.last_favorite = s.card_idx
	}

	// clean old allocator before using the new one
	delete(s.state.history, s.heap_alloc)
	s.state.history = new_story[:]

	return to_file ? write_data(s.state) : true
}

write_data :: proc(data: History) -> bool {
	conf, conf_err := get_config()
	if conf_err != nil {
		log.errorf("error get config: %q", conf_err)
		return false
	}

	bin_data, err := json.marshal(data, {pretty = true}, allocator = context.temp_allocator)
	if err != nil {
		log.errorf("problem on marshal data: %q", err)
		return false
	}

	if err := os.write_entire_file(conf, bin_data); err != nil {
		log.errorf("problem writing history: %q", err)
		return false
	}

	return true
}

save_favorite :: proc(s: ^StoreContext) -> (success: bool) {
	if s.favorite_view {
		return
	}
	cards := deck_cards(s)
	if s.card_idx > len(cards) || s.card_idx < 0 {
		log.errorf("index %d ouf of bounds: len deck=%d", s.card_idx, len(cards))
		return
	}
	card := cards[s.card_idx]
	card.deck_id = 0
	card.front = strings.clone(card.front, s.heap_alloc)
	card.back = strings.clone(card.back, s.heap_alloc)

	new_fav := make([dynamic]Card, 0, allocator = s.heap_alloc)
	append(&new_fav, card)
	for f in s.state.favorite {
		if f.front != card.front {
			append(&new_fav, f)
		} else {
			delete(f.front, s.heap_alloc)
			delete(f.back, s.heap_alloc)
		}
	}

	// clean old allocated memory
	delete(s.state.favorite, s.heap_alloc)
	s.state.favorite = new_fav[:]

	return true
}

delete_favorite :: proc(s: ^StoreContext) -> (empty: bool) {
	card: Card
	if s.card_idx < 0 {
		log.info("card_idx %d cannot be negative")
		return
	}

	if s.favorite_view {
		if s.card_idx > len(s.state.favorite) {
			log.info("card idx %d is out of bounds", s.card_idx)
			return
		}
		card = s.state.favorite[s.card_idx]
	} else {
		cards := deck_cards(s)
		if len(cards) == 0 || s.card_idx > len(cards) {
			log.infof("return with empty")
			return
		}
		card = cards[s.card_idx]
	}

	new_fav := make([dynamic]Card, 0, allocator = s.heap_alloc)
	for f in s.state.favorite {
		if f.front != card.front {
			append(&new_fav, f)
		}
	}

	// clean previous allocated memory
	delete(s.state.favorite, s.heap_alloc)
	s.state.favorite = new_fav[:]
	if s.favorite_view && s.card_idx >= len(s.state.favorite) && s.card_idx > 0 {
		s.card_idx -= 1
		s.state.last_favorite = s.card_idx
	}

	return len(new_fav) == 0
}

is_favorite_card :: proc(s: ^StoreContext, c: Card) -> bool {
	for f in s.state.favorite {
		if c.back == f.back && c.front == f.front {
			return true
		}
	}

	return false
}

// get_history_deck - get matching from history
get_history_deck :: proc(s: ^StoreContext) -> Story {
	for st in s.state.history {
		if st.stage == s.stage && st.deck == s.deck {
			return st
		}
	}

	return {}
}

get_history_stage :: proc(s: ^StoreContext) -> Story {
	for st in s.state.history {
		if st.stage == s.stage {
			return st
		}
	}

	return {}
}
