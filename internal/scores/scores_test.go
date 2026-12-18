package scores

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMissingFileIsEmpty(t *testing.T) {
	b, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil || len(b.Entries) != 0 {
		t.Fatalf("%v %v", b, err)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "scores.json")
	var b Board
	b.Add(Entry{World: "The Ashen Marches", Score: 640, Correct: 7, Asked: 10, Rank: "Pathfinder", When: time.Unix(1700000000, 0).UTC()})
	if err := b.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 1 || got.Entries[0].Score != 640 || !got.Entries[0].When.Equal(b.Entries[0].When) {
		t.Errorf("round trip lost data: %+v", got.Entries)
	}
}

func TestCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	os.WriteFile(path, []byte("{not json"), 0o644)
	if _, err := Load(path); err == nil {
		t.Error("corrupt file should be an error")
	}
}

func TestTopAndBest(t *testing.T) {
	var b Board
	b.Add(Entry{World: "A", Score: 100, Asked: 10})
	b.Add(Entry{World: "B", Score: 900, Asked: 10})
	b.Add(Entry{World: "A", Score: 300, Asked: 10})
	b.Add(Entry{World: "A", Score: 200, Asked: 10})
	b.Add(Entry{World: "A", Score: 50, Asked: 5})

	top := b.Top("A", 2)
	if len(top) != 2 || top[0].Score != 300 || top[1].Score != 200 {
		t.Errorf("top: %+v", top)
	}
	if best, ok := b.Best("A", 10); !ok || best != 300 {
		t.Errorf("best %d %v", best, ok)
	}
	if best, ok := b.Best("A", 5); !ok || best != 50 {
		t.Errorf("5 question best %d %v", best, ok)
	}
	if _, ok := b.Best("A", 20); ok {
		t.Error("no 20 question rounds yet")
	}
	if _, ok := b.Best("C", 10); ok {
		t.Error("no entries for C")
	}
	if all := b.Top("", 10); len(all) != 5 || all[0].Score != 900 {
		t.Errorf("all worlds: %+v", all)
	}
}
