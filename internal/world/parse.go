package world

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type ParseError struct {
	Line int
	Msg  string
}

func (e *ParseError) Error() string {
	if e.Line == 0 {
		return e.Msg
	}
	return fmt.Sprintf("line %d: %s", e.Line, e.Msg)
}

func perr(line int, format string, args ...any) error {
	return &ParseError{Line: line, Msg: fmt.Sprintf(format, args...)}
}

// Parse reads a world file. See maps/ for examples.
func Parse(r io.Reader) (*World, error) {
	w := &World{Terrains: map[rune]Terrain{}}
	sc := bufio.NewScanner(r)
	lineNo := 0
	inMap := false
	mapStart := 0
	var placeLines, gridLines []int

	// TODO: bufio.Scanner chokes on lines over 64K, fine for hand written maps
	for sc.Scan() {
		lineNo++
		line := strings.TrimRight(sc.Text(), " \t\r")

		if inMap {
			if strings.TrimSpace(line) == "end" {
				inMap = false
				continue
			}
			if line == "" {
				return nil, perr(lineNo, "blank line inside map")
			}
			w.Grid = append(w.Grid, []rune(line))
			gridLines = append(gridLines, lineNo)
			continue
		}

		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		switch fields[0] {
		case "world":
			if len(fields) < 2 {
				return nil, perr(lineNo, "world needs a name")
			}
			w.Name = strings.Join(fields[1:], " ")
		case "league-per-cell":
			if len(fields) != 2 {
				return nil, perr(lineNo, "league-per-cell takes one number")
			}
			n, err := strconv.Atoi(fields[1])
			if err != nil || n <= 0 {
				return nil, perr(lineNo, "bad league-per-cell %q", fields[1])
			}
			w.LeaguesPerCell = n
		case "terrain":
			if len(fields) != 4 {
				return nil, perr(lineNo, "terrain needs: glyph name cost")
			}
			g := []rune(fields[1])
			if len(g) != 1 {
				return nil, perr(lineNo, "terrain glyph must be a single character")
			}
			if _, dup := w.Terrains[g[0]]; dup {
				return nil, perr(lineNo, "glyph %q defined twice", string(g))
			}
			cost := Impassable
			if fields[3] != "-" {
				c, err := strconv.Atoi(fields[3])
				if err != nil || c <= 0 {
					return nil, perr(lineNo, "bad terrain cost %q", fields[3])
				}
				cost = c
			}
			w.Terrains[g[0]] = Terrain{Glyph: g[0], Name: fields[2], Cost: cost}
		case "map":
			inMap = true
			mapStart = lineNo
		case "place":
			// place <name words...> <col> <row> <kind>
			if len(fields) < 5 {
				return nil, perr(lineNo, "place needs: name col row kind")
			}
			n := len(fields)
			col, err1 := strconv.Atoi(fields[n-3])
			row, err2 := strconv.Atoi(fields[n-2])
			if err1 != nil || err2 != nil {
				return nil, perr(lineNo, "place coordinates must be numbers")
			}
			w.Places = append(w.Places, Place{
				Name: strings.Join(fields[1:n-3], " "),
				Pos:  Point{Col: col, Row: row},
				Kind: fields[n-1],
			})
			placeLines = append(placeLines, lineNo)
		default:
			return nil, perr(lineNo, "unknown directive %q", fields[0])
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if inMap {
		return nil, perr(mapStart, "map is never closed with 'end'")
	}

	if err := w.validate(placeLines, gridLines); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *World) validate(placeLines, gridLines []int) error {
	if w.Name == "" {
		return perr(0, "missing 'world' line")
	}
	if w.LeaguesPerCell == 0 {
		return perr(0, "missing 'league-per-cell' line")
	}
	if len(w.Grid) == 0 {
		return perr(0, "no map section")
	}
	width := len(w.Grid[0])
	if width > MaxCols {
		return perr(gridLines[0], "map is %d wide, grid references only go up to %d columns", width, MaxCols)
	}
	for y, row := range w.Grid {
		if len(row) != width {
			return perr(gridLines[y], "map row %d is %d wide, expected %d", y+1, len(row), width)
		}
		for x, g := range row {
			if _, ok := w.Terrains[g]; !ok {
				return perr(gridLines[y], "map col %d: glyph %q not in legend", x+1, string(g))
			}
		}
	}
	seen := map[string]bool{}
	at := map[Point]string{}
	for i, p := range w.Places {
		ln := placeLines[i]
		if !w.InBounds(p.Pos) {
			return perr(ln, "%s is outside the map", p.Name)
		}
		if w.TerrainAt(p.Pos).Cost == Impassable {
			return perr(ln, "%s is on impassable terrain", p.Name)
		}
		if other, taken := at[p.Pos]; taken {
			return perr(ln, "%s is on the same cell as %s", p.Name, other)
		}
		at[p.Pos] = p.Name
		key := strings.ToLower(p.Name)
		if seen[key] {
			return perr(ln, "duplicate place %q", p.Name)
		}
		seen[key] = true
	}
	return nil
}
