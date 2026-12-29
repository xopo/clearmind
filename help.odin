package clearmind

import "core:fmt"

is_help_arg :: proc(arg: string) -> bool {
	if arg == "-h" || arg == "--help" {
		return true
	}

	return false
}

print_help :: proc() {
	fmt.println(
		`
  clearmind  - a nonduality tool 

  Investigate the nature of the mind, it's tendencies and the habits we rarely look at.
  There are 3 stages, each with multiple decks, each with multiple cards. 

  The source of this precious cards is : https://www.1ness.info
  
  Usage: 
    $>clearmind [options]

  Options:
    -h, --help Show this help and exit

  Keys:
+-------------------+---------------------------------------------+
| Normal            | Vim-like      | Action                      |
+-------------------+---------------------------------------------+
| q, Ctrl+C         |               | Quit (saves current session)|
| Tab               |               | Next pane                   |
| Shift+Tab         |               | Previous pane               |
| 1 / 2 / 3         |               | Focus Card / Decks / Stages |
| Space             |               | Flip card (front / back)    |
| Left Arrow        | h             | Previous card               |
| Right Arrow       | l             | Next card                   |
| Up Arrow          | k             | Previous deck or stage      |
| Down Arrow        | j             | Next deck or stage          |
| s                 |               | Save card to favorites      |
| d                 |               | Delete card from favorites  |
| f                 |               | Toggle favorites view       |
+-------------------+---------------------------------------------+

Up/Down navigate decks or stages when the Card pane is focused.
  `,
	)
}
