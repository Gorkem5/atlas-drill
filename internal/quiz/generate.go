package quiz

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/Gorkem5/atlas-drill/internal/world"
)

type Generator struct {
	W     *world.World
	Rng   *rand.Rand
	Kinds []Kind
}

func NewGenerator(w *world.World, seed int64, kinds []Kind) (*Generator, error) {
	if len(w.Places) < 2 {
		return nil, fmt.Errorf("%s has %d places, need at least 2 to ask questions", w.Name, len(w.Places))
	}
	if len(kinds) == 0 {
		kinds = AllKinds
	}
	return &Generator{W: w, Rng: rand.New(rand.NewSource(seed)), Kinds: kinds}, nil
}

// maxTries is how many times Next re-rolls before giving up on the chosen kinds.
const maxTries = 500

// Next builds a question of a random kind. If the kinds asked for keep failing
// (say route questions on a map where nothing connects) it falls back to a
// grid reference question rather than spinning forever.
func (g *Generator) Next() Question {
	for try := 0; try < maxTries; try++ {
		k := g.Kinds[g.Rng.Intn(len(g.Kinds))]
		var q Question
		var ok bool
		switch k {
		case Bearing:
			q, ok = g.bearing()
		case GridRef:
			q, ok = g.gridRef()
		case WhatIs:
			q, ok = g.whatIs()
		case Terrain:
			q, ok = g.terrain()
		case Distance:
			q, ok = g.distance()
		case Route:
			q, ok = g.route()
		}
		if ok {
			return q
		}
	}
	q, _ := g.gridRef()
	return q
}

func (g *Generator) twoPlaces() (world.Place, world.Place) {
	n := len(g.W.Places)
	i := g.Rng.Intn(n)
	j := g.Rng.Intn(n - 1)
	if j >= i {
		j++
	}
	return g.W.Places[i], g.W.Places[j]
}

func (g *Generator) bearing() (Question, bool) {
	a, b := g.twoPlaces()
	deg := world.BearingDegrees(a.Pos, b.Pos)
	// stay away from sector edges, those answers are arguable
	off := math.Mod(deg, 45)
	if math.Abs(off-22.5) < 3 {
		return Question{}, false
	}
	want := world.Bearing(a.Pos, b.Pos)
	return Question{
		Kind:    Bearing,
		Prompt:  fmt.Sprintf("You stand in %s. Which way is %s? (N, NE, E, SE, S, SW, W, NW)", a.Name, b.Name),
		Want:    want.String(),
		Explain: fmt.Sprintf("%s is at %s, %s is at %s (%.0f degrees).", a.Name, world.Ref(a.Pos), b.Name, world.Ref(b.Pos), deg),
	}, true
}

func (g *Generator) gridRef() (Question, bool) {
	p := g.W.Places[g.Rng.Intn(len(g.W.Places))]
	return Question{
		Kind:   GridRef,
		Prompt: fmt.Sprintf("Where is %s? (grid ref like C7)", p.Name),
		Want:   world.Ref(p.Pos),
	}, true
}

func (g *Generator) whatIs() (Question, bool) {
	p := g.W.Places[g.Rng.Intn(len(g.W.Places))]
	return Question{
		Kind:   WhatIs,
		Prompt: fmt.Sprintf("Which %s sits at %s?", p.Kind, world.Ref(p.Pos)),
		Want:   p.Name,
	}, true
}

// TODO: terrain questions on place cells are fair but a bit mean, the marker
// sits right next to the glyph. Maybe skip them in an "easy" mode.
func (g *Generator) terrain() (Question, bool) {
	pt := world.Point{Col: g.Rng.Intn(g.W.Width()), Row: g.Rng.Intn(g.W.Height())}
	t := g.W.TerrainAt(pt)
	return Question{
		Kind:   Terrain,
		Prompt: fmt.Sprintf("What terrain is at %s?", world.Ref(pt)),
		Want:   t.Name,
	}, true
}

func (g *Generator) distance() (Question, bool) {
	a, b := g.twoPlaces()
	d := g.W.Leagues(a.Pos, b.Pos)
	if d <= 0 {
		return Question{}, false
	}
	return Question{
		Kind:    Distance,
		Prompt:  fmt.Sprintf("As the crow flies, how many leagues from %s to %s? (1 cell = %d leagues)", a.Name, b.Name, g.W.LeaguesPerCell),
		WantNum: math.Round(d*10) / 10,
		Explain: fmt.Sprintf("%s %s, %s %s.", a.Name, world.Ref(a.Pos), b.Name, world.Ref(b.Pos)),
	}, true
}

func (g *Generator) route() (Question, bool) {
	a, b := g.twoPlaces()
	cost, path, ok := g.W.Route(a.Pos, b.Pos)
	if !ok || cost == 0 {
		return Question{}, false
	}
	return Question{
		Kind:    Route,
		Prompt:  fmt.Sprintf("Cheapest walk from %s to %s in hours? (4 directions, you pay for each cell you enter)", a.Name, b.Name),
		WantNum: float64(cost),
		Explain: fmt.Sprintf("%d steps.", len(path)-1),
	}, true
}
