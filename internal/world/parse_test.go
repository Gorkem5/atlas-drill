package world

import (
	"os"
	"strings"
	"testing"
)

const tiny = `world Tiny Vale
league-per-cell 3
terrain . plain 2
terrain ~ sea -
map
..~
...
end
place Oakby 0 0 village
place Far Edge 1 1 hamlet
`

func TestParseTiny(t *testing.T) {
	w, err := Parse(strings.NewReader(tiny))
	if err != nil {
		t.Fatal(err)
	}
	if w.Name != "Tiny Vale" || w.LeaguesPerCell != 3 {
		t.Errorf("header wrong: %+v", w)
	}
	if w.Width() != 3 || w.Height() != 2 {
		t.Errorf("size %dx%d", w.Width(), w.Height())
	}
	if len(w.Places) != 2 || w.Places[1].Name != "Far Edge" {
		t.Errorf("places: %+v", w.Places)
	}
	if w.Terrains['~'].Cost != Impassable {
		t.Errorf("sea should be impassable")
	}
}

func TestParseSampleMaps(t *testing.T) {
	for _, f := range []string{"../../maps/ashen-marches.map", "../../maps/isle-of-quill.map"} {
		data, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		w, err := Parse(data)
		data.Close()
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		if len(w.Places) < 5 {
			t.Errorf("%s: only %d places", f, len(w.Places))
		}
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"ragged row":     strings.Replace(tiny, "...\nend", "..\nend", 1),
		"unknown glyph":  strings.Replace(tiny, "..~", "..x", 1),
		"place on sea":   strings.Replace(tiny, "Oakby 0 0", "Oakby 2 0", 1),
		"place outside":  strings.Replace(tiny, "Oakby 0 0", "Oakby 9 0", 1),
		"no end":         strings.Replace(tiny, "end\n", "", 1),
		"bad directive":  tiny + "bogus 1\n",
		"duplicate name": tiny + "place oakby 1 0 hamlet\n",
		"same cell":      tiny + "place Twin 0 0 hamlet\n",
	}
	for name, src := range cases {
		if _, err := Parse(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestRaggedRowLineNumber(t *testing.T) {
	src := strings.Replace(tiny, "...\nend", "..\nend", 1)
	_, err := Parse(strings.NewReader(src))
	pe, ok := err.(*ParseError)
	if !ok || pe.Line != 7 {
		t.Fatalf("want error on line 7, got %v", err)
	}
}

func TestTooWide(t *testing.T) {
	row := strings.Repeat(".", MaxCols+1)
	src := "world Wide\nleague-per-cell 1\nterrain . plain 1\nmap\n" + row + "\nend\n"
	if _, err := Parse(strings.NewReader(src)); err == nil {
		t.Fatal("27 columns should be rejected")
	}
}

func TestCRLF(t *testing.T) {
	src := strings.ReplaceAll(tiny, "\n", "\r\n")
	w, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if w.Width() != 3 {
		t.Errorf("width %d", w.Width())
	}
}

func TestErrorHasLineNumber(t *testing.T) {
	_, err := Parse(strings.NewReader("world X\nleague-per-cell abc\n"))
	pe, ok := err.(*ParseError)
	if !ok || pe.Line != 2 {
		t.Fatalf("got %v", err)
	}
}
