package world

import (
	"math"
	"testing"
)

func TestRefRoundTrip(t *testing.T) {
	p := Point{Col: 2, Row: 6}
	if got := Ref(p); got != "C7" {
		t.Fatalf("Ref = %s", got)
	}
	back, err := ParseRef("c7")
	if err != nil || back != p {
		t.Fatalf("ParseRef = %v %v", back, err)
	}
}

func TestParseRefBad(t *testing.T) {
	for _, s := range []string{"", "7", "C", "C0", "CC", "7C", "C-1"} {
		if _, err := ParseRef(s); err == nil {
			t.Errorf("%q should fail", s)
		}
	}
}

func TestBearing(t *testing.T) {
	o := Point{5, 5}
	cases := []struct {
		to   Point
		want Compass
	}{
		{Point{5, 2}, N},
		{Point{8, 2}, NE},
		{Point{9, 5}, E},
		{Point{8, 8}, SE},
		{Point{5, 9}, S},
		{Point{2, 8}, SW},
		{Point{0, 5}, W},
		{Point{2, 2}, NW},
		// not exactly on the diagonal, should round to nearest
		{Point{6, 0}, N},
		{Point{9, 3}, NE},
	}
	for _, c := range cases {
		if got := Bearing(o, c.to); got != c.want {
			t.Errorf("Bearing(%v -> %v) = %v, want %v", o, c.to, got, c.want)
		}
	}
}

func TestParseCompass(t *testing.T) {
	good := map[string]Compass{
		"n": N, "NE": NE, " e ": E, "southeast": SE, "South-West": SW, "north west": NW, "west": W, "S": S,
	}
	for in, want := range good {
		got, ok := ParseCompass(in)
		if !ok || got != want {
			t.Errorf("ParseCompass(%q) = %v %v, want %v", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "nort", "up", "NNE", "ne e"} {
		if _, ok := ParseCompass(in); ok {
			t.Errorf("%q should not parse", in)
		}
	}
}

func TestLeagues(t *testing.T) {
	w := &World{LeaguesPerCell: 4}
	got := w.Leagues(Point{0, 0}, Point{3, 4})
	if math.Abs(got-20) > 1e-9 {
		t.Errorf("got %v, want 20", got)
	}
}
