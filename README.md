# atlas-drill

A terminal trainer for reading maps of invented worlds. It shows you a map
(grid, terrain glyphs, numbered places) and fires questions at you: which way is
Harrowgate from Saltmouth, where is Greywick, what is the cheapest walk between
two towns, how many leagues as the crow flies. Answers are scored, with partial
credit for numeric guesses and a streak bonus.

It was written for people who run tabletop campaigns or write fantasy and want
to stop getting their own geography wrong. Two sample worlds are built in, and
you can write your own in a small text format.

## Build

Needs Go 1.22 or newer.

    go build -o atlasdrill ./cmd/atlasdrill

## Run

    atlasdrill worlds                      # list the built in worlds
    atlasdrill show -world isle-of-quill   # print a map (add -refs for grid refs of every place)
    atlasdrill play                        # 10 questions on the Ashen Marches
    atlasdrill play -world isle-of-quill -n 20 -kinds bearing,route
    atlasdrill play -map mine.map -seed 7  # your own file; same seed = same questions
    atlasdrill scores -top 5

`play` flags: `-world`, `-map`, `-n`, `-seed`, `-kinds` (any of `bearing`,
`ref`, `whatis`, `terrain`, `distance`, `route`), `-scores FILE`, `-nosave`.
While playing, type `map` to see the map again or `quit` to stop.

### Example (excerpt on the Isle of Quill, questions picked from different seeds)

    [1/3] You stand in Stannary. Which way is Pen Gull? (N, NE, E, SE, S, SW, W, NW)
    > southwest
      correct (+100)

    [2/3] Cheapest walk from Pen Gull to Lantern Point in hours? (4 directions, you pay for each cell you enter)
    > 17
      13% off, the answer was 15. 7 steps. (+73)

Columns are letters and rows are numbers counted from the top, so `C7` is the
third column, seventh row. Places on the map are shown as markers (1-9, A-Z)
and listed under the map without their coordinates, finding them is the point.

### Scoring

* every question is worth 100
* bearing, ref, whatis, terrain: all or nothing
* distance: within 10% counts as correct, further off loses points linearly, nothing past 50% off
* route: must be exactly the cheapest cost to be "correct", otherwise same partial credit
* each correct answer in a row adds 10% to the next one, capped at +50%
* finished rounds are saved to `atlasdrill/scores.json` inside your user config
  dir (`~/.config` on Linux, `~/Library/Application Support` on macOS,
  `%AppData%` on Windows); rounds you quit are not

## Map files

    world The Ashen Marches
    league-per-cell 4
    terrain . plain 2        # glyph, name, hours to cross one cell ('-' = impassable)
    terrain ~ sea -
    map
    ~~..
    ~...
    end
    place Harrowgate 3 1 town   # name, 0-based column, 0-based row, kind

Rules enforced by the parser: all rows the same width, at most 26 columns, only
glyphs from the legend, places on passable terrain and on different cells. See
`maps/` for full examples.

## Tests

    go test ./...

## Known limitations

* Routes only move in four directions. Diagonal travel is not modelled.
* Terrain costs are per cell entered, there is no road/river crossing logic yet.
* Scoreboard entries are keyed by the `world` line of the map file, so two files
  with the same title share a board.
* Place names in `whatis` questions must be typed in full (punctuation and case
  are ignored).
* More than 35 places on one map and the markers run out.

## License

MIT
