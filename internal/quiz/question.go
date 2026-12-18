package quiz

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/Gorkem5/atlas-drill/internal/world"
)

type Kind int

const (
	Bearing Kind = iota
	GridRef
	WhatIs
	Terrain
	Distance
	Route
)

var kindNames = map[Kind]string{
	Bearing:  "bearing",
	GridRef:  "ref",
	WhatIs:   "whatis",
	Terrain:  "terrain",
	Distance: "distance",
	Route:    "route",
}

func (k Kind) String() string { return kindNames[k] }

var AllKinds = []Kind{Bearing, GridRef, WhatIs, Terrain, Distance, Route}

// ParseKinds understands a comma separated list like "bearing,route".
func ParseKinds(s string) ([]Kind, error) {
	var out []Kind
	for _, part := range strings.Split(s, ",") {
		part = strings.ToLower(strings.TrimSpace(part))
		if part == "" {
			continue
		}
		found := false
		for k, n := range kindNames {
			if n == part {
				out = append(out, k)
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown question kind %q", part)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no question kinds given")
	}
	return out, nil
}

type Question struct {
	Kind    Kind
	Prompt  string
	Want    string  // canonical answer for text questions
	WantNum float64 // for Distance and Route
	Explain string  // shown after the answer
}

type Result struct {
	Correct  bool
	Points   int // 0..100 before streak bonus
	Feedback string
}

const (
	fullPoints = 100
	// numeric answers within this fraction count as correct
	distanceTolerance = 0.10
	routeTolerance    = 0.0
	// beyond this fraction off you get nothing
	partialCutoff = 0.5
)

func (q Question) Check(input string) Result {
	input = strings.TrimSpace(input)
	switch q.Kind {
	case Bearing:
		got, ok := world.ParseCompass(input)
		if !ok {
			return Result{Feedback: fmt.Sprintf("not a compass point. It was %s. %s", q.Want, q.Explain)}
		}
		return textResult(got.String() == q.Want, q)
	case GridRef:
		got, err := world.ParseRef(input)
		if err != nil {
			return Result{Feedback: fmt.Sprintf("couldn't read that as a grid ref. It was %s. %s", q.Want, q.Explain)}
		}
		return textResult(world.Ref(got) == q.Want, q)
	case WhatIs, Terrain:
		return textResult(squash(input) == squash(q.Want), q)
	case Distance:
		return numericResult(q, input, distanceTolerance)
	case Route:
		return numericResult(q, input, routeTolerance)
	}
	return Result{Feedback: "unknown question kind"}
}

// squash lowercases and drops everything but letters and digits, so
// "Orms  cairn" matches "Orm's Cairn".
func squash(s string) string {
	var sb strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func textResult(ok bool, q Question) Result {
	if ok {
		return Result{Correct: true, Points: fullPoints, Feedback: "correct"}
	}
	return Result{Feedback: fmt.Sprintf("no, it was %s. %s", q.Want, q.Explain)}
}

func numericResult(q Question, input string, tol float64) Result {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return Result{Feedback: "no answer"}
	}
	// allow "42h" or "42 leagues"
	num := strings.TrimRight(fields[0], "hHlL")
	got, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return Result{Feedback: fmt.Sprintf("expected a number. Answer was %g. %s", q.WantNum, q.Explain)}
	}
	if q.WantNum == 0 {
		// nothing sensible to compare against, only an exact 0 is right
		return textResult(got == 0, q)
	}
	off := math.Abs(got-q.WantNum) / q.WantNum
	if off <= tol {
		return Result{Correct: true, Points: fullPoints, Feedback: "correct"}
	}
	pts := int(math.Round(fullPoints * (1 - off/partialCutoff)))
	if pts < 0 {
		pts = 0
	}
	return Result{
		Points:   pts,
		Feedback: fmt.Sprintf("%.0f%% off, the answer was %g. %s", off*100, q.WantNum, q.Explain),
	}
}
