package world

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// MaxCols is how many columns a grid reference can name (A-Z).
const MaxCols = 26

// Ref turns a point into a grid reference like "C7". Rows count from 1 at the top.
func Ref(p Point) string {
	return fmt.Sprintf("%c%d", 'A'+rune(p.Col), p.Row+1)
}

func ParseRef(s string) (Point, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) < 2 || s[0] < 'A' || s[0] > 'Z' {
		return Point{}, fmt.Errorf("bad grid reference %q", s)
	}
	n, err := strconv.Atoi(s[1:])
	if err != nil || n < 1 {
		return Point{}, fmt.Errorf("bad grid reference %q", s)
	}
	return Point{Col: int(s[0] - 'A'), Row: n - 1}, nil
}

type Compass int

const (
	N Compass = iota
	NE
	E
	SE
	S
	SW
	W
	NW
)

var compassNames = [...]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}

func (c Compass) String() string { return compassNames[c] }

var compassWords = [...]string{"north", "northeast", "east", "southeast", "south", "southwest", "west", "northwest"}

// ParseCompass takes "NE", "ne", "northeast", "north-east" or "north east".
func ParseCompass(s string) (Compass, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer(" ", "", "-", "").Replace(s)
	for i := range compassNames {
		if strings.ToLower(compassNames[i]) == s || compassWords[i] == s {
			return Compass(i), true
		}
	}
	return 0, false
}

// Bearing is the 8 point compass direction you'd walk from a to b.
// North is up the page (towards row 1). Exact sector boundaries (22.5 degrees
// and friends) round clockwise, so callers that care should avoid them.
func Bearing(a, b Point) Compass {
	return Compass(int(math.Round(BearingDegrees(a, b)/45)) % 8)
}

// BearingDegrees is the bearing clockwise from north, 0 <= deg < 360.
func BearingDegrees(a, b Point) float64 {
	dx := float64(b.Col - a.Col)
	dy := float64(a.Row - b.Row) // rows grow downwards
	deg := math.Atan2(dx, dy) * 180 / math.Pi
	if deg < 0 {
		deg += 360
	}
	return deg
}

// Leagues is the straight line distance between two points in leagues.
func (w *World) Leagues(a, b Point) float64 {
	d := math.Hypot(float64(b.Col-a.Col), float64(b.Row-a.Row))
	return d * float64(w.LeaguesPerCell)
}
