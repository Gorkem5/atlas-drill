package world

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	w := mustParse(t, tiny)
	lines := strings.Split(strings.TrimRight(w.Render(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("want header + 2 rows, got %d lines:\n%s", len(lines), w.Render())
	}
	if !strings.HasPrefix(lines[0], "   A  B  C") {
		t.Errorf("header: %q", lines[0])
	}
	// Oakby is place 1 at A1, Far Edge is 2 at B2
	if !strings.HasPrefix(lines[1], " 1 .1 ") {
		t.Errorf("row 1: %q", lines[1])
	}
	if !strings.HasPrefix(lines[2], " 2 .  .2") {
		t.Errorf("row 2: %q", lines[2])
	}
}

func TestKeyRefs(t *testing.T) {
	w := mustParse(t, tiny)
	if strings.Contains(w.Key(false), "A1") {
		t.Error("refs leaked into key")
	}
	if !strings.Contains(w.Key(true), "A1") || !strings.Contains(w.Key(true), "B2") {
		t.Errorf("refs missing:\n%s", w.Key(true))
	}
}

func TestMarker(t *testing.T) {
	if Marker(0) != '1' || Marker(8) != '9' || Marker(9) != 'A' || Marker(34) != 'Z' || Marker(35) != '+' {
		t.Error("marker sequence off")
	}
}
