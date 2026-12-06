# clearmind

A fast, keyboard-driven terminal flashcard app for working through the
[Discover Awakening Flash Cards](https://1ness.info)
deck. Built in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[Lip Gloss](https://github.com/charmbracelet/lipgloss).

It ships as a single binary: the cards and the theme pages are embedded, so there
are no data files to install.

![clearmind](data/img/clearmind.png)

## Install

Homebrew (macOS Apple Silicon, Linux x86_64):

```sh
brew tap xopo/clearmind https://github.com/xopo/clearmind
brew install clearmind
```

## Build from source

Requires Go 1.26+.

```sh
go build -o clearmind ./cmd/clearmind
./clearmind
```

## Keys

| Key               | Action                                   |
| ----------------- | ---------------------------------------- |
| `1` `2` `3`       | Focus cards / decks / themes pane        |
| `Tab`             | Next pane                                |
| `h` `←` / `l` `→` | Previous / next card                     |
| `f` `space`       | Flip card                                |
| `s`               | Save card to favorites                   |
| `r`               | Remove card                              |
| `F`               | Toggle favorites view                    |
| `k` `↑` / `j` `↓` | Previous / next category or theme        |
| `o`               | Open the current theme page in a browser |
| `q` `ctrl+c`      | Quit                                     |

Favorites, last card and history are saved to your user config directory.

## Content

The flashcard content and theme pages come from
[Discover Awakening Flash Cards](https://1ness.info/Discover_Awakening_Flash_Cards.html).
All credit for the material belongs there.

## License

MIT. See [LICENSE](LICENSE).
