package quiz

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Gorkem5/atlas-drill/internal/world"
)

func loadWorld(t *testing.T, name string) *world.World {
	t.Helper()
	f, err := os.Open("../../maps/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w, err := world.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func newGen(t *testing.T, w *world.World, seed int64, kinds []Kind) *Generator {
	t.Helper()
	g, err := NewGenerator(w, seed, kinds)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestTooFewPlaces(t *testing.T) {
	w := &world.World{Name: "Empty", Places: []world.Place{{Name: "Solo"}}}
	if _, err := NewGenerator(w, 1, nil); err == nil {
		t.Fatal("one place should be rejected")
	}
}

func TestUnreachableFallsBack(t *testing.T) {
	src := "world Split\nleague-per-cell 1\nterrain . plain 1\nterrain ~ sea -\nmap\n.~.\nend\n" +
		"place West 0 0 town\nplace East 2 0 town\n"
	w, err := world.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	g := newGen(t, w, 1, []Kind{Route})
	q := g.Next() // would spin forever without the retry cap
	if q.Kind != GridRef {
		t.Errorf("expected fallback grid ref question, got %v", q.Kind)
	}
}

func TestSameSeedSameQuestions(t *testing.T) {
	w := loadWorld(t, "ashen-marches.map")
	a := newGen(t, w, 42, nil)
	b := newGen(t, w, 42, nil)
	for i := 0; i < 30; i++ {
		qa, qb := a.Next(), b.Next()
		if qa != qb {
			t.Fatalf("question %d differs: %+v vs %+v", i, qa, qb)
		}
	}
}

func TestCorrectAnswersScoreFull(t *testing.T) {
	for _, f := range []string{"ashen-marches.map", "isle-of-quill.map"} {
		w := loadWorld(t, f)
		g := newGen(t, w, 7, nil)
		for i := 0; i < 200; i++ {
			q := g.Next()
			ans := q.Want
			if q.Kind == Distance || q.Kind == Route {
				ans = fmt.Sprint(q.WantNum)
			}
			r := q.Check(ans)
			if !r.Correct || r.Points != 100 {
				t.Fatalf("%s: %q answered %q -> %+v", f, q.Prompt, ans, r)
			}
		}
	}
}

func TestBearingQuestion(t *testing.T) {
	w := loadWorld(t, "ashen-marches.map")
	g := newGen(t, w, 1, []Kind{Bearing})
	q := g.Next()
	if r := q.Check("zz"); r.Correct || r.Points != 0 {
		t.Errorf("junk answer: %+v", r)
	}
	if r := q.Check(" " + q.Want + " "); !r.Correct {
		t.Errorf("padded answer should pass: %+v", r)
	}
}

func TestForgivingNames(t *testing.T) {
	q := Question{Kind: WhatIs, Want: "Orm's Cairn"}
	for _, a := range []string{"Orm's Cairn", "orms cairn", "  ORMS   CAIRN ", "orm's-cairn"} {
		if !q.Check(a).Correct {
			t.Errorf("%q should be accepted", a)
		}
	}
	if q.Check("orm").Correct {
		t.Error("a prefix is not enough")
	}
	if q.Check("").Correct {
		t.Error("empty answer must not match")
	}
}

func TestCompassWords(t *testing.T) {
	q := Question{Kind: Bearing, Want: "NE"}
	for _, a := range []string{"ne", "NE", "northeast", "North-East", "north east"} {
		if !q.Check(a).Correct {
			t.Errorf("%q should be accepted", a)
		}
	}
	if q.Check("north").Correct || q.Check("east").Correct {
		t.Error("north or east alone is not northeast")
	}
}

func TestNumericPartialCredit(t *testing.T) {
	q := Question{Kind: Route, WantNum: 40}
	if r := q.Check("40"); !r.Correct {
		t.Error("exact route should be correct")
	}
	r := q.Check("44") // 10% off
	if r.Correct || r.Points != 80 {
		t.Errorf("44 vs 40: %+v", r)
	}
	if r := q.Check("100"); r.Points != 0 {
		t.Errorf("way off should be 0, got %d", r.Points)
	}
	if r := q.Check("abc"); r.Points != 0 || r.Correct {
		t.Errorf("garbage: %+v", r)
	}

	d := Question{Kind: Distance, WantNum: 20}
	if r := d.Check("21 leagues"); !r.Correct {
		t.Errorf("5%% off distance should pass: %+v", r)
	}
}

func TestStreakBonus(t *testing.T) {
	var s Session
	right := Result{Correct: true, Points: 100}
	got := []int{s.Record(right), s.Record(right), s.Record(right)}
	want := []int{100, 110, 120}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("answer %d: %d, want %d", i, got[i], want[i])
		}
	}
	s.Record(Result{Points: 30})
	if s.Streak != 0 || s.Best != 3 {
		t.Errorf("streak %d best %d", s.Streak, s.Best)
	}
	if next := s.Record(right); next != 100 {
		t.Errorf("after a miss the bonus resets, got %d", next)
	}
}

func TestParseKinds(t *testing.T) {
	ks, err := ParseKinds("bearing, route")
	if err != nil || len(ks) != 2 {
		t.Fatalf("%v %v", ks, err)
	}
	if _, err := ParseKinds("bearing,flying"); err == nil {
		t.Error("unknown kind should fail")
	}
}

func TestRank(t *testing.T) {
	if Rank(MaxPossible(10), 10) != "Royal Cartographer" {
		t.Error("perfect run should be top rank")
	}
	if Rank(0, 10) != "Lost Pilgrim" {
		t.Error("zero should be bottom rank")
	}
}
