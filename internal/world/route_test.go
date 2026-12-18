package world

import (
	"os"
	"strings"
	"testing"
)

const routeMap = `world Detour
league-per-cell 1
terrain . plain 2
terrain = road 1
terrain ^ mountain 9
terrain ~ sea -
map
.^^^.
.=...
.^~^.
.....
end
`

func mustParse(t *testing.T, src string) *World {
	t.Helper()
	w, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestRouteAvoidsMountain(t *testing.T) {
	w := mustParse(t, routeMap)
	// straight over the top would hit ^ (9), go round via the road row instead
	cost, path, ok := w.Route(Point{0, 0}, Point{4, 0})
	if !ok {
		t.Fatal("no route")
	}
	// down to (0,1) =2, (1,1) road =1, (2,1),(3,1) =2+2, (4,1) =2, up (4,0) =2  -> 11
	if cost != 11 {
		t.Errorf("cost = %d, want 11, path %v", cost, path)
	}
	if path[0] != (Point{0, 0}) || path[len(path)-1] != (Point{4, 0}) {
		t.Errorf("path ends wrong: %v", path)
	}
}

func TestRouteSamePlace(t *testing.T) {
	w := mustParse(t, routeMap)
	cost, path, ok := w.Route(Point{1, 1}, Point{1, 1})
	if !ok || cost != 0 || len(path) != 1 {
		t.Errorf("got %d %v %v", cost, path, ok)
	}
}

func TestRouteBlocked(t *testing.T) {
	src := `world Moat
league-per-cell 1
terrain . plain 1
terrain ~ sea -
map
.~.
.~.
end
`
	w := mustParse(t, src)
	if _, _, ok := w.Route(Point{0, 0}, Point{2, 1}); ok {
		t.Error("should not be reachable")
	}
}

func TestEveryPlaceReachable(t *testing.T) {
	for _, f := range []string{"../../maps/ashen-marches.map", "../../maps/isle-of-quill.map"} {
		fh, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		w, err := Parse(fh)
		fh.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range w.Places[1:] {
			if _, _, ok := w.Route(w.Places[0].Pos, p.Pos); !ok {
				t.Errorf("%s: can't get from %s to %s", f, w.Places[0].Name, p.Name)
			}
		}
	}
}
