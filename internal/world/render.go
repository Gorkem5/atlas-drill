package world

import (
	"fmt"
	"sort"
	"strings"
)

// Marker is the character used for the i-th place on a rendered map.
// 1-9, then A-Z, then '+' if a map is silly big.
// FIXME: places past the 35th all share '+', the key can't tell them apart.
func Marker(i int) rune {
	switch {
	case i < 9:
		return rune('1' + i)
	case i < 9+26:
		return rune('A' + i - 9)
	}
	return '+'
}

// Render draws the map with column letters, row numbers and a marker next to
// every place. Each cell is three characters wide: terrain glyph, marker, space.
func (w *World) Render() string {
	markers := map[Point]rune{}
	for i, p := range w.Places {
		markers[p.Pos] = Marker(i)
	}

	var sb strings.Builder
	sb.WriteString("   ")
	for c := 0; c < w.Width(); c++ {
		fmt.Fprintf(&sb, "%c  ", 'A'+rune(c))
	}
	sb.WriteString("\n")
	for r, row := range w.Grid {
		fmt.Fprintf(&sb, "%2d ", r+1)
		for c, g := range row {
			m, ok := markers[Point{c, r}]
			if !ok {
				m = ' '
			}
			sb.WriteRune(g)
			sb.WriteRune(m)
			sb.WriteRune(' ')
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// Key lists the terrain legend and the numbered places. With refs the grid
// reference of every place is printed too, which gives away the answers to
// some questions, so play mode leaves it off.
func (w *World) Key(refs bool) string {
	var sb strings.Builder

	glyphs := make([]rune, 0, len(w.Terrains))
	for g := range w.Terrains {
		glyphs = append(glyphs, g)
	}
	sort.Slice(glyphs, func(i, j int) bool { return glyphs[i] < glyphs[j] })
	for _, g := range glyphs {
		t := w.Terrains[g]
		cost := fmt.Sprintf("%dh", t.Cost)
		if t.Cost == Impassable {
			cost = "impassable"
		}
		fmt.Fprintf(&sb, "  %c  %-9s %s\n", g, t.Name, cost)
	}
	sb.WriteString("\n")
	for i, p := range w.Places {
		if refs {
			fmt.Fprintf(&sb, "  %c  %-14s %-10s %s\n", Marker(i), p.Name, p.Kind, Ref(p.Pos))
		} else {
			fmt.Fprintf(&sb, "  %c  %s (%s)\n", Marker(i), p.Name, p.Kind)
		}
	}
	fmt.Fprintf(&sb, "\n  1 cell = %d leagues\n", w.LeaguesPerCell)
	return sb.String()
}
