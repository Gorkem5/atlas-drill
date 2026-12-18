package world

import "strings"

// Impassable is the cost used for terrain you can't walk on (sea etc).
const Impassable = -1

type Terrain struct {
	Glyph rune
	Name  string
	Cost  int // hours to cross one cell, Impassable for walls
}

type Point struct {
	Col, Row int // 0-based
}

type Place struct {
	Name string
	Pos  Point
	Kind string
}

type World struct {
	Name           string
	LeaguesPerCell int
	Terrains       map[rune]Terrain
	Grid           [][]rune
	Places         []Place
}

func (w *World) Width() int {
	if len(w.Grid) == 0 {
		return 0
	}
	return len(w.Grid[0])
}

func (w *World) Height() int { return len(w.Grid) }

func (w *World) InBounds(p Point) bool {
	return p.Row >= 0 && p.Row < w.Height() && p.Col >= 0 && p.Col < w.Width()
}

func (w *World) TerrainAt(p Point) Terrain {
	return w.Terrains[w.Grid[p.Row][p.Col]]
}

// FindPlace looks a place up by name, ignoring case.
func (w *World) FindPlace(name string) (Place, bool) {
	for _, p := range w.Places {
		if strings.EqualFold(p.Name, name) {
			return p, true
		}
	}
	return Place{}, false
}
