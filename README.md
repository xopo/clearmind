# Clearmind - a nonduality flashcard tool

Investigate the nature of the mind, it's tendencies and the habits we rarely look at.
There are 3 stages, each with multiple decks, each with multiple cards.

The source of this precious cards is : <https://www.1ness.info>

![clearmind](data/img/clearmind.png)

## Usage

```bash
clearmind [options]
```

## Options

-h, --help Show this help and exit

## Keys

+-------------------+---------------------------------------------+
| Normal | Vim-like | Action |
+-------------------+---------------------------------------------+
| q, Ctrl+C | | Quit (saves current session)|
| Tab | | Next pane |
| Shift+Tab | | Previous pane |
| 1 / 2 / 3 | | Focus Card / Decks / Stages |
| Space | | Flip card (front / back) |
| Left Arrow | h | Previous card |
| Right Arrow | l | Next card |
| Up Arrow | k | Previous deck or stage |
| Down Arrow | j | Next deck or stage |
| s | | Save card to favorites |
| d | | Delete card from favorites |
| f | | Toggle favorites view |
+-------------------+---------------------------------------------+

Up/Down navigate decks or stages when the Card pane is focused.
`,

## History

- I did it for me since I like tinkering inside terminal
- I tried with Rust but i didn't like it was using 100Gb of extra stuff for a 700kb binary
- I tried with Go and glosslip - but it produced a 4.5Mb bin ... a tad too much
- This version uses Odin and homebaked glossy library (minimal tui helper)
